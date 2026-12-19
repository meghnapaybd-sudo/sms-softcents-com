package feature_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/database/factories"
	"app/handlers/api"
	"app/handlers/legacy"
	"app/handlers/payments"
	"app/models"
	"app/tests"
)

// Chunk B handlers are not wired into routes/*.go yet (route lines are
// handed to the integrator), so these tests invoke handlers directly
// with the test app's context (DB + services).

func callHandler(ctx context.Context, handler func(*web.Request) *web.Response,
	method, target, body string, headers map[string]string) *web.Response {
	var reader *strings.Reader
	if body != "" {
		reader = strings.NewReader(body)
	} else {
		reader = strings.NewReader("")
	}
	req := httptest.NewRequest(method, target, reader)
	if body != "" {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	return handler(web.NewRequest(req).WithContext(ctx))
}

func decodeBody(t *testing.T, res *web.Response) map[string]any {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal(res.Body, &out); err != nil {
		t.Fatalf("body is not JSON: %v (%s)", err, res.Body)
	}
	return out
}

func TestLegacyRedirectMaps(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	cases := map[string]string{
		"/users/quick-sms":        "/quick-sms",
		"/users/dashboard":        "/dashboard",
		"/customer":               "/dashboard",
		"/sp/customers":           "/reseller/customers",
		"/ssp/white-label":        "/reseller/white-label",
		"/admin/senderips":        "/admin/sender-ips",
		"/admin/recharges":        "/admin/billing",
		"/superadmin":             "/admin",
		"/users/reports/expenses": "/reports",
	}
	for from, want := range cases {
		target, ok := legacy.GETRedirects[from]
		if !ok || target != want {
			t.Fatalf("GETRedirects[%q] = %q (ok=%v), want %q", from, target, ok, want)
		}
		res := callHandler(ctx, legacy.Redirect(target), "GET", from+"?page=2", "", nil)
		if res.Status != http.StatusMovedPermanently {
			t.Fatalf("%s: status %d, want 301", from, res.Status)
		}
		if loc := res.Header.Get("Location"); loc != want+"?page=2" {
			t.Fatalf("%s: Location %q, want %q", from, loc, want+"?page=2")
		}
	}
	// No self-redirects, no empty targets.
	for from, to := range legacy.GETRedirects {
		if from == to || to == "" || !strings.HasPrefix(to, "/") {
			t.Fatalf("bad redirect %q -> %q", from, to)
		}
	}
	for from, to := range legacy.POSTRedirects {
		res := callHandler(ctx, legacy.PostRedirect(to), "POST", from, "", nil)
		if res.Status != http.StatusPermanentRedirect || res.Header.Get("Location") != to {
			t.Fatalf("POST %s: status %d Location %q, want 308 %q",
				from, res.Status, res.Header.Get("Location"), to)
		}
	}
}

func TestLegacyDocsAndDownloads(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	for name, handler := range map[string]func(*web.Request) *web.Response{
		"docs": legacy.DocsIndex, "integrations": legacy.Integrations,
		"bulksmsbd": legacy.BulkSmsBdDoc, "smspanel": legacy.SmsPanelDoc,
		"swagger": legacy.Swagger,
	} {
		res := callHandler(ctx, handler, "GET", "/docs", "", nil)
		if res.Status != http.StatusOK || !strings.Contains(string(res.Body), "SoftCents") {
			t.Fatalf("%s page: status %d", name, res.Status)
		}
	}

	res := callHandler(ctx, legacy.OpenAPIJSON, "GET", "/api-docs/openapi.json", "", nil)
	spec := decodeBody(t, res)
	if spec["openapi"] != "3.0.3" {
		t.Fatalf("openapi version = %v", spec["openapi"])
	}
	paths, _ := spec["paths"].(map[string]any)
	for _, p := range []string{"/smsapi", "/api/v2/SendSMS", "/api/v2/SenderId", "/send-message"} {
		if _, ok := paths[p]; !ok {
			t.Fatalf("openapi paths missing %s", p)
		}
	}

	// Known type, unpublished file -> clear 404 with the type list.
	req := httptest.NewRequest("GET", "/download-sdk/php", nil)
	req.SetPathValue("type", "php")
	res = legacy.DownloadSDK(web.NewRequest(req).WithContext(ctx))
	if res.Status != http.StatusNotFound {
		t.Fatalf("download-sdk/php status %d, want 404", res.Status)
	}
	body := decodeBody(t, res)
	if body["success"] != false || body["file"] != "softcents-sms-php-sdk.zip" {
		t.Fatalf("download 404 body wrong: %v", body)
	}
	// Unknown type -> 404 too.
	req = httptest.NewRequest("GET", "/download-module/nope", nil)
	req.SetPathValue("type", "nope")
	res = legacy.DownloadModule(web.NewRequest(req).WithContext(ctx))
	if res.Status != http.StatusNotFound {
		t.Fatalf("download-module/nope status %d, want 404", res.Status)
	}
}

func makeAPIKey(t *testing.T, client *laraveltest.Client, userID int64) string {
	t.Helper()
	plain, key, err := models.NewAPIKey(userID, "test")
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &key); err != nil {
		t.Fatal(err)
	}
	return plain
}

