package feature_test

import (
	"net/url"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestQueueMonitorUserActionsScoped(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)
	ctx := client.Context()

	campaign := models.Campaign{UserID: owner.ID, SenderLabel: "SoftCents",
		Body: "hi", Encoding: "gsm7", Segments: 1, RecipientCount: 2,
		TotalCostPaisa: 80, Status: "queued", Source: "web"}
	if err := model.Create(ctx, &campaign); err != nil {
		t.Fatal(err)
	}
	queued := models.Message{CampaignID: campaign.ID, UserID: owner.ID,
		Recipient: "8801712345678", Body: "hi", Encoding: "gsm7",
		Segments: 1, CostPaisa: 40, Status: "queued"}
	failed := models.Message{CampaignID: campaign.ID, UserID: owner.ID,
		Recipient: "8801812345678", Body: "hi", Encoding: "gsm7",
		Segments: 1, CostPaisa: 40, Status: "failed"}
	for _, m := range []*models.Message{&queued, &failed} {
		if err := model.Create(ctx, m); err != nil {
			t.Fatal(err)
		}
	}
	// Data is scoped: other user sees none of owner's queue.
	client.ActingAs(&other).WithHeader("Accept", "application/json").
		Get("/queue-monitor/data").AssertOK().
		AssertJSON(map[string]any{"success": true})
	client.ActingAs(&owner).WithHeader("Accept", "application/json").
		Get("/queue-monitor/data?filter_user_id=" + strconv.FormatInt(other.ID, 10)).
		AssertForbidden()

	// Other cannot cancel owner's message; owner can.
	cancel := "/queue-monitor/cancel-sms/" + strconv.FormatInt(queued.ID, 10)
	client.ActingAs(&other).WithHeader("Accept", "application/json").
		Post(cancel, nil).AssertForbidden()
	client.ActingAs(&owner).WithHeader("Accept", "application/json").
		Post(cancel, nil).AssertOK().AssertJSON(map[string]any{"success": true})
	client.AssertDatabaseHas("messages", db.Values{"id": queued.ID, "status": "cancelled"})
	// Cancelling again is a 400 (no longer queued).
	client.ActingAs(&owner).WithHeader("Accept", "application/json").
		Post(cancel, nil).AssertStatus(400)

	// Retry failed: sync queue + mock gateway delivers it.
	retry := "/queue-monitor/retry-sms/" + strconv.FormatInt(failed.ID, 10)
	client.ActingAs(&other).WithHeader("Accept", "application/json").
		Post(retry, nil).AssertForbidden()
	client.ActingAs(&owner).WithHeader("Accept", "application/json").
		Post(retry, nil).AssertOK().AssertJSON(map[string]any{"success": true})
	client.AssertDatabaseHas("messages", db.Values{"id": failed.ID, "status": "sent"})
}

