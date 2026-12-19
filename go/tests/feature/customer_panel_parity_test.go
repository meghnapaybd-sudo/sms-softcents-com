package feature_test

import (
	"archive/zip"
	"bytes"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/handlers/importexport"
	"app/models"
	"app/tests"
)

// Customer panel parity pass: inbox KPI/status filter, sender search,
// template edit + selected multi-delete, taka recharge + subscribe
// payment method, recipient-list campaign send, contact email/status,
// ticket stats/close, sender-IP banner data, profile confirm password,
// report operator filter, spreadsheet (.ods/.xls) bulk upload. All
// sends/payments are mock; balance moves only in the test database.

func TestInboxStatusFilterAndKpis(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	for _, m := range []models.InboxMessage{
		{UserID: &user.ID, Sender: "0171", Receiver: "8809611", Message: "hi", IsRead: false},
		{UserID: &user.ID, Sender: "0172", Receiver: "8809611", Message: "yo", IsRead: true},
		{UserID: &user.ID, Sender: "0173", Receiver: "8809622", Message: "hey", IsRead: false},
	} {
		if err := model.Create(client.Context(), &m); err != nil {
			t.Fatal(err)
		}
	}
	client.ActingAs(&user).Get("/inbox?status=unread").AssertOK().
		AssertInertia("Inbox").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Where("total", func(v int) bool { return v == 3 }).
				Where("unread", func(v int) bool { return v == 2 }).
				Where("active_senders", func(v int) bool { return v == 2 }).
				Where("status", func(v string) bool { return v == "unread" })
		})
	client.ActingAs(&user).Get("/inbox?status=read").AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Where("messages.total", func(v int) bool { return v == 1 })
		})
}

func TestSenderIdsSearch(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	for _, name := range []string{"SoftCents", "OtherBrand"} {
		s := models.SenderID{UserID: user.ID, Name: name, Masking: true, Status: "approved"}
		if err := model.Create(client.Context(), &s); err != nil {
			t.Fatal(err)
		}
	}
	client.ActingAs(&user).Get("/sender-ids?search=soft").AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Where("senders.total", func(v int) bool { return v == 1 })
		})
}

func TestTemplateEditAndSelectedMultiDelete(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	ids := []int64{}
	for _, name := range []string{"A", "B", "C"} {
		tpl := models.Template{UserID: user.ID, Name: name, Text: "hello " + name, Status: true}
		if err := model.Create(client.Context(), &tpl); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, tpl.ID)
	}
	// Edit name/text/status through the existing update route.
	client.ActingAs(&user).From("/templates").
		Put("/templates/"+strconv.FormatInt(ids[0], 10), url.Values{
			"name": {"A2"}, "text": {"changed"}, "status": {"false"},
		}).AssertRedirectBack()
	client.AssertDatabaseHas("templates", db.Values{
		"id": ids[0], "name": "A2", "text": "changed", "status": false,
	})
	// Selected multi-delete removes only the chosen rows.
	client.ActingAs(&user).From("/templates").
		PostJSON("/templates/delete-all", map[string]any{"ids": []int64{ids[0], ids[1]}}).
		AssertRedirectBack()
	client.AssertDatabaseCount("templates", 1)
	client.AssertDatabaseHas("templates", db.Values{"id": ids[2]})
}

func TestBillingTakaRechargeAndSubscribePaymentMethod(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	plan := models.Plan{Title: "Starter", PricePaisa: 50000, Status: true,
		TotalSMS: 1000, Duration: "30 days"}
	if err := model.Create(client.Context(), &plan); err != nil {
		t.Fatal(err)
	}
	// Amount entered in taka (500.50) stores 50050 paisa + method/TrxID.
	client.ActingAs(&user).From("/billing").Post("/billing/recharge", url.Values{
		"amount_taka": {"500.50"}, "payment_method": {"bkash"},
		"transaction_id": {"TRX123"},
	}).AssertRedirectBack()
	client.AssertDatabaseHas("recharges", db.Values{
		"user_id": user.ID, "amount_paisa": 50050,
		"payment_method": "bkash", "transaction_id": "TRX123", "status": "pending",
	})
	// Subscribe modal fields persist.
	client.ActingAs(&user).From("/billing").
		Post("/billing/plans/"+strconv.FormatInt(plan.ID, 10)+"/subscribe", url.Values{
			"payment_method": {"nagad"}, "transaction_id": {"NGD9"},
		}).AssertRedirectBack()
	client.AssertDatabaseHas("plan_subscribes", db.Values{
		"user_id": user.ID, "payment_method": "nagad",
		"transaction_id": "NGD9", "total_sms": 1000, "status": "pending",
	})
}

