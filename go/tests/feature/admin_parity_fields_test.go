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

// Old-admin-panel parity fields added 2026-12-18: user white-label /
// address / low-balance / notes / initial balance, blog tags+SEO meta,
// testimonial satisfy-about+stars, plan 15_days duration, gateway-type
// search, billing search filter. Mock only — no real SMS/payment.
func TestAdminParityFields(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, func(u *models.User) { u.Role = models.RoleSuperAdmin })

	// User create with the full PHP field set.
	client.ActingAs(&admin).From("/admin/users/create").Post("/admin/users", url.Values{
		"name": {"Parity Customer"}, "email": {"parity@example.test"},
		"role": {"customer"}, "status": {"active"}, "allow_api": {"true"},
		"company_name": {"Parity Ltd"}, "white_label_title": {"Parity SMS"},
		"address": {"Dhaka"}, "notes": {"vip"}, "image": {"uploads/p.png"},
		"balance_paisa": {"50000"}, "low_blnc_alrt_paisa": {"10000"},
		"password": {"password123"}, "password_confirmation": {"password123"},
	}).AssertRedirect("/admin/users")
	created, err := model.Query[models.User]().WhereEq("email", "parity@example.test").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if created.BalancePaisa != 50000 || created.LowBlncAlrtPaisa != 10000 ||
		created.WhiteLabelTitle == nil || *created.WhiteLabelTitle != "Parity SMS" ||
		created.Address == nil || *created.Address != "Dhaka" ||
		created.Notes == nil || *created.Notes != "vip" {
		t.Fatalf("parity user fields wrong: %+v", created)
	}
	client.AssertDatabaseHas("transactions", map[string]any{
		"user_id": created.ID, "amount_paisa": int64(50000),
	})

	// Plan with PHP 15_days duration.
	client.ActingAs(&admin).From("/admin/plans").Post("/admin/plans", url.Values{
		"title": {"15 Day Pack"}, "price_paisa": {"10000"}, "total_sms": {"200"},
		"duration": {"15_days"}, "status": {"true"}, "allow_api": {"true"},
	}).AssertRedirectBackWithoutErrors()
	plan, err := model.Query[models.Plan]().WhereEq("title", "15 Day Pack").First(client.Context())
	if err != nil || plan.Duration != "15_days" {
		t.Fatalf("15_days plan wrong: %+v %v", plan, err)
	}

	// Assign plan with modal options: no rate update, no balance credit.
	before := created.BalancePaisa
	client.ActingAs(&admin).PostJSON("/admin/users/assign-plan", map[string]any{
		"user_id": created.ID, "plan_id": plan.ID, "duration_days": 10,
		"update_rates": "false", "add_balance": "false", "notes": "trial",
	}).AssertOK()
	created, _ = model.Find[models.User](client.Context(), created.ID)
	if created.BalancePaisa != before {
		t.Fatalf("add_balance=false still credited: %d -> %d", before, created.BalancePaisa)
	}

	// Recharge modal fields land in manual_data + ledger description.
	client.ActingAs(&admin).PostJSON("/admin/users/recharge", map[string]any{
		"user_id": created.ID, "amount_paisa": 20000, "type": "add",
		"payment_method": "bKash", "transaction_id": "TRXTEST1", "notes": "topup",
	}).AssertOK()
	recharge, err := model.Query[models.Recharge]().WhereEq("user_id", created.ID).
		Latest("id").First(client.Context())
	if err != nil || recharge.ManualData == nil {
		t.Fatalf("recharge manual_data missing: %+v %v", recharge, err)
	}

	// Blog tags + SEO meta, testimonial satisfy/stars.
	client.ActingAs(&admin).From("/admin/blogs/create").Post("/admin/blogs", url.Values{
		"title": {"Parity Blog"}, "status": {"1"}, "body": {"hello"},
		"tags": {"sms, bd"}, "meta_title": {"Meta T"}, "meta_description": {"Meta D"},
	}).AssertRedirect("/admin/blogs")
	blog, err := model.Query[models.CMSItem]().WhereEq("title", "Parity Blog").First(client.Context())
	if err != nil || blog.Tags == nil || *blog.Tags != "sms, bd" ||
		blog.MetaTitle == nil || *blog.MetaTitle != "Meta T" {
		t.Fatalf("blog parity fields wrong: %+v %v", blog, err)
	}
	client.ActingAs(&admin).From("/admin/testimonials/create").Post("/admin/testimonials", url.Values{
		"title": {"Happy Client"}, "status": {"1"}, "body": {"great"},
		"satisfy_about": {"Support"}, "star": {"4"},
	}).AssertRedirect("/admin/testimonials")
	tst, err := model.Query[models.CMSItem]().WhereEq("title", "Happy Client").First(client.Context())
	if err != nil || tst.Star != 4 || tst.SatisfyAbout == nil || *tst.SatisfyAbout != "Support" {
		t.Fatalf("testimonial parity fields wrong: %+v %v", tst, err)
	}

	// Gateway-type + billing search filters render.
	client.ActingAs(&admin).Get("/admin/gateway-types?search=nope").AssertOK().
		AssertInertia("AdminGatewayTypes")
	client.ActingAs(&admin).Get("/admin/billing?search=" + recharge.InvoiceNo).AssertOK().
		AssertInertia("AdminBilling")
	client.ActingAs(&admin).Get("/admin/users?low_balance=1").AssertOK().
		AssertInertia("AdminUsers")
	_ = strconv.FormatInt(created.ID, 10)
}