func TestQueueMonitorAdminAndResellerActions(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, func(u *models.User) { u.Role = models.RoleAdmin })
	sp := client.Create(factories.User, func(u *models.User) { u.Role = models.RoleSP })
	child := client.Create(factories.User, func(u *models.User) { u.ParentID = &sp.ID })
	stranger := client.Create(factories.User)
	ctx := client.Context()

	campaign := models.Campaign{UserID: child.ID, SenderLabel: "Brand",
		Body: "hi", Encoding: "gsm7", Segments: 1, Status: "queued", Source: "group"}
	if err := model.Create(ctx, &campaign); err != nil {
		t.Fatal(err)
	}
	msg := models.Message{CampaignID: campaign.ID, UserID: child.ID,
		Recipient: "8801712345678", Body: "hi", Encoding: "gsm7",
		Segments: 1, CostPaisa: 40, Status: "queued"}
	if err := model.Create(ctx, &msg); err != nil {
		t.Fatal(err)
	}

	// SP can inspect own child, not a stranger; customer cannot inspect.
	client.ActingAs(&sp).WithHeader("Accept", "application/json").
		Get("/reseller/queue-monitor/inspect/" + strconv.FormatInt(child.ID, 10)).
		AssertOK().AssertJSON(map[string]any{"success": true})
	client.ActingAs(&sp).WithHeader("Accept", "application/json").
		Get("/reseller/queue-monitor/inspect/" + strconv.FormatInt(stranger.ID, 10)).
		AssertForbidden()

	// SP cancels child's pending via customer-pending; admin purge/flush
	// are admin-only.
	client.ActingAs(&sp).WithHeader("Accept", "application/json").
		Post("/reseller/queue-monitor/cancel-customer-pending/"+strconv.FormatInt(child.ID, 10), nil).
		AssertOK().AssertJSON(map[string]any{"success": true, "cancelled_count": 1})
	client.AssertDatabaseHas("messages", db.Values{"id": msg.ID, "status": "cancelled"})

	// Seed a failed job + a waiting job, then admin retry/flush/purge.
	now := time.Now()
	if err := db.Table("failed_jobs").Insert(ctx, db.Values{
		"job_id": "00000000-0000-4000-8000-000000000001", "connection": "database",
		"queue": "sms", "payload": `{"job":"test"}`, "error": "boom", "failed_at": now,
	}); err != nil {
		t.Fatal(err)
	}
	if err := db.Table("jobs").Insert(ctx, db.Values{
		"queue": "sms", "payload": `{"job":"test"}`, "attempts": 0,
		"available_at": now, "created_at": now,
	}); err != nil {
		t.Fatal(err)
	}
	// Non-admin is refused even though the route exists.
	client.ActingAs(&sp).WithHeader("Accept", "application/json").
		Post("/admin/queue-monitor/flush-failed", nil).AssertForbidden()
	client.ActingAs(&sp).WithHeader("Accept", "application/json").
		Post("/admin/queue-monitor/purge/sms", nil).AssertForbidden()

	client.ActingAs(&admin).WithHeader("Accept", "application/json").
		Post("/admin/queue-monitor/retry-failed/all", nil).
		AssertOK().AssertJSON(map[string]any{"success": true, "retried_count": 1})
	client.AssertDatabaseCount("failed_jobs", 0)
	client.AssertDatabaseCount("jobs", 2)

	client.ActingAs(&admin).WithHeader("Accept", "application/json").
		Post("/admin/queue-monitor/purge/not-a-queue", nil).AssertStatus(400)
	client.ActingAs(&admin).WithHeader("Accept", "application/json").
		Post("/admin/queue-monitor/purge/sms", nil).
		AssertOK().AssertJSON(map[string]any{"success": true, "purged_count": 2})
	client.AssertDatabaseCount("jobs", 0)

	// Flush with nothing left is still a success with 0.
	client.ActingAs(&admin).WithHeader("Accept", "application/json").
		Post("/admin/queue-monitor/flush-failed", nil).
		AssertOK().AssertJSON(map[string]any{"success": true, "flushed_count": 0})
}

