package payments

// Live PipraPay checkout (old panel "SoftCents E-Pay", App\Library\PipraPay).
//
// Flow mirrors the PHP app: POST {base}/checkout/redirect creates a
// hosted checkout (pp_url + pp_id), the customer pays there, and both
// the browser return (/users/pipra-pay/status) and the server webhook
// (/pipra-pay/webhook[/plan|/recharge]) confirm by calling
// POST {base}/verify-payment with the pp_id. Credit happens only after
// the provider itself reports "completed" with a matching amount, and
// completePayment's status guard makes it exactly-once across the
// return + webhook race. Callback payloads are never trusted for
// status or amount.
//
// Credentials come from the server .env only (PIPRAPAY_API_KEY /
// PIPRAPAY_BASE_URL, wired from the live system); values are never
// logged or returned to the browser.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

// isPipraPayDriver: the imported live gateway row carries the
// name-derived driver "softcentsepay"; gateways created in this panel
// use "piprapay". Both are the same provider.
func isPipraPayDriver(driver string) bool {
	return driver == "piprapay" || driver == "softcentsepay"
}

func pipraPayConfigured(r *web.Request) bool {
	svc := services.From(r)
	return svc.PipraPayAPIKey != "" && svc.PipraPayBaseURL != ""
}

// onlineEnabled reports whether any online checkout can start:
// mock in test/dev, or live PipraPay when credentials are wired.
func onlineEnabled(r *web.Request) bool {
	return mockEnabled(r) || pipraPayConfigured(r)
}

type pipraPayClient struct {
	baseURL string
	apiKey  string
	http    *http.Client
}

func newPipraPayClient(r *web.Request) pipraPayClient {
	svc := services.From(r)
	return pipraPayClient{
		baseURL: svc.PipraPayBaseURL,
		apiKey:  svc.PipraPayAPIKey,
		http:    &http.Client{Timeout: 30 * time.Second},
	}
}

func (c pipraPayClient) post(ctx context.Context, path string, payload map[string]any) (map[string]any, int, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, 0, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.baseURL+"/"+strings.TrimLeft(path, "/"), bytes.NewReader(raw))
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("MHS-PIPRAPAY-API-KEY", c.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, resp.StatusCode, err
	}
	var decoded map[string]any
	if err := json.Unmarshal(body, &decoded); err != nil {
		return nil, resp.StatusCode, fmt.Errorf("piprapay: invalid response")
	}
	return decoded, resp.StatusCode, nil
}

// createCheckout asks the provider for a hosted checkout page.
// amountPaisa is the payable total (recharge/plan amount + charge).
func (c pipraPayClient) createCheckout(ctx context.Context, user *models.User,
	gateway models.PaymentGateway, paymentType string, amountPaisa int64,
	phone, returnURL, webhookURL string) (checkoutURL, ppID string, err error) {
	metadata, _ := json.Marshal(map[string]any{
		"gateway_id":   gateway.ID,
		"payment_type": paymentType,
		"user_id":      user.ID,
	})
	if phone == "" && user.Phone != nil {
		phone = *user.Phone
	}
	resp, status, err := c.post(ctx, "checkout/redirect", map[string]any{
		"full_name":     user.Name,
		"email_address": user.Email,
		"mobile_number": phone,
		"amount":        strconv.FormatFloat(float64(amountPaisa)/100, 'f', 2, 64),
		"currency":      gatewayCurrency(gateway),
		"metadata":      string(metadata),
		"return_url":    returnURL,
		"webhook_url":   webhookURL,
	})
	if err != nil {
		return "", "", err
	}
	checkoutURL, _ = resp["pp_url"].(string)
	ppID = stringField(resp, "pp_id")
	if status < 200 || status >= 300 || checkoutURL == "" || ppID == "" {
		return "", "", errors.New("piprapay: checkout not created")
	}
	return checkoutURL, ppID, nil
}

type pipraPayVerification struct {
	Status        string
	AmountPaisa   int64
	HasAmount     bool
	TransactionID string
}

// verify asks the provider for the authoritative payment state.
// This is a read-only provider call; it never moves money.
func (c pipraPayClient) verify(ctx context.Context, ppID string) (pipraPayVerification, error) {
	resp, status, err := c.post(ctx, "verify-payment", map[string]any{"pp_id": ppID})
	if err != nil {
		return pipraPayVerification{}, err
	}
	if status < 200 || status >= 300 {
		return pipraPayVerification{}, errors.New("piprapay: verification rejected")
	}
	v := pipraPayVerification{
		Status:        strings.ToLower(stringField(resp, "status")),
		TransactionID: stringField(resp, "transaction_id"),
	}
	if amount, ok := amountFieldPaisa(resp["amount"]); ok {
		v.AmountPaisa = amount
		v.HasAmount = true
	}
	return v, nil
}

