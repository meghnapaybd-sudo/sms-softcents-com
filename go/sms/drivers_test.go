package sms

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// All driver tests run against httptest servers on loopback. No test may
// point a driver at a real provider: that would send a real SMS.

func TestGatewayFromConfigDefaultsToMockAndFailsClosed(t *testing.T) {
	if gw, name := GatewayFromConfig("", false, DriverConfig{}); name != "mock" {
		t.Fatalf("empty selection = %q (%T), want mock", name, gw)
	}
	if gw, name := GatewayFromConfig("mock", true, DriverConfig{}); name != "mock" {
		t.Fatalf("mock selection = %q (%T), want mock", name, gw)
	}
	// Real driver but live sending not enabled: fail closed.
	gw, _ := GatewayFromConfig("anbernet", false, DriverConfig{Account: "a", Password: "p"})
	if _, err := gw.Send(context.Background(), Outbound{To: "01712345678", From: "SoftCents", Body: "hi"}); err == nil {
		t.Fatal("driver without live flag must not send")
	}
	// Live enabled but credentials missing: fail closed.
	gw, _ = GatewayFromConfig("whiteinfobd", true, DriverConfig{})
	if _, err := gw.Send(context.Background(), Outbound{To: "01712345678", From: "SoftCents", Body: "hi"}); err == nil {
		t.Fatal("driver without credentials must not send")
	}
	// Unknown driver: fail closed.
	gw, _ = GatewayFromConfig("nope", true, DriverConfig{})
	if _, err := gw.Send(context.Background(), Outbound{To: "01712345678", From: "SoftCents", Body: "hi"}); err == nil {
		t.Fatal("unknown driver must not send")
	}
}

func TestNewDriverRequiresCredentials(t *testing.T) {
	for name, cfg := range map[string]DriverConfig{
		"anbernet":    {},
		"whiteinfobd": {},
		"sys":         {APIKey: "k"},
		"panel":       {APIKey: "k", ClientID: "c"}, // no BaseURL
		"twilio":      {AccountSID: "ACx"},
		"unknown":     {},
	} {
		if _, err := NewDriver(name, cfg); !errors.Is(err, ErrDriverNotConfigured) {
			t.Fatalf("NewDriver(%q) err = %v, want ErrDriverNotConfigured", name, err)
		}
	}
}

func TestAnbernetDriverSendsAndParsesMessageID(t *testing.T) {
	var gotPath string
	var gotBody map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &gotBody)
		w.Header().Set("Content-Type", "application/json")
		// Anbernet wraps replies in a [body, status] tuple.
		_, _ = w.Write([]byte(`[{"status":"success","messageids":[{"messageid":"abc-123"}]},200]`))
	}))
	defer server.Close()

	driver, err := NewDriver("anbernet", DriverConfig{
		BaseURL: server.URL, Account: "acct", Password: "secret",
	})
	if err != nil {
		t.Fatal(err)
	}
	result, err := driver.Send(context.Background(), Outbound{
		To: "01712345678", From: "SoftCents", Body: "আসসালামু আলাইকুম", Masking: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.ProviderID != "abc-123" || result.Status != "sent" {
		t.Fatalf("result = %+v", result)
	}
	if gotPath != "/api/v1/sendsms" {
		t.Fatalf("path = %q", gotPath)
	}
	if gotBody["account"] != "acct" || gotBody["senderid"] != "SoftCents" ||
		gotBody["transtype"] != "T" {
		t.Fatalf("payload = %v", gotBody)
	}
	receivers, _ := gotBody["receivers"].([]any)
	if len(receivers) != 1 || receivers[0] != "8801712345678" {
		t.Fatalf("receivers = %v", gotBody["receivers"])
	}
}

func TestWhiteInfoBDDriverSendsWithBearerKey(t *testing.T) {
	var gotAuth string
	var gotBody map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &gotBody)
		_, _ = w.Write([]byte(`{"code":1000,"status":"processing","message_id":"w-1"}`))
	}))
	defer server.Close()

	driver, err := NewDriver("whiteinfobd", DriverConfig{BaseURL: server.URL, APIKey: "key-1"})
	if err != nil {
		t.Fatal(err)
	}
	result, err := driver.Send(context.Background(), Outbound{
		To: "8801712345678", From: "SoftCents", Body: "hello",
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.ProviderID != "w-1" {
		t.Fatalf("result = %+v", result)
	}
	if gotAuth != "Bearer key-1" {
		t.Fatalf("auth header = %q", gotAuth)
	}
	if gotBody["numbers"] != "8801712345678" || gotBody["body"] != "hello" {
		t.Fatalf("payload = %v", gotBody)
	}
}

func TestSysDriverStatusZeroMeansAccepted(t *testing.T) {
	var gotPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		_, _ = w.Write([]byte(`{"Status":"0","MessageId":"sys-9"}`))
	}))
	defer server.Close()

	driver, err := NewDriver("sys", DriverConfig{
		BaseURL: server.URL, APIKey: "k", SecretKey: "s",
	})
	if err != nil {
		t.Fatal(err)
	}
	result, err := driver.Send(context.Background(), Outbound{
		To: "01712345678", From: "SoftCents", Body: "hello",
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.ProviderID != "sys-9" || gotPath != "/sendtext" {
		t.Fatalf("result = %+v path = %q", result, gotPath)
	}

	// Non-zero Status is a rejection, not a send.
	reject := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"Status":"5","Message":"insufficient balance"}`))
	}))
	defer reject.Close()
	driver, _ = NewDriver("sys", DriverConfig{BaseURL: reject.URL, APIKey: "k", SecretKey: "s"})
	if _, err := driver.Send(context.Background(), Outbound{
		To: "01712345678", From: "SoftCents", Body: "hello",
	}); err == nil {
		t.Fatal("sys Status != 0 must error")
	}
}

func TestPanelDriverErrorCodeEnvelope(t *testing.T) {
	var gotBody map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &gotBody)
		_, _ = w.Write([]byte(`{"errorCode":0,"errorDescription":"Success","data":"ok"}`))
	}))
	defer server.Close()

	driver, err := NewDriver("panel", DriverConfig{
		BaseURL: server.URL + "/api/v2/SendSMS", APIKey: "k", ClientID: "c",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := driver.Send(context.Background(), Outbound{
		To: "01712345678", From: "SoftCents", Body: "আসসালামু আলাইকুম",
	}); err != nil {
		t.Fatal(err)
	}
	if gotBody["ApiKey"] != "k" || gotBody["ClientId"] != "c" ||
		gotBody["MobileNumbers"] != "8801712345678" || gotBody["Is_Unicode"] != true {
		t.Fatalf("payload = %v", gotBody)
	}

	reject := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"errorCode":1007,"errorDescription":"insufficient balance","data":null}`))
	}))
	defer reject.Close()
	driver, _ = NewDriver("panelsms", DriverConfig{BaseURL: reject.URL, APIKey: "k", ClientID: "c"})
	if _, err := driver.Send(context.Background(), Outbound{
		To: "01712345678", From: "SoftCents", Body: "hello",
	}); err == nil {
		t.Fatal("panel errorCode != 0 must error")
	}
}

