package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestWHMCSProvisionCreditSuspendFlow(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, func(u *models.User) {
		u.Role = models.RoleAdmin
		u.BalancePaisa = 1000000
	})
	plan := models.Plan{Title: "Starter", PricePaisa: 50000, AllowAPI: true,
		MaskingRatePaisa: 80, NonMaskingRatePaisa: 40, Duration: "30 days", Status: true}
	if err := model.Create(client.Context(), &plan); err != nil {
		t.Fatal(err)
	}
	plain, key, err := models.NewAPIKey(admin.ID, "whmcs")
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &key); err != nil {
		t.Fatal(err)
	}
	auth := client.WithHeader("Authorization", "Bearer "+plain)

	auth.Get("/api/whmcs/ping").AssertOK()
	// Unauthenticated is refused.
	client.Get("/api/whmcs/ping").AssertUnauthorized()

	auth.PostJSON("/api/whmcs/accounts", map[string]any{
		"email": "whmcs1@example.com",
		"name":  "WHMCS Client", "plan_id": plan.ID, "initial_balance": 500,
	}).AssertOK()
	client.AssertDatabaseHas("users", db.Values{
		"email": "whmcs1@example.com", "balance_paisa": 50000,
		"masking_rate_paisa": 80, "non_masking_rate_paisa": 40})
	created, err := model.Query[models.User]().
		WhereEq("email", "whmcs1@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if created.ClientID == nil || *created.ClientID == "" {
		t.Fatalf("client_id not stored")
	}
	acct := "/api/whmcs/accounts/" + strconv.FormatInt(created.ID, 10)

	// Credit is idempotent by reference.
	body := map[string]any{"amount": 100, "reference": "INV-1"}
	auth.PostJSON(acct+"/credit", body).AssertOK()
	auth.PostJSON(acct+"/credit", body).AssertOK()
	client.AssertDatabaseHas("users", db.Values{"id": created.ID, "balance_paisa": 60000})

	auth.PostJSON(acct+"/suspend", map[string]any{}).AssertOK()
	client.AssertDatabaseHas("users", db.Values{"id": created.ID, "status": "suspend"})
	auth.PostJSON(acct+"/unsuspend", map[string]any{}).AssertOK()
	client.AssertDatabaseHas("users", db.Values{"id": created.ID, "status": "active"})

	// Admin accounts are never modifiable via WHMCS.
	auth.PostJSON("/api/whmcs/accounts/"+strconv.FormatInt(admin.ID, 10)+"/suspend", map[string]any{}).
		AssertForbidden()
}

func TestImpersonationWhiteLabelAndProfit(t *testing.T) {
	client := tests.New(t)
	sp := client.Create(factories.User, func(u *models.User) {
		u.Role = models.RoleSP
		u.BalancePaisa = 100000
		u.MaskingRatePaisa = 55
		u.NonMaskingRatePaisa = 28
	})
	child := client.Create(factories.User, func(u *models.User) {
		u.ParentID = &sp.ID
		u.BalancePaisa = 50000
		u.NonMaskingRatePaisa = 40
	})
	other := client.Create(factories.User)

	// Child sends SMS (non-masking 40 paisa); SP buy rate 28 -> profit 12.
	client.ActingAs(&child).From("/send").Post("/send", url.Values{
		"recipients": {"01712345678"}, "body": {"Hello profit"},
	}).AssertRedirect("/reports")
	client.AssertDatabaseHas("transactions", db.Values{
		"user_id": sp.ID, "type": "reseller_profit", "amount_paisa": 12})
	client.AssertDatabaseHas("users", db.Values{"id": sp.ID, "balance_paisa": 100012})

	// Profit report (JSON) shows the child row.
	client.ActingAs(&sp).WithHeader("Accept", "application/json").
		Get("/reseller/profit-loss?preset=all_time").AssertOK().
		AssertJSON(map[string]any{"profit_paisa": 12})

	// White label save + read back.
	client.ActingAs(&sp).From("/reseller/white-label").Post("/reseller/white-label", url.Values{
		"white_label_title": {"My Brand"}, "custom_domain": {"sms.example.com"},
	}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("users", db.Values{
		"id": sp.ID, "white_label_title": "My Brand", "custom_domain": "sms.example.com"})

	// Impersonation: SP can login as own child, not as a stranger.
	base := "/reseller/children/" + strconv.FormatInt(other.ID, 10)
	client.ActingAs(&sp).From("/reseller").Post(base+"/login-as", url.Values{}).
		AssertForbidden()
	base = "/reseller/children/" + strconv.FormatInt(child.ID, 10)
	client.ActingAs(&sp).From("/reseller").Post(base+"/login-as", url.Values{}).
		AssertRedirect("/dashboard")
	client.Get("/dashboard").AssertOK().AssertInertia("Dashboard")
	client.Get("/return-to-admin").AssertRedirect("/reseller")
}

func TestCMSPagesNewsletterContact(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, func(u *models.User) { u.Role = models.RoleAdmin })
	customer := client.Create(factories.User)

	client.ActingAs(&customer).From("/admin").Post("/admin/cms", url.Values{
		"type": {"blog"}, "title": {"Nope"},
	}).AssertForbidden()

	client.ActingAs(&admin).From("/admin/cms").Post("/admin/cms", url.Values{
		"type": {"page"}, "slug": {"about-us"}, "title": {"About Us"},
		"body": {"আমাদের সম্পর্কে"}, "status": {"true"},
	}).AssertRedirectBackWithoutErrors()
	client.ActingAs(&admin).From("/admin/cms").Post("/admin/cms", url.Values{
		"type": {"blog"}, "title": {"First Post"}, "body": {"Hello"},
		"status": {"true"},
	}).AssertRedirectBackWithoutErrors()

	// Public pages render for guests.
	client.Get("/about-us").AssertOK().AssertInertia("CmsPage")
	client.Get("/blogs").AssertOK().AssertInertia("Blogs")
	client.Get("/blogs/first-post").AssertOK().AssertInertia("BlogShow")
	client.Get("/blogs/missing").AssertNotFound()

	client.Post("/newsletter", url.Values{"email": {"sub@example.com"}})
	client.Post("/newsletter", url.Values{"email": {"sub@example.com"}})
	client.AssertDatabaseCount("newsletter_subscribers", 1)

	client.Post("/contact/store", url.Values{
		"name": {"Visitor"}, "email": {"v@example.com"}, "message": {"Hi there"},
	})
	client.AssertDatabaseHas("cms_items", db.Values{"type": "message", "title": "Contact message"})
}

