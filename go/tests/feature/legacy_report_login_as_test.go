package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// Legacy-imported PHP sms history lives under legacy_import campaigns
// with the channel on messages.source; the quick report must see it
// (PHP: group_id/campaign_id null = quick), with the real sender name.
func TestLegacyImportQuickReportAndAdminLoginAs(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, func(u *models.User) { u.Role = models.RoleSuperAdmin })
	// Legacy customer role string, as imported from PHP.
	customer := client.Create(factories.User, func(u *models.User) { u.Role = models.Role("user") })
	ctx := client.Context()

	sender := models.SenderID{UserID: customer.ID, Name: "BrandSMS", Masking: true, Status: "approved"}
	if err := model.Create(ctx, &sender); err != nil {
		t.Fatal(err)
	}
	campaign := models.Campaign{UserID: customer.ID, SenderLabel: "Legacy",
		Body: "Legacy SMS history import", Encoding: "gsm7", Segments: 1,
		Status: "completed", Source: "legacy_import"}
	if err := model.Create(ctx, &campaign); err != nil {
		t.Fatal(err)
	}
	src, op := "api", "gp"
	msg := models.Message{CampaignID: campaign.ID, UserID: customer.ID,
		Recipient: "8801712345678", Body: "legacy hello", Encoding: "gsm7",
		Segments: 1, CostPaisa: 45, Status: "delivered",
		Source: &src, Operator: &op, LegacySenderID: &sender.ID}
	if err := model.Create(ctx, &msg); err != nil {
		t.Fatal(err)
	}

	// Admin quick report sees the legacy row; source filter keeps it.
	client.ActingAs(&admin).WithHeader("Accept", "application/json").
		Get("/admin/reports/quick-sms").AssertOK().
		AssertJSON(map[string]any{"summary": map[string]any{"total": 1, "cost_paisa": 45}})
	client.ActingAs(&admin).WithHeader("Accept", "application/json").
		Get("/admin/reports/quick-sms?source=api").AssertOK().
		AssertJSON(map[string]any{"summary": map[string]any{"total": 1}})
	client.ActingAs(&admin).WithHeader("Accept", "application/json").
		Get("/admin/reports/quick-sms?source=web").AssertOK().
		AssertJSON(map[string]any{"summary": map[string]any{"total": 0}})
	client.ActingAs(&admin).WithHeader("Accept", "application/json").
		Get("/admin/reports/quick-sms?sender=BrandSMS").AssertOK().
		AssertJSON(map[string]any{"summary": map[string]any{"total": 1}})
	// Group report must not claim the quick legacy row.
	client.ActingAs(&admin).WithHeader("Accept", "application/json").
		Get("/admin/reports/group-sms").AssertOK().
		AssertJSON(map[string]any{"summary": map[string]any{"total": 0}})

	// Customer list finds legacy role "user" rows under role=customer.
	client.ActingAs(&admin).Get("/admin/users?role=customer").AssertOK().
		AssertInertia("AdminUsers")

	// Admin login-as works for the customer and returns to admin.
	client.ActingAs(&admin).From("/admin/users?role=customer").
		Post("/admin/users/"+strconv.FormatInt(customer.ID, 10)+"/login-as", url.Values{}).
		AssertRedirect("/dashboard")
	client.Get("/dashboard").AssertOK().AssertInertia("Dashboard")
	client.Get("/return-to-admin").AssertRedirect("/admin")
	// A customer cannot login-as anyone.
	client.ActingAs(&customer).From("/dashboard").
		Post("/admin/users/"+strconv.FormatInt(admin.ID, 10)+"/login-as", url.Values{}).
		AssertForbidden()
}
