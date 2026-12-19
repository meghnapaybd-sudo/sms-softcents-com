// Package payments holds payment gateways, checkout and webhook
// completion with once-only credit. Live checkout runs through
// PipraPay (SoftCents E-Pay, see piprapay.go) when its credentials are
// wired in the server .env; PAYMENTS_MOCK=true keeps the mock flow for
// test/dev. Other drivers' webhooks fail closed unless a webhook
// secret env var is configured.
package payments

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

func mockEnabled(r *web.Request) bool { return services.From(r).PaymentsMock }

// Gateways lists gateways visible to the actor: system + own (reseller).
func Gateways(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	rows, err := model.Query[models.PaymentGateway]().OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	visible := make([]models.PaymentGateway, 0, len(rows))
	for _, g := range rows {
		if g.UserID == nil || *g.UserID == user.ID || user.IsAdmin() {
			visible = append(visible, g)
		}
	}
	return inertia.Render("Gateways", inertia.Props{
		"gateways": visible, "mock_enabled": mockEnabled(r),
		"online_enabled": onlineEnabled(r),
		"is_admin":       user.IsAdmin(),
	})
}

type GatewayForm struct {
	Name        string `json:"name"`
	Driver      string `json:"driver"`
	Mode        string `json:"mode"`
	ChargePaisa int64  `json:"charge_paisa"`
	Currency    string `json:"currency"`
	ConfigRef   string `json:"config_ref"`
	IsManual    bool   `json:"is_manual"`
	Status      bool   `json:"status"`
}

func (f *GatewayForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Driver, rule.Required, rule.Max(50)),
		rule.Field(&f.Mode, rule.Max(20)),
		rule.Field(&f.Currency, rule.Max(10)),
		rule.Field(&f.ConfigRef, rule.Max(255)),
	)
}

var validDrivers = map[string]bool{
	"piprapay": true, "softcentsepay": true, "sslcommerz": true,
	"bkash": true, "manual": true, "mock": true,
}

// GatewayStore: admin creates system gateways, resellers create their own.
// Only a config reference (env var name) is stored, never a secret value.
func GatewayStore(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ResellerOnly()); err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	form, err := r.Validate[GatewayForm]()
	if err != nil {
		return web.Fail(err)
	}
	if !validDrivers[form.Driver] {
		return web.Back().WithError("driver", "Unknown gateway driver.")
	}
	mode := form.Mode
	if mode == "" {
		mode = "sandbox"
	}
	currency := form.Currency
	if currency == "" {
		currency = "BDT"
	}
	var owner *int64
	if !user.IsAdmin() {
		owner = &user.ID
	}
	var configRef *string
	if form.ConfigRef != "" {
		configRef = &form.ConfigRef
	}
	row := models.PaymentGateway{
		UserID: owner, Name: form.Name, Driver: form.Driver, Mode: mode,
		Status: form.Status, IsManual: form.IsManual || form.Driver == "manual",
		ChargePaisa: form.ChargePaisa, Currency: currency, ConfigRef: configRef,
	}
	if err := model.Create(r, &row); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Gateway has been created.")
	return web.Back()
}

// GatewayUpdate edits a payment gateway (old panel settings/gateways
// Save): admin edits system gateways, resellers only their own.
func GatewayUpdate(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ResellerOnly()); err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	row, err := model.FromRoute[models.PaymentGateway](r, "gateway")
	if err != nil {
		return web.Fail(err)
	}
	if !user.IsAdmin() && (row.UserID == nil || *row.UserID != user.ID) {
		return web.Abort(http.StatusForbidden)
	}
	form, err := r.Validate[GatewayForm]()
	if err != nil {
		return web.Fail(err)
	}
	if !validDrivers[form.Driver] {
		return web.Back().WithError("driver", "Unknown gateway driver.")
	}
	row.Name = form.Name
	row.Driver = form.Driver
	if form.Mode != "" {
		row.Mode = form.Mode
	}
	row.ChargePaisa = form.ChargePaisa
	if form.Currency != "" {
		row.Currency = form.Currency
	}
	if form.ConfigRef != "" {
		row.ConfigRef = &form.ConfigRef
	}
	row.Status = form.Status
	row.IsManual = form.IsManual || form.Driver == "manual"
	if err := model.Save(r, &row); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Gateway has been updated.")
	return web.Back()
}

func GatewayDestroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ResellerOnly()); err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	row, err := model.FromRoute[models.PaymentGateway](r, "gateway")
	if err != nil {
		return web.Fail(err)
	}
	if !user.IsAdmin() && (row.UserID == nil || *row.UserID != user.ID) {
		return web.Abort(http.StatusForbidden)
	}
	if err := model.Delete(r, &row); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Gateway has been deleted.")
	return web.Back()
}

type CheckoutForm struct {
	GatewayID   int64  `json:"gateway_id"`
	AmountPaisa int64  `json:"amount_paisa"`
	PlanID      int64  `json:"plan_id"`
	PaymentType string `json:"payment_type"`
	Phone       string `json:"phone"`
}

func (f *CheckoutForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.GatewayID, rule.Required),
		rule.Field(&f.AmountPaisa, rule.Min(0)),
		rule.Field(&f.PaymentType, rule.Max(30)),
		rule.Field(&f.Phone, rule.Max(30)),
	)
}

// gatewayChargePaisa: flat charge when set, otherwise the percentage
// charge (legacy gateways.charge imported as percent x100).
func gatewayChargePaisa(gateway models.PaymentGateway, amountPaisa int64) int64 {
	if gateway.ChargePaisa > 0 {
		return gateway.ChargePaisa
	}
	if gateway.ChargePercentX100 > 0 {
		return amountPaisa * gateway.ChargePercentX100 / 10000
	}
	return 0
}

// Checkout creates a pending online payment and starts checkout:
// mock completion in test/dev (PAYMENTS_MOCK), otherwise a live
// PipraPay hosted checkout the browser redirects to. Drivers without
// live wiring refuse instead of pretending to take money.
func Checkout(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	form, err := r.Validate[CheckoutForm]()
	if err != nil {
		return web.Fail(err)
	}
	gateway, err := model.Query[models.PaymentGateway]().
		WhereEq("id", form.GatewayID).WhereEq("status", true).First(r)
	if err != nil {
		return web.Back().WithError("gateway_id", "Gateway not found.")
	}
	if gateway.UserID != nil && *gateway.UserID != user.ID && !user.IsAdmin() {
		return web.Back().WithError("gateway_id", "Gateway not found.")
	}
	if gateway.IsManual {
		return web.Back().WithError("gateway_id", "Send a recharge request through the manual gateway.")
	}
	live := !mockEnabled(r)
	if live && !(isPipraPayDriver(gateway.Driver) && pipraPayConfigured(r)) {
		return web.Back().WithError("gateway_id",
			"Online payment is not available for this gateway yet.")
	}
	amount := form.AmountPaisa
	paymentType := form.PaymentType
	var planID *int64
	if form.PlanID > 0 {
		plan, err := model.Find[models.Plan](r, form.PlanID)
		if err != nil {
			return web.Back().WithError("plan_id", "Plan not found.")
		}
		amount = plan.PricePaisa
		planID = &plan.ID
		paymentType = "plan_payment"
	}
	if paymentType == "" {
		paymentType = "recharge_payment"
	}
	if amount < 100 {
		return web.Back().WithError("amount_paisa", "Minimum 1 taka.")
	}
	charge := gatewayChargePaisa(gateway, amount)
	raw := make([]byte, 12)
	_, _ = rand.Read(raw)
	ref := "mock_" + hex.EncodeToString(raw)
	if live {
		ref = "pending_" + hex.EncodeToString(raw)
	}
	row := models.OnlinePayment{
		UserID: user.ID, GatewayID: &gateway.ID, Driver: gateway.Driver,
		PaymentType: paymentType, PlanID: planID, AmountPaisa: amount,
		ChargePaisa: charge, Status: "pending", ProviderRef: &ref,
	}
	if err := model.Create(r, &row); err != nil {
		return web.Fail(err)
	}
	if !live {
		return web.JSON(map[string]any{
			"status": "pending", "provider_ref": ref, "driver": gateway.Driver,
			"amount_paisa": amount, "mock": true,
			"complete_url": "/payments/mock/complete",
		})
	}

	appURL := services.From(r).AppURL
	webhookPath := "/pipra-pay/webhook/recharge"
	if paymentType == "plan_payment" {
		webhookPath = "/pipra-pay/webhook/plan"
	}
	checkoutURL, ppID, err := newPipraPayClient(r).createCheckout(r, user,
		gateway, paymentType, amount+charge, form.Phone,
		appURL+"/users/pipra-pay/status", appURL+webhookPath)
	if err != nil {
		row.Status = "failed"
		_ = model.Save(r, &row)
		return web.JSON(map[string]any{"status": "error",
			"message": "Could not start online payment. Please try again."}).
			WithStatus(http.StatusBadGateway)
	}
	row.ProviderRef = &ppID
	if err := model.Save(r, &row); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{
		"status": "pending", "provider_ref": ppID, "driver": gateway.Driver,
		"amount_paisa": amount, "charge_paisa": charge, "mock": false,
		"checkout_url": checkoutURL,
	})
}