func TestMockPaymentCreditsOnceAndWebhookFailClosed(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, func(u *models.User) { u.Role = models.RoleAdmin })
	user := client.Create(factories.User, func(u *models.User) { u.BalancePaisa = 1000 })

	client.ActingAs(&admin).From("/gateways").Post("/gateways", url.Values{
		"name": {"bKash Mock"}, "driver": {"bkash"}, "mode": {"sandbox"},
		"status": {"true"},
	}).AssertRedirectBackWithoutErrors()
	gateway, err := model.Query[models.PaymentGateway]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	resp := client.ActingAs(&user).PostJSON("/payments/checkout", map[string]any{
		"gateway_id": gateway.ID, "amount_paisa": 20000,
	}).AssertOK()
	_ = resp
	payment, err := model.Query[models.OnlinePayment]().
		WhereEq("user_id", user.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if payment.Status != "pending" || payment.ProviderRef == nil {
		t.Fatalf("payment not pending: %+v", payment)
	}
	client.ActingAs(&user).Post("/payments/mock/complete", url.Values{
		"provider_ref": {*payment.ProviderRef},
	}).AssertOK()
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "balance_paisa": 21000})
	// Second completion does not double-credit.
	client.ActingAs(&user).Post("/payments/mock/complete", url.Values{
		"provider_ref": {*payment.ProviderRef},
	}).AssertOK()
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "balance_paisa": 21000})

	// Webhook without configured secret fails closed (503).
	client.Post("/bkash/webhook", url.Values{"provider_ref": {*payment.ProviderRef}}).
		AssertStatus(503)
}

func TestQueuedSendAndExports(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.BalancePaisa = 50000 })
	contact := models.Contact{UserID: user.ID, Name: "Karim", Phone: "8801712345678"}
	if err := model.Create(client.Context(), &contact); err != nil {
		t.Fatal(err)
	}

	// Queued send: sync queue driver runs the job inline in tests.
	client.ActingAs(&user).From("/send").Post("/send", url.Values{
		"recipients": {"01712345678"}, "body": {"Queued hello"}, "queued": {"true"},
	}).AssertRedirect("/reports")
	client.AssertDatabaseHas("messages", db.Values{"user_id": user.ID, "status": "sent"})

	client.ActingAs(&user).Get("/contacts/export").AssertOK()
	client.ActingAs(&user).Get("/contacts/export?format=xlsx").AssertOK()
	client.ActingAs(&user).Get("/reports/export").AssertOK()
	client.ActingAs(&user).Get("/contacts/template").AssertOK()
}