func TestTwilioDriverFormPostWithBasicAuth(t *testing.T) {
	var gotPath, gotUser string
	var gotForm url.Values
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotUser, _, _ = r.BasicAuth()
		_ = r.ParseForm()
		gotForm = r.PostForm
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"sid":"SM123","status":"queued"}`))
	}))
	defer server.Close()

	driver, err := NewDriver("twilio", DriverConfig{
		BaseURL: server.URL, AccountSID: "ACtest", AuthToken: "token", From: "+15550001111",
	})
	if err != nil {
		t.Fatal(err)
	}
	result, err := driver.Send(context.Background(), Outbound{
		To: "01712345678", From: "SoftCents", Body: "hello",
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.ProviderID != "SM123" || result.Status != "queued" {
		t.Fatalf("result = %+v", result)
	}
	if gotPath != "/2010-04-01/Accounts/ACtest/Messages.json" || gotUser != "ACtest" {
		t.Fatalf("path = %q user = %q", gotPath, gotUser)
	}
	if gotForm.Get("To") != "+8801712345678" || gotForm.Get("From") != "+15550001111" ||
		gotForm.Get("Body") != "hello" {
		t.Fatalf("form = %v", gotForm)
	}
}

func TestDriverHTTPErrorDoesNotLeakCredentials(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"message":"bad key"}`))
	}))
	defer server.Close()

	driver, err := NewDriver("whiteinfobd", DriverConfig{BaseURL: server.URL, APIKey: "super-secret-key"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = driver.Send(context.Background(), Outbound{
		To: "01712345678", From: "SoftCents", Body: "hello",
	})
	if err == nil {
		t.Fatal("HTTP 401 must error")
	}
	if strings.Contains(err.Error(), "super-secret-key") {
		t.Fatalf("error leaks credential: %v", err)
	}
}

func TestParseDLRPerDriver(t *testing.T) {
	cases := []struct {
		driver string
		params url.Values
		id     string
		status string
	}{
		{"anbernet", url.Values{"messageid": {"m1"}, "status": {"4"}}, "m1", "delivered"},
		{"anbernet", url.Values{"messageid": {"m1"}, "dlr_status": {"DELIVRD"}}, "m1", "delivered"},
		{"whiteinfobd", url.Values{"message_id": {"w1"}, "status": {"delivered"}}, "w1", "delivered"},
		{"sys", url.Values{"MessageId": {"s1"}, "Status": {"0"}}, "s1", "sent"},
		{"panel", url.Values{"message_id": {"p1"}, "errorCode": {"0"}}, "p1", "sent"},
		{"twilio", url.Values{"MessageSid": {"SM1"}, "MessageStatus": {"undelivered"}}, "SM1", "undelivered"},
		{"twilio", url.Values{"MessageSid": {"SM1"}, "MessageStatus": {"failed"}}, "SM1", "failed"},
		{"", url.Values{"id": {"x1"}, "status": {"something-unknown"}}, "x1", "queued"},
	}
	for _, tc := range cases {
		dlr, err := ParseDLR(tc.driver, tc.params)
		if err != nil {
			t.Fatalf("ParseDLR(%q, %v): %v", tc.driver, tc.params, err)
		}
		if dlr.ProviderID != tc.id || dlr.Status != tc.status {
			t.Fatalf("ParseDLR(%q, %v) = %+v, want id=%q status=%q",
				tc.driver, tc.params, dlr, tc.id, tc.status)
		}
	}
	if _, err := ParseDLR("twilio", url.Values{"MessageStatus": {"delivered"}}); !errors.Is(err, ErrDLRUnrecognized) {
		t.Fatalf("missing id err = %v, want ErrDLRUnrecognized", err)
	}
}

func TestConfigFromEnvReadsOnlyNamedVars(t *testing.T) {
	env := map[string]string{
		"ANBERNET_ACCOUNT": "acct", "ANBERNET_PASSWORD": "pw",
		"WHITEINFOBD_API_KEY": "wk",
	}
	cfg := ConfigFromEnv("anbernet", func(key string) string { return env[key] })
	if cfg.Account != "acct" || cfg.Password != "pw" || cfg.APIKey != "" {
		t.Fatalf("cfg = %+v", cfg)
	}
}
