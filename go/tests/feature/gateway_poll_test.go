package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/services"
	"app/sms"
	"app/tests"
)

// Gateway polling parity: inbox sync dedupe + owner resolution, DLR
// poll application, balance recording, per-gateway DB selection with
// env fallback, and the admin sync endpoint under the mock gateway.
// Everything runs against the mock/fake gateway; no network, no real
// SMS, no balance deduction.

func TestSyncInboxDedupeAndOwnerResolution(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	owner := client.Create(factories.User)
	senderID := models.SenderID{UserID: owner.ID, Name: "8809639189627", Status: "approved"}
	if err := model.Create(ctx, &senderID); err != nil {
		t.Fatal(err)
	}
	received := time.Date(2026, 12, 18, 10, 30, 0, 0, time.UTC)
	fake := &sms.MockGateway{Incoming: []sms.IncomingMessage{
		{ProviderID: "in-1", Sender: "01712345678", Receiver: "8809639189627", Body: "Hello", ReceivedAt: received},
		{ProviderID: "in-1", Sender: "01712345678", Receiver: "8809639189627", Body: "Hello", ReceivedAt: received}, // batch duplicate
		{Sender: "8801812345678", Receiver: "8801999999999", Body: "Unassigned", ReceivedAt: received},
		{Sender: "", Receiver: "8809639189627", Body: "skipped"},
	}}
	sel := services.GatewaySelection{Gateway: fake, Name: "mock", Driver: "mock", Source: "mock"}

	result, err := services.SyncInbox(ctx, sel)
	if err != nil {
		t.Fatal(err)
	}
	if result.Fetched != 4 || result.Inserted != 2 || result.Duplicates != 1 || result.Skipped != 1 {
		t.Fatalf("sync result = %+v", result)
	}
	client.AssertDatabaseHas("inbox_messages", db.Values{
		"message_id": "in-1", "user_id": owner.ID,
		"sender": "8801712345678", "receiver": "8809639189627",
		"sms_status": "RECEIVED", "is_read": false,
	})
	client.AssertDatabaseCount("inbox_messages", 2)

	// Second sync of the same batch inserts nothing (DB dedupe,
	// including the no-provider-id exact-match path).
	result, err = services.SyncInbox(ctx, sel)
	if err != nil {
		t.Fatal(err)
	}
	if result.Inserted != 0 || result.Duplicates != 3 {
		t.Fatalf("re-sync result = %+v, want 0 inserted", result)
	}
	client.AssertDatabaseCount("inbox_messages", 2)
}

func TestPollDLRsAppliesStatusesOnly(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	owner := client.Create(factories.User)
	campaign := models.Campaign{
		UserID: owner.ID, SenderLabel: "SoftCents", Body: "hi",
		Encoding: "gsm7", Segments: 1, RecipientCount: 2, Status: "completed",
	}
	if err := model.Create(ctx, &campaign); err != nil {
		t.Fatal(err)
	}
	mk := func(providerID, status string) models.Message {
		msg := models.Message{
			CampaignID: campaign.ID, UserID: owner.ID, Recipient: "8801712345678",
			Body: "hi", Encoding: "gsm7", Segments: 1, Status: status, ProviderID: &providerID,
		}
		if err := model.Create(ctx, &msg); err != nil {
			t.Fatal(err)
		}
		return msg
	}
	delivered := mk("p-1", "sent")
	failed := mk("p-2", "sent")
	stillQueued := mk("p-3", "sent")
	mk("p-4", "delivered") // already terminal: not polled

	fake := &sms.MockGateway{DLRs: []sms.DLR{
		{Driver: "mock", ProviderID: "p-1", Status: "delivered", RawStatus: "4"},
		{Driver: "mock", ProviderID: "p-2", Status: "failed", RawStatus: "failed"},
		{Driver: "mock", ProviderID: "p-3", Status: "queued", RawStatus: "2"},
	}}
	sel := services.GatewaySelection{Gateway: fake, Name: "mock", Driver: "mock", Source: "mock"}
	result, err := services.PollDLRs(ctx, sel, 100)
	if err != nil {
		t.Fatal(err)
	}
	if result.Checked != 3 || result.Updated != 2 {
		t.Fatalf("dlr poll = %+v", result)
	}
	client.AssertDatabaseHas("messages", db.Values{"id": delivered.ID, "status": "delivered", "dlr_status": "4"})
	client.AssertDatabaseHas("messages", db.Values{"id": failed.ID, "status": "undelivered"})
	// Queued report must not regress a sent message.
	client.AssertDatabaseHas("messages", db.Values{"id": stillQueued.ID, "status": "sent"})

	// Disabled gateway fails closed and writes nothing.
	disabled := services.GatewaySelection{
		Gateway: sms.DisabledGateway{Name: "anbernet"}, Name: "anbernet (live sending disabled)",
		Driver: "anbernet", Source: "env",
	}
	if _, err := services.PollDLRs(ctx, disabled, 100); err == nil {
		t.Fatal("disabled DLR poll must error")
	}
	if _, err := services.SyncInbox(ctx, disabled); err == nil {
		t.Fatal("disabled inbox sync must error")
	}
}

