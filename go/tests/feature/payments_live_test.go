package feature_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// Fake PipraPay provider: checkout/redirect + verify-payment, with a
// mutable verify status so tests can drive pending/completed/failed.
type fakePipraPay struct {
	status string
	amount string
}

func (f *fakePipraPay) server(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/api/checkout/redirect", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("MHS-PIPRAPAY-API-KEY") != "test-piprapay-key" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body["amount"] != "200.00" || body["currency"] != "BDT" {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]any{"error": "bad amount"})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"pp_url": "https://pay.example.test/checkout/pp_test_1",
			"pp_id":  "pp_test_1",
		})
	})
	mux.HandleFunc("/api/verify-payment", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("MHS-PIPRAPAY-API-KEY") != "test-piprapay-key" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status":         f.status,
			"amount":         f.amount,
			"transaction_id": "txn_test_1",
		})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func livePaymentsClient(t *testing.T, providerURL string) *laraveltest.Client {
	t.Helper()
	return tests.New(t, laraveltest.Env(map[string]string{
		"PAYMENTS_MOCK":     "false",
		"PIPRAPAY_API_KEY":  "test-piprapay-key",
		"PIPRAPAY_BASE_URL": providerURL + "/api",
		"APP_URL":           "https://sms.example.test",
	}))
}

func TestLivePipraPayCheckoutWebhookCreditsOnce(t *testing.T) {
	provider := &fakePipraPay{status: "pending", amount: "200.00"}
	client := livePaymentsClient(t, provider.server(t).URL)
	user := client.Create(factories.User, func(u *models.User) { u.BalancePaisa = 1000 })
	gateway := models.PaymentGateway{
		Name: "SoftCents E-Pay", Driver: "softcentsepay", Mode: "Live",
		Status: true, Currency: "BDT",
	}
	if err := model.Create(client.Context(), &gateway); err != nil {
		t.Fatal(err)
	}

	// Live checkout returns the provider hosted-checkout URL.
	resp := client.ActingAs(&user).PostJSON("/payments/checkout", map[string]any{
		"gateway_id": gateway.ID, "amount_paisa": 20000, "phone": "01712345678",
	}).AssertOK()
	_ = resp
	client.AssertDatabaseHas("online_payments", db.Values{
		"user_id": user.ID, "provider_ref": "pp_test_1", "status": "pending",
		"amount_paisa": int64(20000),
	})

	// Forged webhook claiming completion while the provider still
	// says pending credits nothing.
	client.PostJSON("/pipra-pay/webhook/recharge", map[string]any{
		"pp_id": "pp_test_1", "status": "completed", "amount": "99999",
	}).AssertOK()
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "balance_paisa": int64(1000)})

	// Provider confirms completion: webhook credits exactly once,
	// replay is idempotent, browser return does not double-credit.
	provider.status = "completed"
	client.PostJSON("/pipra-pay/webhook/recharge", map[string]any{
		"pp_id": "pp_test_1", "status": "completed",
	}).AssertOK()
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "balance_paisa": int64(21000)})
	client.PostJSON("/pipra-pay/webhook/recharge", map[string]any{
		"pp_id": "pp_test_1", "status": "completed",
	}).AssertOK()
	client.ActingAs(&user).Get("/users/pipra-pay/status?pp_id=pp_test_1").
		AssertRedirect("/payment/success")
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "balance_paisa": int64(21000)})
	client.AssertDatabaseHas("online_payments", db.Values{
		"provider_ref": "pp_test_1", "status": "completed",
		"transaction_id": "txn_test_1",
	})
}

func TestLivePipraPayAmountMismatchAndRefusals(t *testing.T) {
	provider := &fakePipraPay{status: "completed", amount: "1.00"}
	client := livePaymentsClient(t, provider.server(t).URL)
	user := client.Create(factories.User, func(u *models.User) { u.BalancePaisa = 1000 })
	gateway := models.PaymentGateway{
		Name: "SoftCents E-Pay", Driver: "piprapay", Mode: "Live",
		Status: true, Currency: "BDT",
	}
	ssl := models.PaymentGateway{
		Name: "Sslcommerz", Driver: "sslcommerz", Mode: "Sandbox",
		Status: true, Currency: "BDT",
	}
	for _, row := range []*models.PaymentGateway{&gateway, &ssl} {
		if err := model.Create(client.Context(), row); err != nil {
			t.Fatal(err)
		}
	}

	// Driver without live wiring refuses (no silent mock credit).
	client.ActingAs(&user).From("/payments/checkout").Post("/payments/checkout", url.Values{
		"gateway_id": {strconv.FormatInt(ssl.ID, 10)}, "amount_paisa": {"20000"},
	}).AssertRedirectBackWithErrors("gateway_id")

	// Amount mismatch at verify: no credit, row stays pending.
	client.ActingAs(&user).PostJSON("/payments/checkout", map[string]any{
		"gateway_id": gateway.ID, "amount_paisa": 20000,
	}).AssertOK()
	client.PostJSON("/pipra-pay/webhook/recharge", map[string]any{
		"pp_id": "pp_test_1", "status": "completed",
	}).AssertOK()
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "balance_paisa": int64(1000)})
	client.AssertDatabaseHas("online_payments", db.Values{
		"provider_ref": "pp_test_1", "status": "pending",
	})

	// Unknown pp_id webhook credits nothing.
	client.PostJSON("/pipra-pay/webhook/recharge", map[string]any{
		"pp_id": "pp_unknown", "status": "completed",
	}).AssertOK()
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "balance_paisa": int64(1000)})
}
