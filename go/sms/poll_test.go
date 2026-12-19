package sms

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// Poll tests run against httptest servers on loopback only; no test may
// point a driver at a real provider.

func TestMockAndDisabledPolling(t *testing.T) {
	ctx := context.Background()
	mock := &MockGateway{Incoming: []IncomingMessage{{ProviderID: "m1", Sender: "01712345678", Receiver: "8809639189627", Body: "hi"}}}
	incoming, err := mock.PollIncoming(ctx)
	if err != nil || len(incoming) != 1 {
		t.Fatalf("mock PollIncoming = %v, %v", incoming, err)
	}
	balance, err := mock.CheckBalance(ctx)
	if err != nil || !balance.Success || balance.BalanceTaka != nil {
		t.Fatalf("mock CheckBalance = %+v, %v", balance, err)
	}
	dlrs, err := mock.PollDLR(ctx, []string{"a", "b"})
	if err != nil || len(dlrs) != 2 || dlrs[0].Status != "sent" {
		t.Fatalf("mock PollDLR = %v, %v", dlrs, err)
	}

	disabled := DisabledGateway{Name: "anbernet"}
	if _, err := disabled.PollIncoming(ctx); err == nil {
		t.Fatal("disabled PollIncoming must fail closed")
	}
	if _, err := disabled.CheckBalance(ctx); err == nil {
		t.Fatal("disabled CheckBalance must fail closed")
	}
	if _, err := disabled.PollDLR(ctx, []string{"a"}); err == nil {
		t.Fatal("disabled PollDLR must fail closed")
	}
}

func TestAnbernetPollIncomingParsesAndFailsClosed(t *testing.T) {
	var gotQuery string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"messages":[
			{"senderid":"8801712345678","destaddr":"8809639189627","message":"Hello","messageid":"in-1","arrivaldate":"2026-12-18 10:30:00"},
			{"senderid":"","message":"skip me"},
			{"from":"8801812345678","msisdn":"8809639189627","message":"Second","id":42}
		]}`))
	}))
	defer server.Close()

	driver, err := NewDriver("anbernet", DriverConfig{
		Account: "acct", Password: "pw",
		IncomingURL: server.URL, IncomingMSISDN: "8809639189627", IncomingPassword: "inpw",
	})
	if err != nil {
		t.Fatal(err)
	}
	poller := driver.(InboxPoller)
	messages, err := poller.PollIncoming(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(messages) != 2 {
		t.Fatalf("messages = %+v, want 2 (empty sender skipped)", messages)
	}
	if messages[0].ProviderID != "in-1" || messages[0].Body != "Hello" ||
		messages[0].ReceivedAt.Hour() != 10 || len(messages[0].Raw) == 0 {
		t.Fatalf("first message = %+v", messages[0])
	}
	if messages[1].ProviderID != "42" || messages[1].Sender != "8801812345678" {
		t.Fatalf("second message = %+v", messages[1])
	}
	if !strings.Contains(gotQuery, "account=acct") || !strings.Contains(gotQuery, "incoming_password=inpw") {
		t.Fatalf("query = %s", gotQuery)
	}

	// No incoming password: fail closed before any network call
	// (the PHP 'secret' fallback is not reproduced).
	noPassword, err := NewDriver("anbernet", DriverConfig{Account: "acct", Password: "pw", IncomingURL: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := noPassword.(InboxPoller).PollIncoming(context.Background()); !errors.Is(err, ErrDriverNotConfigured) {
		t.Fatalf("err = %v, want ErrDriverNotConfigured", err)
	}
}

func TestAnbernetBalanceAndDLR(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v1/balance":
			_, _ = w.Write([]byte(`{"Balance Status":"demo:1250.50000000"}`))
		case "/api/v1/dlrcheck":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body["messageid"] == "ok-1" {
				_, _ = w.Write([]byte(`{"messageid":"ok-1","status":"4"}`))
			} else {
				_, _ = w.Write([]byte(`[{"messageid":"bad-1","dlr_status":"failed"}]`))
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	driver, err := NewDriver("anbernet", DriverConfig{
		BaseURL: server.URL, Account: "acct", Password: "pw", Token: "tok",
	})
	if err != nil {
		t.Fatal(err)
	}
	balance, err := driver.(BalanceChecker).CheckBalance(context.Background())
	if err != nil || !balance.Success || balance.BalanceTaka == nil || *balance.BalanceTaka != 1250.5 {
		t.Fatalf("balance = %+v, %v", balance, err)
	}
	dlrs, err := driver.(DLRPoller).PollDLR(context.Background(), []string{"ok-1", "bad-1"})
	if err != nil || len(dlrs) != 2 || dlrs[0].Status != "delivered" || dlrs[1].Status != "failed" {
		t.Fatalf("dlrs = %+v, %v", dlrs, err)
	}

	// API-key-only auth: connected without a network call (PHP parity).
	// BaseURL points at a dead server to prove no call is made.
	apiKeyOnly, err := NewDriver("anbernet", DriverConfig{
		BaseURL: "http://127.0.0.1:1", Account: "acct", APIKey: "k",
	})
	if err != nil {
		t.Fatal(err)
	}
	balance, err = apiKeyOnly.(BalanceChecker).CheckBalance(context.Background())
	if err != nil || !balance.Success || balance.BalanceTaka != nil || balance.Formatted != "Active (API Key)" {
		t.Fatalf("api-key balance = %+v, %v", balance, err)
	}
}

func TestWhiteInfoBDAndPanelBalance(t *testing.T) {
	white := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/balance" || r.Header.Get("Authorization") != "Bearer key-1" {
			t.Errorf("whiteinfobd request = %s auth=%q", r.URL.Path, r.Header.Get("Authorization"))
		}
		_, _ = w.Write([]byte(`{"balance": 842.25, "currency": "BDT"}`))
	}))
	defer white.Close()
	driver, err := NewDriver("whiteinfobd", DriverConfig{BaseURL: white.URL + "/api/v1/messages", APIKey: "key-1"})
	if err != nil {
		t.Fatal(err)
	}
	balance, err := driver.(BalanceChecker).CheckBalance(context.Background())
	if err != nil || balance.BalanceTaka == nil || *balance.BalanceTaka != 842.25 {
		t.Fatalf("whiteinfobd balance = %+v, %v", balance, err)
	}
	// No incoming/DLR poll API: the driver must not pretend to support it.
	if _, ok := driver.(InboxPoller); ok {
		t.Fatal("whiteinfobd must not implement InboxPoller")
	}
	if _, ok := driver.(DLRPoller); ok {
		t.Fatal("whiteinfobd must not implement DLRPoller")
	}

	panel := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v2/Balance" {
			t.Errorf("panel path = %s", r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"ErrorCode":0,"Data":[{"Credits":"৳13643.505380"}]}`))
	}))
	defer panel.Close()
	panelDriver, err := NewDriver("panel", DriverConfig{
		BaseURL: panel.URL + "/api/v2/SendSMS", APIKey: "k", ClientID: "c",
	})
	if err != nil {
		t.Fatal(err)
	}
	balance, err = panelDriver.(BalanceChecker).CheckBalance(context.Background())
	if err != nil || balance.BalanceTaka == nil || *balance.BalanceTaka != 13643.50538 {
		t.Fatalf("panel balance = %+v, %v", balance, err)
	}
}

