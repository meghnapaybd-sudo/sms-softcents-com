package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// Dashboard parity: every role sees the old PHP panel counters, computed
// from real rows, with the filter window applied for admin/customer and
// all-time + today counters for SP/SSP.
func TestDashboardParityPerRole(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := client.Create(factories.User, func(u *models.User) { u.Role = models.RoleAdmin })
	sp := client.Create(factories.User, func(u *models.User) { u.Role = models.RoleSP })
	ssp := client.Create(factories.User, func(u *models.User) {
		u.Role = models.RoleSSP
		u.ParentID = &sp.ID
	})
	customer := client.Create(factories.User, func(u *models.User) {
		u.ParentID = &ssp.ID
		u.BalancePaisa = 12345
		u.NonMaskingRatePaisa = 39
		u.MaskingRatePaisa = 75
	})
	other := client.Create(factories.User)

	campaign := models.Campaign{UserID: customer.ID, SenderLabel: "SoftCents",
		Body: "hello", Encoding: "gsm7", Segments: 1, Status: "completed", Source: "web"}
	if err := model.Create(ctx, &campaign); err != nil {
		t.Fatal(err)
	}
	// Today: 1 delivered, 1 queued. Yesterday: 1 failed.
	for _, status := range []string{"delivered", "queued"} {
		msg := models.Message{CampaignID: campaign.ID, UserID: customer.ID,
			Recipient: "8801712345678", Body: "hello", Encoding: "gsm7",
			Segments: 1, CostPaisa: 39, Status: status}
		if err := model.Create(ctx, &msg); err != nil {
			t.Fatal(err)
		}
	}
	old := models.Message{CampaignID: campaign.ID, UserID: customer.ID,
		Recipient: "8801712345678", Body: "old", Encoding: "gsm7",
		Segments: 1, CostPaisa: 39, Status: "failed",
		CreatedAt: time.Now().AddDate(0, 0, -1)}
	if err := model.Create(ctx, &old); err != nil {
		t.Fatal(err)
	}
	// Other customer's SMS must not leak into customer/SP/SSP scope.
	otherMsg := models.Message{CampaignID: campaign.ID, UserID: other.ID,
		Recipient: "8801812345678", Body: "x", Encoding: "gsm7",
		Segments: 1, CostPaisa: 39, Status: "delivered"}
	if err := model.Create(ctx, &otherMsg); err != nil {
		t.Fatal(err)
	}
	recharge := models.Recharge{UserID: customer.ID, AmountPaisa: 50000,
		InvoiceNo: "INV-DASH-1", Status: "approved", ResellerID: &ssp.ID}
	if err := model.Create(ctx, &recharge); err != nil {
		t.Fatal(err)
	}
	group := models.ContactGroup{UserID: customer.ID, Name: "G1"}
	contact := models.Contact{UserID: customer.ID, Name: "C1", Phone: "8801712345678"}
	template := models.Template{UserID: customer.ID, Name: "T1", Text: "hi", Status: true}
	plan := models.Plan{Title: "Starter", PricePaisa: 50000, Duration: "30 days", Status: true}
	gateway := models.SmsGateway{Name: "GW1", Driver: "mock", Status: true}
	for _, err := range []error{
		model.Create(ctx, &group), model.Create(ctx, &contact),
		model.Create(ctx, &template), model.Create(ctx, &plan),
		model.Create(ctx, &gateway),
	} {
		if err != nil {
			t.Fatal(err)
		}
	}

	json := func(actor *models.User, path string, want map[string]any) {
		client.ActingAs(actor).WithHeader("Accept", "application/json").
			Get(path).AssertOK().AssertJSON(want)
	}

	// Customer, Today filter: only today's 2 SMS, recharge today,
	// groups/contacts/templates totals, tariff string.
	json(&customer, "/dashboard/data?filter=today", map[string]any{
		"role": "customer", "total_sms": 2, "success_sms": 1, "pending_sms": 1,
		"canceled_sms": 0, "recharge_amount": "৳500.00",
		"groups": 1, "contacts": 1, "templates": 1,
		"subscription_subscribe": "৳0.39 / ৳0.75",
	})
	// Customer, All Time: yesterday's failed SMS joins.
	json(&customer, "/dashboard/data?filter=all_time", map[string]any{
		"total_sms": 3, "canceled_sms": 1,
	})
	// Customer dashboard page renders.
	client.ActingAs(&customer).Get("/dashboard").AssertOK().AssertInertia("Dashboard")

	// Admin, Today: platform SMS (customer 2 + other 1), master totals.
	json(&admin, "/admin/dashboard/data?filter=today", map[string]any{
		"role": "admin", "total_sms": 3, "success_sms": 2, "pending_sms": 1,
		"customers": 2, "plans": 1, "api_gateways": 1, "andriod_gateways": 1,
		"recharge_amount": "৳500.00",
	})
	// Customer cannot use the admin endpoint.
	client.ActingAs(&customer).WithHeader("Accept", "application/json").
		Get("/admin/dashboard/data").AssertForbidden()

	// SP: downline = ssp + customer; all-time SMS, today separate.
	json(&sp, "/reseller/dashboard/data", map[string]any{
		"role": "sp", "ssps": 1, "customers": 0, "total_downline": 2,
		"total_sms": 3, "today_sms": 2, "success_sms": 1,
		"pending_sms": 1, "canceled_sms": 1,
	})
	// SSP: own customer, recharge issued by SSP.
	json(&ssp, "/reseller/dashboard/data", map[string]any{
		"role": "ssp", "customers": 1, "total_sms": 3, "today_sms": 2,
		"recharge_amount": "৳500.00",
	})
	// SP/SSP dashboard page renders their own dashboard.
	client.ActingAs(&sp).Get("/dashboard").AssertOK().AssertInertia("Dashboard")
	client.ActingAs(&ssp).Get("/dashboard").AssertOK().AssertInertia("Dashboard")
	client.ActingAs(&admin).Get("/dashboard").AssertOK().AssertInertia("Dashboard")

	// Yearly statistics + overview for the customer.
	json(&customer, "/dashboard/yearly-statistics", map[string]any{
		"success": true, "total_sms": 3,
	})
	json(&customer, "/dashboard/users-overview", map[string]any{
		"success_sms": 1, "canceled_sms": 1, "pending_sms": 1, "total_sms": 3,
	})
}