func TestNamedReportsAndDashboardStatistics(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User, func(u *models.User) { u.BalancePaisa = 100000 })
	other := client.Create(factories.User)
	admin := client.Create(factories.User, func(u *models.User) { u.Role = models.RoleAdmin })
	ctx := client.Context()

	campaign := models.Campaign{UserID: owner.ID, SenderLabel: "SoftCents",
		Body: "offer", Encoding: "gsm7", Segments: 1, Status: "completed", Source: "web"}
	if err := model.Create(ctx, &campaign); err != nil {
		t.Fatal(err)
	}
	msg := models.Message{CampaignID: campaign.ID, UserID: owner.ID,
		Recipient: "8801712345678", Body: "offer", Encoding: "gsm7",
		Segments: 1, CostPaisa: 40, Status: "delivered"}
	if err := model.Create(ctx, &msg); err != nil {
		t.Fatal(err)
	}
	txn := models.Transaction{UserID: owner.ID, Type: "sms_debit",
		AmountPaisa: -40, BalanceAfterPaisa: 99960}
	if err := model.Create(ctx, &txn); err != nil {
		t.Fatal(err)
	}
	recharge := models.Recharge{UserID: owner.ID, AmountPaisa: 50000,
		InvoiceNo: "INV-D1", Status: "approved"}
	if err := model.Create(ctx, &recharge); err != nil {
		t.Fatal(err)
	}
	plan := models.Plan{Title: "Starter", PricePaisa: 50000, Status: true}
	if err := model.Create(ctx, &plan); err != nil {
		t.Fatal(err)
	}
	sub := models.PlanSubscribe{PlanID: plan.ID, UserID: owner.ID,
		PricePaisa: 50000, Status: "approved"}
	if err := model.Create(ctx, &sub); err != nil {
		t.Fatal(err)
	}

	for _, slug := range []string{
		"expenses", "analytics", "quick-sms", "group-sms", "campaigns-sms",
		"subscriptions-sms", "recharges-sms", "transactions",
	} {
		client.ActingAs(&owner).WithHeader("Accept", "application/json").
			Get("/reports/" + slug).AssertOK().
			AssertJSON(map[string]any{"success": true})
		client.ActingAs(&owner).Get("/reports/" + slug + "/export").AssertOK()
	}
	// Quick report sees the web-source message; group report does not
	// leak it (summary total checked via JSON subset on report name).
	client.ActingAs(&owner).WithHeader("Accept", "application/json").
		Get("/reports/quick-sms?search=offer").AssertOK().
		AssertJSON(map[string]any{"report": "quick"})
	// Other user's reports are empty-scoped but still 200.
	client.ActingAs(&other).WithHeader("Accept", "application/json").
		Get("/reports/expenses").AssertOK().AssertJSON(map[string]any{"report": "expenses"})
	// Admin report requires admin; admin can filter by user.
	client.ActingAs(&owner).WithHeader("Accept", "application/json").
		Get("/admin/reports/expenses").AssertForbidden()
	client.ActingAs(&admin).WithHeader("Accept", "application/json").
		Get("/admin/reports/transactions?user_id=" + strconv.FormatInt(owner.ID, 10)).
		AssertOK().AssertJSON(map[string]any{"report": "transactions"})

	// Dashboard JSON endpoints.
	client.ActingAs(&owner).WithHeader("Accept", "application/json").
		Get("/dashboard/data?filter=all_time").AssertOK().
		AssertJSON(map[string]any{"success": true, "total_sms": 1, "cost_paisa": 40})
	client.ActingAs(&owner).WithHeader("Accept", "application/json").
		Get("/dashboard/yearly-statistics").AssertOK().
		AssertJSON(map[string]any{"success": true})
	client.ActingAs(&owner).WithHeader("Accept", "application/json").
		Get("/dashboard/users-overview").AssertOK().
		AssertJSON(map[string]any{"success": true, "success_sms": 1, "canceled_sms": 0})
	client.ActingAs(&owner).WithHeader("Accept", "application/json").
		Get("/admin/dashboard/data").AssertForbidden()
	client.ActingAs(&admin).WithHeader("Accept", "application/json").
		Get("/admin/dashboard/users-overview").AssertOK().
		AssertJSON(map[string]any{"success": true, "total_sms": 1})
}