func TestSysBalanceHandshakeAndDLR(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/getstatus" {
			t.Errorf("sys path = %s", r.URL.Path)
		}
		switch r.URL.Query().Get("messageid") {
		case "0":
			_, _ = w.Write([]byte(`{"Status":"114"}`))
		case "done-1":
			_, _ = w.Write([]byte(`{"Status":"4"}`))
		default:
			_, _ = w.Write([]byte(`{"Status":"2"}`))
		}
	}))
	defer server.Close()
	driver, err := NewDriver("sys", DriverConfig{BaseURL: server.URL + "/sendtext", APIKey: "k", SecretKey: "s"})
	if err != nil {
		t.Fatal(err)
	}
	balance, err := driver.(BalanceChecker).CheckBalance(context.Background())
	if err != nil || !balance.Success || balance.BalanceTaka != nil || balance.Formatted != "Connected" {
		t.Fatalf("sys balance = %+v, %v", balance, err)
	}
	dlrs, err := driver.(DLRPoller).PollDLR(context.Background(), []string{"done-1", "wait-1"})
	if err != nil || dlrs[0].Status != "delivered" || dlrs[1].Status != "queued" {
		t.Fatalf("sys dlrs = %+v, %v (unknown code must stay queued)", dlrs, err)
	}
}

func TestTwilioPollUnsupported(t *testing.T) {
	driver, err := NewDriver("twilio", DriverConfig{AccountSID: "ACx", AuthToken: "t"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := driver.(BalanceChecker).CheckBalance(context.Background()); !errors.Is(err, ErrPollUnsupported) {
		t.Fatalf("err = %v, want ErrPollUnsupported", err)
	}
}

func TestParseProviderTime(t *testing.T) {
	if got := parseProviderTime("2026-12-18 10:30:00"); got.Hour() != 10 || got.Day() != 18 {
		t.Fatalf("parsed = %v", got)
	}
	if got := parseProviderTime("not a date"); !got.IsZero() {
		t.Fatalf("unparseable = %v, want zero", got)
	}
	_ = time.Now
}
