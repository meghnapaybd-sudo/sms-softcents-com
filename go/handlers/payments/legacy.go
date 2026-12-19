package payments

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

// Legacy payment callbacks (PHP routes/user.php, App\Library\*): PayPal,
// Mollie, Paystack, Razorpay, MercadoPago, Flutterwave, Thawani,
// Instamojo, ToyyibPay, manual, PayU, PhonePe, Paytm, TapPayment and the
// PipraPay status return. The PHP classes verified the payment with the
// provider using credentials stored in the gateways table, then credited
// via session state.
//
// Evidence these are NOT live today: the live gateways table holds only
// 4 rows (live-schema snapshot) while the PHP GatewaySeeder seeds 14
// gateways with test/sandbox keys, and piprapay_transactions is the only
// online-payment table with rows. So this is fail-closed structure, not
// live wiring:
//
//   - No configured secret -> 503, never any credit.
//   - Credit only after a valid HMAC-SHA256 signature
//     (X-Payment-Signature header, hex, over the raw body for POST or the
//     raw query string for GET returns) AND a success status AND a
//     provider_ref matching a pending online_payments row. The stored
//     row is the source of truth for the amount; callback amounts are
//     never trusted.
//   - Idempotent: completePayment's status guard credits exactly once;
//     replays answer ok/idempotent.
//   - Real per-provider verification (provider API call with live
//     credentials) still needs Sophia's credentials + approval; until
//     then these endpoints cannot credit in production because no
//     secret is configured there.
//
// Secret resolution: LEGACY_PAYMENT_SECRET, falling back to the existing
// PAYMENTS_WEBHOOK_SECRET service setting.

type legacyDriver struct {
	// refFields are parameter names that may carry our provider_ref.
	refFields []string
	// txnFields carry the provider transaction id (recorded, not trusted).
	txnFields []string
	// successValues are lower-cased status values meaning "paid".
	// Empty means any present status field must still match one of the
	// generic success values.
	successValues []string
}

var legacyDrivers = map[string]legacyDriver{
	"paypal":      {refFields: []string{"provider_ref", "paymentId", "token"}, txnFields: []string{"PayerID", "transaction_id"}},
	"mollie":      {refFields: []string{"provider_ref", "id"}, txnFields: []string{"id"}},
	"paystack":    {refFields: []string{"provider_ref", "reference", "trxref"}, txnFields: []string{"reference"}},
	"razorpay":    {refFields: []string{"provider_ref", "razorpay_order_id"}, txnFields: []string{"razorpay_payment_id"}},
	"mercadopago": {refFields: []string{"provider_ref", "external_reference", "payment_id"}, txnFields: []string{"payment_id", "collection_id"}},
	"flutterwave": {refFields: []string{"provider_ref", "tx_ref", "transaction_id"}, txnFields: []string{"transaction_id"}},
	"thawani":     {refFields: []string{"provider_ref", "session_id"}, txnFields: []string{"session_id"}},
	"instamojo":   {refFields: []string{"provider_ref", "payment_request_id", "payment_id"}, txnFields: []string{"payment_id"}},
	"toyyibpay":   {refFields: []string{"provider_ref", "billcode", "order_id"}, txnFields: []string{"transaction_id", "billcode"}, successValues: []string{"1", "success", "completed"}},
	"manual":      {refFields: []string{"provider_ref"}, txnFields: []string{"transaction_id"}},
	"payu":        {refFields: []string{"provider_ref", "txnid", "mihpayid"}, txnFields: []string{"mihpayid"}, successValues: []string{"success", "completed"}},
	"phonepe":     {refFields: []string{"provider_ref", "merchantTransactionId", "transactionId"}, txnFields: []string{"transactionId"}},
	"paytm":       {refFields: []string{"provider_ref", "ORDERID", "TXNID"}, txnFields: []string{"TXNID"}, successValues: []string{"txn_success", "success", "completed"}},
	"tappayment":  {refFields: []string{"provider_ref", "tap_id", "id"}, txnFields: []string{"tap_id", "id"}},
	"piprapay":    {refFields: []string{"provider_ref", "pp_id"}, txnFields: []string{"transaction_id"}},
}

var genericSuccess = map[string]bool{
	"success": true, "successful": true, "completed": true, "complete": true,
	"paid": true, "valid": true, "approved": true, "captured": true,
}

// LegacyDrivers lists supported driver keys (for route wiring/docs).
func LegacyDrivers() []string {
	names := make([]string, 0, len(legacyDrivers))
	for name := range legacyDrivers {
		names = append(names, name)
	}
	return names
}

func legacySecret(r *web.Request) string {
	if s := strings.TrimSpace(os.Getenv("LEGACY_PAYMENT_SECRET")); s != "" {
		return s
	}
	return services.From(r).PaymentsWebhookSecret
}