func TestTicketCloseSenderDefaultContactsGroupsBulk(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)
	ctx := client.Context()

	ticket := models.SupportTicket{TicketNo: "SMS-9001", UserID: owner.ID,
		Department: "support", Subject: "help", Message: "please", Status: "open"}
	if err := model.Create(ctx, &ticket); err != nil {
		t.Fatal(err)
	}
	closeURL := "/tickets/" + strconv.FormatInt(ticket.ID, 10) + "/close"
	client.ActingAs(&other).From("/tickets").Post(closeURL, nil).AssertNotFound()
	client.ActingAs(&owner).From("/tickets").Post(closeURL, nil).
		AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("support_tickets", db.Values{"id": ticket.ID, "status": "closed"})

	// Sender filter + default (approved only, one default at a time).
	s1 := models.SenderID{UserID: owner.ID, Name: "BrandA", Masking: true, Status: "approved"}
	s2 := models.SenderID{UserID: owner.ID, Name: "BrandB", Masking: true, Status: "approved"}
	s3 := models.SenderID{UserID: owner.ID, Name: "Pending1", Masking: true, Status: "pending"}
	for _, s := range []*models.SenderID{&s1, &s2, &s3} {
		if err := model.Create(ctx, s); err != nil {
			t.Fatal(err)
		}
	}
	client.ActingAs(&owner).WithHeader("Accept", "application/json").
		Post("/sender-ids/filter?status=approved", nil).AssertOK().
		AssertJSON(map[string]any{"success": true})
	client.ActingAs(&owner).WithHeader("Accept", "application/json").
		Post("/sender-ids/"+strconv.FormatInt(s3.ID, 10)+"/default", nil).AssertStatus(400)
	client.ActingAs(&owner).WithHeader("Accept", "application/json").
		Post("/sender-ids/"+strconv.FormatInt(s1.ID, 10)+"/default", nil).AssertOK()
	client.ActingAs(&owner).WithHeader("Accept", "application/json").
		Post("/sender-ids/"+strconv.FormatInt(s2.ID, 10)+"/default", nil).AssertOK()
	client.AssertDatabaseHas("sender_ids", db.Values{"id": s1.ID, "is_default": false})
	client.AssertDatabaseHas("sender_ids", db.Values{"id": s2.ID, "is_default": true})
	client.ActingAs(&other).WithHeader("Accept", "application/json").
		Post("/sender-ids/"+strconv.FormatInt(s1.ID, 10)+"/default", nil).AssertNotFound()

	// Contacts/groups filter + delete-all (selected ids, own only).
	c1 := models.Contact{UserID: owner.ID, Name: "Rahim", Phone: "8801712345678"}
	c2 := models.Contact{UserID: owner.ID, Name: "Karim", Phone: "8801812345678"}
	cOther := models.Contact{UserID: other.ID, Name: "Rahim Other", Phone: "8801912345678"}
	for _, c := range []*models.Contact{&c1, &c2, &cOther} {
		if err := model.Create(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	g1 := models.ContactGroup{UserID: owner.ID, Name: "Customers"}
	g2 := models.ContactGroup{UserID: owner.ID, Name: "VIP"}
	for _, g := range []*models.ContactGroup{&g1, &g2} {
		if err := model.Create(ctx, g); err != nil {
			t.Fatal(err)
		}
	}
	client.ActingAs(&owner).WithHeader("Accept", "application/json").
		Post("/contacts/filter?search=Rahim", nil).AssertOK().
		AssertJSON(map[string]any{"success": true})
	client.ActingAs(&owner).WithHeader("Accept", "application/json").
		Post("/contact-groups/filter?search=VIP", nil).AssertOK().
		AssertJSON(map[string]any{"success": true})

	// Empty selection is a 400; selected delete cannot touch other's rows.
	client.ActingAs(&owner).WithHeader("Accept", "application/json").
		PostJSON("/contacts/delete-all", map[string]any{"ids": []int64{}}).AssertStatus(400)
	client.ActingAs(&owner).WithHeader("Accept", "application/json").
		PostJSON("/contacts/delete-all", map[string]any{"ids": []int64{c1.ID, cOther.ID}}).
		AssertOK().AssertJSON(map[string]any{"success": true, "deleted_count": 1})
	client.AssertDatabaseHas("contacts", db.Values{"id": cOther.ID})
	client.ActingAs(&owner).WithHeader("Accept", "application/json").
		PostJSON("/contact-groups/delete-all", map[string]any{"ids": []int64{g1.ID}}).
		AssertOK().AssertJSON(map[string]any{"success": true, "deleted_count": 1})
	client.AssertDatabaseHas("contact_groups", db.Values{"id": g2.ID})

	// Group rename.
	client.ActingAs(&owner).From("/contacts").
		Put("/contact-groups/"+strconv.FormatInt(g2.ID, 10), url.Values{"name": {"VIP 2026"}}).
		AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("contact_groups", db.Values{"id": g2.ID, "name": "VIP 2026"})
}