func TestCampaignRecipientListSendPersistsName(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.BalancePaisa = 10000 })
	list := models.CampaignGroup{
		UserID: &user.ID, Name: "Eid List", Status: true,
		Numbers: "01712345678,01912345678,01812345678", TotalNumbers: 3,
	}
	if err := model.Create(client.Context(), &list); err != nil {
		t.Fatal(err)
	}
	// Range 2..3 of the list = 2 recipients; name persists on campaign.
	client.ActingAs(&user).From("/campaigns/create").Post("/campaigns", url.Values{
		"name":             {"Eid Offer"},
		"campaign_list_id": {strconv.FormatInt(list.ID, 10)},
		"range_start":      {"2"},
		"range_end":        {"3"},
		"body":             {"Eid mubarak"},
		"sms_type":         {"text"},
	}).AssertRedirect("/campaigns")
	client.AssertDatabaseHas("campaigns", db.Values{
		"user_id": user.ID, "name": "Eid Offer", "source": "campaign",
		"recipient_count": 2,
	})
	client.AssertDatabaseCount("messages", 2)
	// Another user's list is not usable.
	other := client.Create(factories.User, func(u *models.User) { u.BalancePaisa = 10000 })
	client.ActingAs(&other).From("/campaigns/create").Post("/campaigns", url.Values{
		"name":             {"Steal"},
		"campaign_list_id": {strconv.FormatInt(list.ID, 10)},
		"body":             {"hi"},
	}).AssertRedirectBackWithErrors("campaign_list_id")
}

func TestContactEmailStatusAndGroupStatus(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.ActingAs(&user).From("/contact-groups").Post("/contact-groups", url.Values{
		"name": {"VIP"}, "status": {"deactive"},
	}).AssertRedirectBack()
	client.AssertDatabaseHas("contact_groups", db.Values{
		"user_id": user.ID, "name": "VIP", "status": false,
	})
	// Name optional (PHP), email + deactive status persist.
	client.ActingAs(&user).From("/contacts/create").Post("/contacts/create", url.Values{
		"phone": {"01712345678"}, "email": {"a@example.com"}, "status": {"deactive"},
	}).AssertRedirect("/contacts/manage")
	client.AssertDatabaseHas("contacts", db.Values{
		"user_id": user.ID, "phone": "8801712345678",
		"email": "a@example.com", "status": false,
	})
}

func TestTicketStatsAndClose(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	ticket := models.SupportTicket{
		TicketNo: "SMS-7001", UserID: user.ID, Department: "billing",
		Subject: "Help", Message: "please", Priority: "high", Status: "open",
	}
	if err := model.Create(client.Context(), &ticket); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&user).Get("/tickets").AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Where("stats.open_pending", func(v int) bool { return v == 1 })
		})
	client.ActingAs(&user).From("/tickets").
		Post("/tickets/"+strconv.FormatInt(ticket.ID, 10)+"/close", url.Values{}).
		AssertRedirectBack()
	client.AssertDatabaseHas("support_tickets", db.Values{
		"id": ticket.ID, "status": "closed",
	})
}

func TestSenderIpsBannerAndSearch(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	note := "office"
	ip := models.SenderIP{UserID: user.ID, IPAddress: "103.10.20.30", Note: &note, Status: true}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&user).Get("/sender-ips?search=office").AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Where("mode", func(v string) bool { return v == "enforced" }).
				Where("ips.total", func(v int) bool { return v == 1 }).
				Has("current_ip")
		})
}