// LegacyCallback is the fail-closed status/callback handler for one
// legacy gateway. Register at the PHP URL with the PHP verb.
func LegacyCallback(driver string) func(*web.Request) *web.Response {
	return func(r *web.Request) *web.Response {
		spec, ok := legacyDrivers[driver]
		if !ok {
			return web.JSON(map[string]any{"status": "error",
				"message": "unknown legacy gateway"}).WithStatus(http.StatusNotFound)
		}
		secret := legacySecret(r)
		if secret == "" {
			// Fail closed: without a configured secret nothing can be
			// verified, so nothing is credited (and no provider call
			// is made).
			return web.JSON(map[string]any{"status": "error", "driver": driver,
				"message": "legacy payment callback not configured"}).
				WithStatus(http.StatusServiceUnavailable)
		}
		body, _ := io.ReadAll(r.Body)
		signed := body
		if len(signed) == 0 {
			signed = []byte(r.URL.RawQuery)
		}
		mac := hmac.New(sha256.New, []byte(secret))
		mac.Write(signed)
		expected := hex.EncodeToString(mac.Sum(nil))
		got := strings.TrimSpace(r.Header.Get("X-Payment-Signature"))
		if got == "" || !hmac.Equal([]byte(expected), []byte(got)) {
			return web.JSON(map[string]any{"status": "error", "driver": driver,
				"message": "invalid signature"}).WithStatus(http.StatusUnauthorized)
		}

		params := callbackParams(r, body)
		ref := firstParam(params, append([]string{"provider_ref"}, spec.refFields...)...)
		if ref == "" {
			return web.JSON(map[string]any{"status": "error", "driver": driver,
				"message": "missing provider reference"}).WithStatus(http.StatusBadRequest)
		}
		status := strings.ToLower(firstParam(params,
			"status", "payment_status", "STATUS", "status_id", "result"))
		if status != "" && !isLegacySuccess(spec, status) {
			if row, err := model.Query[models.OnlinePayment]().
				WhereEq("provider_ref", ref).First(r); err == nil && row.Status == "pending" {
				row.Status = "failed"
				_ = model.Save(r, &row)
			}
			return legacyResult(r, driver, false, false)
		}
		payment, err := completePayment(r, ref, firstParam(params, spec.txnFields...))
		if errors.Is(err, ErrAlreadyProcessed) {
			return legacyResult(r, driver, payment.Status == "completed", true)
		}
		if err != nil {
			return web.JSON(map[string]any{"status": "error", "driver": driver,
				"message": "payment not found"}).WithStatus(http.StatusBadRequest)
		}
		return legacyResult(r, driver, true, false)
	}
}

func isLegacySuccess(spec legacyDriver, status string) bool {
	if genericSuccess[status] {
		return true
	}
	for _, v := range spec.successValues {
		if status == v {
			return true
		}
	}
	return false
}

// legacyResult: browser GET returns land on the success/failed page;
// POST callbacks get JSON.
func legacyResult(r *web.Request, driver string, ok, idempotent bool) *web.Response {
	if r.Method == http.MethodGet {
		if ok {
			return web.Redirect("/payment/success")
		}
		return web.Redirect("/payment/failed")
	}
	status := "ok"
	if !ok {
		status = "failed"
	}
	return web.JSON(map[string]any{"status": status, "driver": driver,
		"idempotent": idempotent})
}

func callbackParams(r *web.Request, body []byte) url.Values {
	params := url.Values{}
	for k, vs := range r.URL.Query() {
		params[k] = append(params[k], vs...)
	}
	if form, err := url.ParseQuery(string(body)); err == nil {
		for k, vs := range form {
			params[k] = append(params[k], vs...)
		}
	}
	var decoded map[string]any
	if err := json.Unmarshal(body, &decoded); err == nil {
		for k, v := range decoded {
			if s, ok := v.(string); ok {
				params.Set(k, s)
			}
		}
	}
	return params
}

func firstParam(params url.Values, names ...string) string {
	for _, name := range names {
		if v := strings.TrimSpace(params.Get(name)); v != "" {
			return v
		}
	}
	return ""
}

// LegacyCheckoutView is the PHP checkout-form page for gateways that had
// one (Paystack/Razorpay/PayU "view" routes). Without live credentials
// there is no checkout to render: fail closed with a pointer to billing.
func LegacyCheckoutView(driver string) func(*web.Request) *web.Response {
	return func(r *web.Request) *web.Response {
		return web.HTML("<!doctype html><html><head><meta charset=\"utf-8\">" +
			"<meta name=\"viewport\" content=\"width=device-width,initial-scale=1\">" +
			"<title>Payment unavailable</title><style>body{font-family:system-ui,sans-serif;margin:24px;line-height:1.55;overflow-wrap:anywhere}</style></head><body>" +
			"<h1>Online payment unavailable</h1><p>The " + driver +
			" checkout is not configured on this server. " +
			"Please use <a href=\"/billing\">Billing</a> to recharge.</p></body></html>").
			WithStatus(http.StatusServiceUnavailable)
	}
}

// PaymentSuccess / PaymentFailed are the browser return pages
// (PHP /payment/success, /payment/failed, /users/recharge/success,
// /users/recharge/failed). They never credit anything: credit happens
// only in a verified callback/webhook.
func PaymentSuccess(r *web.Request) *web.Response {
	return paymentResultPage("Payment received",
		"Thank you. If the payment was verified, your balance/plan is already updated — "+
			"check <a href=\"/billing\">Billing</a>. If it does not appear within a few "+
			"minutes, contact support with your transaction reference.")
}

func PaymentFailed(r *web.Request) *web.Response {
	return paymentResultPage("Payment failed",
		"The payment was not completed and no balance was credited. "+
			"You can try again from <a href=\"/billing\">Billing</a>.")
}

func paymentResultPage(title, body string) *web.Response {
	return web.HTML("<!doctype html><html><head><meta charset=\"utf-8\">" +
		"<meta name=\"viewport\" content=\"width=device-width,initial-scale=1\">" +
		"<title>" + title + " — SoftCents SMS</title></head><body>" +
		"<h1>" + title + "</h1><p>" + body + "</p>" +
		"<p><a href=\"/dashboard\">Dashboard</a> · <a href=\"/billing\">Billing</a></p>" +
		"</body></html>")
}