func stringField(m map[string]any, key string) string {
	switch v := m[key].(type) {
	case string:
		return strings.TrimSpace(v)
	case float64:
		return strconv.FormatInt(int64(v), 10)
	default:
		return ""
	}
}

// amountFieldPaisa accepts provider amounts as JSON number or string
// in taka (e.g. 500, "500.00") and converts to exact paisa.
func amountFieldPaisa(v any) (int64, bool) {
	var taka float64
	switch n := v.(type) {
	case float64:
		taka = n
	case string:
		parsed, err := strconv.ParseFloat(strings.TrimSpace(n), 64)
		if err != nil {
			return 0, false
		}
		taka = parsed
	default:
		return 0, false
	}
	return int64(math.Round(taka * 100)), true
}

func gatewayCurrency(gateway models.PaymentGateway) string {
	if gateway.Currency != "" {
		return gateway.Currency
	}
	return "BDT"
}

// confirmPipraPay verifies a pending payment with the provider and
// credits exactly once on a verified completion. It returns the
// payment row and whether it is now completed. A provider-reported
// failure marks the row failed; anything else leaves it pending so a
// later webhook/return can still confirm it.
func confirmPipraPay(r *web.Request, ppID string) (models.OnlinePayment, bool, error) {
	row, err := model.Query[models.OnlinePayment]().
		WhereEq("provider_ref", ppID).First(r)
	if err != nil {
		return row, false, err
	}
	if row.Status == "completed" {
		return row, true, nil
	}
	if row.Status != "pending" {
		return row, false, nil
	}
	if !pipraPayConfigured(r) {
		return row, false, errors.New("piprapay: not configured")
	}
	verification, err := newPipraPayClient(r).verify(r, ppID)
	if err != nil {
		return row, false, err
	}
	switch verification.Status {
	case "completed":
		payable := row.AmountPaisa + row.ChargePaisa
		if verification.HasAmount && verification.AmountPaisa != payable {
			return row, false, errors.New("piprapay: amount mismatch")
		}
		payment, err := completePayment(r, ppID, verification.TransactionID)
		if errors.Is(err, ErrAlreadyProcessed) {
			return payment, payment.Status == "completed", nil
		}
		return payment, err == nil, err
	case "failed", "cancelled", "canceled", "expired", "declined":
		row.Status = "failed"
		_ = model.Save(r, &row)
		return row, false, nil
	default:
		// Still pending at the provider; leave the row pending.
		return row, false, nil
	}
}

// PipraPayWebhook handles POST /pipra-pay/webhook[/plan|/recharge].
// The payload only carries the pp_id; status/amount are confirmed
// with the provider before any credit, so a forged webhook cannot
// credit a balance. Replays are idempotent.
func PipraPayWebhook(r *web.Request) *web.Response {
	body, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	params := callbackParams(r, body)
	ppID := firstParam(params, "pp_id", "invoice_id", "provider_ref")
	if ppID == "" {
		return web.JSON(map[string]any{"status": "error",
			"message": "Invalid payload"})
	}
	_, completed, err := confirmPipraPay(r, ppID)
	if err != nil {
		// Unknown pp_id / provider unreachable: answer ok so the
		// provider does not retry forever, but credit nothing.
		// The browser return path can still confirm a real payment.
		return web.JSON(map[string]any{"status": "error",
			"message": "Payment verification failed"})
	}
	_ = completed
	return web.JSON(map[string]any{"status": "ok"})
}

// PipraPayStatus is the browser return (GET /users/pipra-pay/status).
// It verifies with the provider, then lands on success/failed.
func PipraPayStatus(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	ppID := strings.TrimSpace(r.URL.Query().Get("pp_id"))
	if ppID == "" {
		ppID = strings.TrimSpace(r.URL.Query().Get("invoice_id"))
	}
	if ppID == "" {
		return web.Redirect("/payment/failed")
	}
	row, err := model.Query[models.OnlinePayment]().
		WhereEq("provider_ref", ppID).First(r)
	if err != nil || (row.UserID != user.ID && !user.IsAdmin()) {
		return web.Redirect("/payment/failed")
	}
	_, completed, err := confirmPipraPay(r, ppID)
	if err == nil && completed {
		return web.Redirect("/payment/success")
	}
	return web.Redirect("/payment/failed")
}