var ErrAlreadyProcessed = errors.New("payments: already processed")

// completePayment credits recharge/plan exactly once (status guard).
func completePayment(ctx context.Context, providerRef, transactionID string) (models.OnlinePayment, error) {
	var payment models.OnlinePayment
	err := db.Transaction(ctx, func(ctx context.Context) error {
		row, err := model.Query[models.OnlinePayment]().
			WhereEq("provider_ref", providerRef).First(ctx)
		if err != nil {
			return err
		}
		if row.Status != "pending" {
			payment = row
			return ErrAlreadyProcessed
		}
		balance, err := db.Table("users").WhereEq("id", row.UserID).
			LockForUpdate().Value[int64](ctx, "balance_paisa")
		if err != nil {
			return err
		}
		credit := row.AmountPaisa
		txType := "online_recharge"
		if row.PaymentType == "plan_payment" && row.PlanID != nil {
			plan, err := model.Find[models.Plan](ctx, *row.PlanID)
			if err != nil {
				return err
			}
			expire := time.Now().AddDate(0, 0, 30)
			invoice := fmt.Sprintf("PLAN-%d-%d", time.Now().Unix(), row.UserID)
			sub := models.PlanSubscribe{
				PlanID: plan.ID, GatewayID: row.GatewayID, UserID: row.UserID,
				InvoiceNo: &invoice, PricePaisa: plan.PricePaisa,
				MaskingRatePaisa:    plan.MaskingRatePaisa,
				NonMaskingRatePaisa: plan.NonMaskingRatePaisa,
				TotalSMS:            plan.TotalSMS, Status: "approved", WillExpire: &expire,
			}
			if err := model.Create(ctx, &sub); err != nil {
				return err
			}
			user, err := model.Find[models.User](ctx, row.UserID)
			if err != nil {
				return err
			}
			user.PlanID = &plan.ID
			user.MaskingRatePaisa = plan.MaskingRatePaisa
			user.NonMaskingRatePaisa = plan.NonMaskingRatePaisa
			user.AllowAPI = plan.AllowAPI
			user.WillExpire = &expire
			user.BalancePaisa = balance + credit
			if err := model.Save(ctx, &user); err != nil {
				return err
			}
			txType = "plan_purchase"
		} else {
			if _, err := db.Table("users").WhereEq("id", row.UserID).
				Increment(ctx, "balance_paisa", credit); err != nil {
				return err
			}
			invoice := fmt.Sprintf("RECH-%d-%d", time.Now().Unix(), row.UserID)
			recharge := models.Recharge{UserID: row.UserID, GatewayID: row.GatewayID,
				AmountPaisa: credit, InvoiceNo: invoice, Status: "approved"}
			if err := model.Create(ctx, &recharge); err != nil {
				return err
			}
		}
		ledger := models.Transaction{UserID: row.UserID, Type: txType,
			AmountPaisa: credit, BalanceAfterPaisa: balance + credit,
			Reference: &providerRef}
		if err := model.Create(ctx, &ledger); err != nil {
			return err
		}
		row.Status = "completed"
		if transactionID != "" {
			row.TransactionID = &transactionID
		}
		if err := model.Save(ctx, &row); err != nil {
			return err
		}
		payment = row
		return nil
	})
	return payment, err
}