func TestCompatAliasesSenderIdSendMessageBalance(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	user := client.Create(factories.User, func(u *models.User) { u.BalancePaisa = 10000 })
	plain := makeAPIKey(t, client, user.ID)
	sender := models.SenderID{UserID: user.ID, Name: "SoftCents", Masking: true, Status: "approved"}
	if err := model.Create(ctx, &sender); err != nil {
		t.Fatal(err)
	}

	// SenderId without key -> 1001 envelope.
	res := callHandler(ctx, api.SmsPanelSenderIDs, "GET", "/api/v2/SenderId", "", nil)
	if decodeBody(t, res)["errorCode"] != float64(1001) {
		t.Fatalf("SenderId unauthenticated: %s", res.Body)
	}
	res = callHandler(ctx, api.SmsPanelSenderIDs, "GET",
		"/api/v2/SenderId?ApiKey="+plain, "", nil)
	body := decodeBody(t, res)
	data, _ := body["data"].([]any)
	if body["errorCode"] != float64(0) || len(data) != 1 {
		t.Fatalf("SenderId body: %s", res.Body)
	}
	first, _ := data[0].(map[string]any)
	if first["senderId"] != "SoftCents" || first["senderIdType"] != float64(1) {
		t.Fatalf("SenderId entry: %v", first)
	}

	// check-balance PHP shape.
	res = callHandler(ctx, api.CheckBalance, "GET", "/check-balance?api_key="+plain, "", nil)
	body = decodeBody(t, res)
	if body["response_code"] != float64(1000) || body["balance"] != float64(100) {
		t.Fatalf("check-balance body: %s", res.Body)
	}
	res = callHandler(ctx, api.CheckBalance, "GET", "/check-balance?api_key=wrong", "", nil)
	if res.Status != http.StatusUnauthorized {
		t.Fatalf("check-balance wrong key status %d", res.Status)
	}

	// send-message via mock gateway debits once.
	res = callHandler(ctx, api.SendMessage, "POST", "/send-message",
		"api_key="+plain+"&numbers=01712345678&contents=Hello", nil)
	body = decodeBody(t, res)
	if body["success"] != true || body["response_code"] != float64(1000) {
		t.Fatalf("send-message body: %s", res.Body)
	}
	client.AssertDatabaseCount("messages", 1)
}

func TestGatewayBalancesAdminOnlyReadOnly(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := client.Create(factories.User, func(u *models.User) { u.Role = models.RoleAdmin })
	customer := client.Create(factories.User)
	adminKey := makeAPIKey(t, client, admin.ID)
	customerKey := makeAPIKey(t, client, customer.ID)

	balance := int64(12345)
	status := "ok"
	gateway := models.SmsGateway{Name: "Mock GW", Driver: "mock", Priority: 1,
		Status: true, LastBalancePaisa: &balance, LastBalanceStatus: &status}
	if err := model.Create(ctx, &gateway); err != nil {
		t.Fatal(err)
	}

	res := callHandler(ctx, api.GatewayBalances, "GET", "/api/v1/gateways/balances", "", nil)
	if res.Status != http.StatusUnauthorized {
		t.Fatalf("gateway balances unauthenticated status %d", res.Status)
	}
	res = callHandler(ctx, api.GatewayBalances, "GET",
		"/api/v1/gateways/balances?api_key="+customerKey, "", nil)
	if res.Status != http.StatusForbidden {
		t.Fatalf("gateway balances customer status %d", res.Status)
	}
	res = callHandler(ctx, api.GatewayBalances, "GET",
		"/api/v1/gateways/balances?api_key="+adminKey, "", nil)
	body := decodeBody(t, res)
	gateways, _ := body["gateways"].(map[string]any)
	if body["success"] != true || len(gateways) != 1 {
		t.Fatalf("gateway balances body: %s", res.Body)
	}
}

func signLegacy(secret, payload string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(payload))
	return hex.EncodeToString(mac.Sum(nil))
}