func TestProfileConfirmPasswordMismatchRejected(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	// Factory password is "password" (see factories.User).
	client.ActingAs(&user).From("/profile").Put("/profile", url.Values{
		"name": {user.Name}, "email": {user.Email},
		"current_password":      {"password"},
		"password":              {"new-password-1"},
		"password_confirmation": {"different-1"},
	}).AssertRedirectBackWithErrors("profile")
}

func TestReportOperatorFilter(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.BalancePaisa = 10000 })
	client.ActingAs(&user).From("/quick-sms").Post("/quick-sms", url.Values{
		"recipients": {"01712345678,01912345678"}, "body": {"Hello"},
	}).AssertRedirect("/messages")
	// GP = 017 prefix only.
	client.ActingAs(&user).GetJSON("/reports/quick-sms?operator=gp").AssertOK().
		AssertJSONPathWhere("summary.total", func(v int) bool { return v == 1 })
	client.ActingAs(&user).GetJSON("/reports/expenses?operator=bl").AssertOK().
		AssertJSONPathWhere("summary.total", func(v int) bool { return v == 1 })
}

func odsFixture(t *testing.T, numbers ...string) []byte {
	t.Helper()
	var rows strings.Builder
	rows.WriteString(`<table:table-row><table:table-cell><text:p>Number</text:p></table:table-cell></table:table-row>`)
	for _, n := range numbers {
		rows.WriteString(`<table:table-row><table:table-cell><text:p>` + n + `</text:p></table:table-cell></table:table-row>`)
	}
	content := `<?xml version="1.0"?><office:document-content xmlns:office="urn:oasis:names:tc:opendocument:xmlns:office:1.0" xmlns:table="urn:oasis:names:tc:opendocument:xmlns:table:1.0" xmlns:text="urn:oasis:names:tc:opendocument:xmlns:text:1.0"><office:body><office:spreadsheet><table:table>` +
		rows.String() + `</table:table></office:spreadsheet></office:body></office:document-content>`
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create("content.xml")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte(content)); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestBulkSmsOdsUploadAndSpreadsheetReaders(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.BalancePaisa = 10000 })
	client.ActingAs(&user).From("/bulk-sms").
		Upload("/bulk-sms", url.Values{"body": {"Bulk ODS"}}, webtest.File{
			Field: "file", Name: "numbers.ods",
			Content: odsFixture(t, "01712345678", "01912345678"),
		}).AssertRedirect("/campaigns")
	client.AssertDatabaseHas("campaigns", db.Values{
		"user_id": user.ID, "source": "file", "recipient_count": 2,
	})

	// Legacy .xls text recovery keeps embedded numbers.
	rows, err := importexport.ReadSpreadsheetRows(
		[]byte("\x00\x01binary 01812345678 junk\x00"), "old.xls")
	if err != nil || !strings.Contains(importexport.SpreadsheetText(rows), "01812345678") {
		t.Fatalf("xls rows = %v, err = %v", rows, err)
	}
}

func TestQueueMonitorActions(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.BalancePaisa = 10000 })
	// Scheduled send stays queued, then cancel-all-pending cancels it.
	client.ActingAs(&user).From("/quick-sms").Post("/quick-sms", url.Values{
		"recipients": {"01712345678"}, "body": {"Later"},
		"schedule_type": {"schedule"}, "scheduled_at": {"2030-01-02T03:04"},
	}).AssertRedirect("/messages")
	client.AssertDatabaseHas("messages", db.Values{"user_id": user.ID, "status": "queued"})
	client.ActingAs(&user).From("/queue-monitor").
		Post("/queue-monitor/cancel-pending", url.Values{}).AssertOK()
	client.AssertDatabaseHas("messages", db.Values{"user_id": user.ID, "status": "cancelled"})
	// Live data endpoint answers JSON with counts.
	client.ActingAs(&user).GetJSON("/queue-monitor/data").AssertOK().
		AssertJSONPathWhere("counts.cancelled", func(v int) bool { return v == 1 })
}