// MockComplete simulates a gateway callback in mock mode only.
func MockComplete(r *web.Request) *web.Response {
	if !mockEnabled(r) {
		return web.JSON(map[string]any{"status": "error",
			"message": "mock payments disabled"}).WithStatus(http.StatusForbidden)
	}
	ref := r.FormValue("provider_ref")
	if ref == "" {
		ref = r.URL.Query().Get("provider_ref")
	}
	payment, err := completePayment(r, ref, "mock-txn")
	if errors.Is(err, ErrAlreadyProcessed) {
		return web.JSON(map[string]any{"status": "already_processed",
			"payment_id": payment.ID})
	}
	if err != nil {
		return web.JSON(map[string]any{"status": "error", "message": err.Error()}).
			WithStatus(http.StatusBadRequest)
	}
	return web.JSON(map[string]any{"status": "completed", "payment_id": payment.ID,
		"amount_paisa": payment.AmountPaisa})
}

// Webhook is the shared PipraPay/SSLCommerz/bKash callback structure.
// Fail-closed: requires PAYMENTS_WEBHOOK_SECRET and a valid HMAC signature
// header (X-Payment-Signature, hex HMAC-SHA256 of the raw body). Live
// provider verification lands with credentials + Sophia approval.
func Webhook(driver string) func(*web.Request) *web.Response {
	return func(r *web.Request) *web.Response {
		secret := services.From(r).PaymentsWebhookSecret
		if secret == "" {
			return web.JSON(map[string]any{"status": "error",
				"message": "webhook not configured"}).WithStatus(http.StatusServiceUnavailable)
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			return web.Abort(http.StatusBadRequest)
		}
		mac := hmac.New(sha256.New, []byte(secret))
		mac.Write(body)
		expected := hex.EncodeToString(mac.Sum(nil))
		got := strings.TrimSpace(r.Header.Get("X-Payment-Signature"))
		if !hmac.Equal([]byte(expected), []byte(got)) {
			return web.JSON(map[string]any{"status": "error",
				"message": "invalid signature"}).WithStatus(http.StatusUnauthorized)
		}
		// Minimal field extraction without trusting amounts: the stored
		// online_payments row is the source of truth for credit.
		ref := extractField(string(body), "provider_ref", "pp_id", "tran_id", "payment_id")
		status := extractField(string(body), "status", "payment_status")
		if ref == "" {
			return web.JSON(map[string]any{"status": "error",
				"message": "missing provider reference"}).WithStatus(http.StatusBadRequest)
		}
		if status != "" && status != "completed" && status != "success" && status != "VALID" {
			// Mark failed if still pending.
			if row, err := model.Query[models.OnlinePayment]().
				WhereEq("provider_ref", ref).First(r); err == nil && row.Status == "pending" {
				row.Status = "failed"
				_ = model.Save(r, &row)
			}
			return web.JSON(map[string]any{"status": "ok"})
		}
		_ = driver
		payment, err := completePayment(r, ref, extractField(string(body), "transaction_id", "val_id"))
		if errors.Is(err, ErrAlreadyProcessed) {
			return web.JSON(map[string]any{"status": "ok", "idempotent": true})
		}
		if err != nil {
			return web.JSON(map[string]any{"status": "error", "message": err.Error()}).
				WithStatus(http.StatusBadRequest)
		}
		return web.JSON(map[string]any{"status": "ok", "payment_id": payment.ID,
			"amount": strconv.FormatInt(payment.AmountPaisa, 10)})
	}
}

func extractField(body string, names ...string) string {
	for _, name := range names {
		// JSON "name":"value" or form name=value
		for _, sep := range []string{`":"`, `": "`, "="} {
			needle := name + sep
			if i := strings.Index(body, needle); i >= 0 {
				rest := body[i+len(needle):]
				end := strings.IndexAny(rest, `",&}`)
				if end > 0 {
					return rest[:end]
				}
			}
		}
	}
	return ""
}