func TestLegacyPaymentCallbackFailClosedAndIdempotent(t *testing.T) {
	// No secret configured -> 503, no credit.
	client := tests.New(t)
	ctx := client.Context()
	user := client.Create(factories.User, func(u *models.User) { u.BalancePaisa = 1000 })
	ref := "legacy_test_ref"
	payment := models.OnlinePayment{UserID: user.ID, Driver: "paypal",
		PaymentType: "recharge_payment", AmountPaisa: 5000, Status: "pending",
		ProviderRef: &ref}
	if err := model.Create(ctx, &payment); err != nil {
		t.Fatal(err)
	}
	payload := "provider_ref=" + ref + "&status=completed"
	res := callHandler(ctx, payments.LegacyCallback("paypal"), "POST",
		"/users/payment/paypal", payload, nil)
	if res.Status != http.StatusServiceUnavailable {
		t.Fatalf("unconfigured callback status %d, want 503 (%s)", res.Status, res.Body)
	}
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "balance_paisa": 1000})

	// Secret configured: bad signature -> 401, still no credit.
	client2 := tests.New(t, laraveltest.Env(map[string]string{
		"PAYMENTS_WEBHOOK_SECRET": "test-legacy-secret",
	}))
	ctx2 := client2.Context()
	user2 := client2.Create(factories.User, func(u *models.User) { u.BalancePaisa = 1000 })
	payment2 := models.OnlinePayment{UserID: user2.ID, Driver: "razorpay",
		PaymentType: "recharge_payment", AmountPaisa: 5000, Status: "pending",
		ProviderRef: &ref}
	if err := model.Create(ctx2, &payment2); err != nil {
		t.Fatal(err)
	}
	res = callHandler(ctx2, payments.LegacyCallback("razorpay"), "POST",
		"/users/razorpay/status", payload,
		map[string]string{"X-Payment-Signature": "deadbeef"})
	if res.Status != http.StatusUnauthorized {
		t.Fatalf("bad signature status %d, want 401", res.Status)
	}
	client2.AssertDatabaseHas("users", db.Values{"id": user2.ID, "balance_paisa": 1000})

	// Valid signature credits exactly once; replay is idempotent.
	headers := map[string]string{
		"X-Payment-Signature": signLegacy("test-legacy-secret", payload),
	}
	res = callHandler(ctx2, payments.LegacyCallback("razorpay"), "POST",
		"/users/razorpay/status", payload, headers)
	if res.Status != http.StatusOK {
		t.Fatalf("valid callback status %d (%s)", res.Status, res.Body)
	}
	client2.AssertDatabaseHas("users", db.Values{"id": user2.ID, "balance_paisa": 6000})
	res = callHandler(ctx2, payments.LegacyCallback("razorpay"), "POST",
		"/users/razorpay/status", payload, headers)
	body := decodeBody(t, res)
	if body["idempotent"] != true {
		t.Fatalf("replay not idempotent: %s", res.Body)
	}
	client2.AssertDatabaseHas("users", db.Values{"id": user2.ID, "balance_paisa": 6000})

	// Success/failed return pages render and never credit.
	res = callHandler(ctx2, payments.PaymentSuccess, "GET", "/payment/success", "", nil)
	if res.Status != http.StatusOK || !strings.Contains(string(res.Body), "Payment received") {
		t.Fatalf("success page status %d", res.Status)
	}
	res = callHandler(ctx2, payments.PaymentFailed, "GET", "/payment/failed", "", nil)
	if res.Status != http.StatusOK {
		t.Fatalf("failed page status %d", res.Status)
	}
}

// Regression: PHP $request->... reads JSON bodies, so Node/axios customers
// POSTing JSON to /api/v1/send-sms worked on PHP but got 401 on Go when
// compatParam only read query + form. Combined "clientId:clientSecret"
// and ClientId/account_id aliases are PHP behaviour too.
func TestSendMessageJSONBodyClientSecret(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	secret := "test-secret-value"
	hash := models.HashAPIKey(secret)
	clientID := "cid123"
	user := client.Create(factories.User, func(u *models.User) {
		u.BalancePaisa = 10000
		u.AllowAPI = true
		u.ClientID = &clientID
		u.ClientSecretHash = &hash
	})
	sender := models.SenderID{UserID: user.ID, Name: "SoftCents", Masking: true, Status: "approved"}
	if err := model.Create(ctx, &sender); err != nil {
		t.Fatal(err)
	}
	jsonCT := map[string]string{"Content-Type": "application/json"}

	// JSON body with clientId/clientSecret pair.
	res := callHandler(ctx, api.SendMessage, "POST", "/api/v1/send-sms",
		`{"clientId":"cid123","clientSecret":"`+secret+`","numbers":"01712345678","contents":"Hello","senderId":"SoftCents"}`, jsonCT)
	if body := decodeBody(t, res); body["success"] != true {
		t.Fatalf("JSON pair send: %s", res.Body)
	}
	// JSON body with combined id:secret in the secret field.
	res = callHandler(ctx, api.SendMessage, "POST", "/api/v1/send-sms",
		`{"clientSecret":"cid123:`+secret+`","numbers":"01712345678","contents":"Hello","senderId":"SoftCents"}`, jsonCT)
	if body := decodeBody(t, res); body["success"] != true {
		t.Fatalf("JSON combined send: %s", res.Body)
	}
	// JSON check-balance with account_id alias.
	res = callHandler(ctx, api.CheckBalance, "POST", "/api/v1/check-balance",
		`{"account_id":"cid123","client_secret":"`+secret+`"}`, jsonCT)
	if body := decodeBody(t, res); body["success"] != true {
		t.Fatalf("JSON check-balance: %s", res.Body)
	}
	client.AssertDatabaseCount("messages", 2)
}