func TestGatewayBalanceRecordedOnDBRow(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	row := models.SmsGateway{Name: "Primary", Driver: "whiteinfobd", Priority: 1, Status: true}
	if err := model.Create(ctx, &row); err != nil {
		t.Fatal(err)
	}
	amount := 842.25
	fake := &sms.MockGateway{Balance: &sms.BalanceResult{
		Success: true, BalanceTaka: &amount, Currency: "BDT", Formatted: "৳842.25",
	}}
	sel := services.GatewaySelection{
		Gateway: fake, Name: "whiteinfobd", Driver: "whiteinfobd",
		Source: "db", GatewayID: &row.ID,
	}
	result, err := services.PollGatewayBalance(ctx, sel)
	if err != nil || !result.Success {
		t.Fatalf("balance = %+v, %v", result, err)
	}
	client.AssertDatabaseHas("sms_gateways", db.Values{
		"id": row.ID, "last_balance_paisa": int64(84225), "last_balance_status": "৳842.25",
	})
}

func TestResolveGatewayDBSelectionAndEnvFallback(t *testing.T) {
	// Driver selected by env but live sending off: DB row must be
	// picked (priority order) yet resolve fail-closed, never mock-send
	// through a real driver name and never touch the network.
	client := tests.New(t, laraveltest.Env(map[string]string{
		"SMS_GATEWAY":      "anbernet",
		"SMS_GATEWAY_LIVE": "false",
	}))
	ctx := client.Context()
	low := models.SmsGateway{Name: "Backup", Driver: "whiteinfobd", Priority: 5, Status: true}
	high := models.SmsGateway{Name: "Primary", Driver: "anbernet", Priority: 1, Status: true}
	inactive := models.SmsGateway{Name: "Off", Driver: "anbernet", Priority: 0, Status: false}
	for _, row := range []*models.SmsGateway{&low, &high, &inactive} {
		if err := model.Create(ctx, row); err != nil {
			t.Fatal(err)
		}
	}
	svc := services.From(ctx)
	sel := svc.ResolveGateway(ctx)
	if sel.Source != "db" || sel.GatewayID == nil || *sel.GatewayID != high.ID {
		t.Fatalf("selection = %+v, want DB row %d", sel, high.ID)
	}
	if _, err := sel.Gateway.Send(ctx, sms.Outbound{To: "01712345678", From: "SoftCents", Body: "hi"}); err == nil {
		t.Fatal("non-live DB gateway must fail closed")
	}

	// Sender-specific gateway_id wins over the default row.
	sender := models.SenderID{UserID: 1, GatewayID: &low.ID, Name: "SoftCents", Status: "approved"}
	sel = svc.ResolveGatewayForSender(ctx, sender)
	if sel.GatewayID == nil || *sel.GatewayID != low.ID || sel.Driver != "whiteinfobd" {
		t.Fatalf("sender selection = %+v, want row %d", sel, low.ID)
	}
}

func TestResolveGatewayEnvFallbackAndMockDefault(t *testing.T) {
	// No DB rows: env selection is used (fail-closed when not live).
	client := tests.New(t, laraveltest.Env(map[string]string{
		"SMS_GATEWAY":      "whiteinfobd",
		"SMS_GATEWAY_LIVE": "false",
	}))
	sel := services.From(client.Context()).ResolveGateway(client.Context())
	if sel.Source != "env" || sel.Driver != "whiteinfobd" {
		t.Fatalf("env fallback selection = %+v", sel)
	}

	// Default mock: DB rows are never consulted.
	mockClient := tests.New(t)
	row := models.SmsGateway{Name: "Primary", Driver: "anbernet", Priority: 1, Status: true}
	if err := model.Create(mockClient.Context(), &row); err != nil {
		t.Fatal(err)
	}
	sel = services.From(mockClient.Context()).ResolveGateway(mockClient.Context())
	if sel.Source != "mock" || sel.Driver != "mock" || sel.GatewayID != nil {
		t.Fatalf("mock selection = %+v", sel)
	}
}

func TestAdminInboxSyncEndpointAndCommands(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, func(u *models.User) { u.Role = models.RoleAdmin })
	// Mock gateway: sync is a local no-op reporting zero inserted.
	client.ActingAs(&admin).From("/admin/inbox").Post("/admin/inbox/sync", nil).
		AssertRedirectBackWithoutErrors()
	client.AssertDatabaseCount("inbox_messages", 0)

	// Scheduled poll commands run clean under the mock gateway.
	for _, name := range []string{"sms:sync-inbox", "sms:poll-dlr", "sms:gateway-balance"} {
		result := client.Command(name)
		if result.Err != nil {
			t.Fatalf("%s: %v (stdout: %s stderr: %s)", name, result.Err, result.Stdout, result.Stderr)
		}
	}
}
