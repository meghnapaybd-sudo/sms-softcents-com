package feature_test

import (
	"strconv"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func idPath(base string, id int64, suffix string) string {
	return base + "/" + strconv.FormatInt(id, 10) + suffix
}

func TestUserRechargeSubscriberShowPrintFilterOwnership(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	plan := models.Plan{Title: "Granularity Plan", PricePaisa: 50000, AllowAPI: true,
		MaskingRatePaisa: 80, NonMaskingRatePaisa: 40, TotalSMS: 1000,
		Duration: "monthly", Status: true}
	if err := model.Create(client.Context(), &plan); err != nil {
		t.Fatal(err)
	}
	recharge := models.Recharge{UserID: user.ID, AmountPaisa: 25000,
		InvoiceNo: "RCH-OWN-1", Status: "approved"}
	foreign := models.Recharge{UserID: other.ID, AmountPaisa: 99000,
		InvoiceNo: "RCH-FOREIGN-1", Status: "pending"}
	pending := models.Recharge{UserID: user.ID, AmountPaisa: 10000,
		InvoiceNo: "RCH-OWN-2", Status: "pending"}
	for _, row := range []*models.Recharge{&recharge, &foreign, &pending} {
		if err := model.Create(client.Context(), row); err != nil {
			t.Fatal(err)
		}
	}
	invoice := "PLN-OWN-1"
	expire := time.Now().AddDate(0, 1, 0)
	sub := models.PlanSubscribe{PlanID: plan.ID, UserID: user.ID, InvoiceNo: &invoice,
		PricePaisa: plan.PricePaisa, MaskingRatePaisa: 80, NonMaskingRatePaisa: 40,
		TotalSMS: 1000, Status: "approved", WillExpire: &expire}
	foreignSub := models.PlanSubscribe{PlanID: plan.ID, UserID: other.ID,
		PricePaisa: plan.PricePaisa, Status: "pending"}
	for _, row := range []*models.PlanSubscribe{&sub, &foreignSub} {
		if err := model.Create(client.Context(), row); err != nil {
			t.Fatal(err)
		}
	}

	// Own show/print OK (Inertia + JSON + printable HTML).
	client.ActingAs(&user).Get(idPath("/billing/recharges", recharge.ID, "")).
		AssertOK().AssertInertia("BillingInvoice")
	client.ActingAs(&user).GetJSON(idPath("/billing/recharges", recharge.ID, "")).
		AssertOK().AssertJSONPath("invoice.invoice_no", "RCH-OWN-1")
	client.ActingAs(&user).Get(idPath("/billing/recharges", recharge.ID, "/print")).AssertOK()
	client.ActingAs(&user).Get(idPath("/billing/subscribers", sub.ID, "")).
		AssertOK().AssertInertia("BillingInvoice")
	client.ActingAs(&user).GetJSON(idPath("/billing/subscribers", sub.ID, "/print")).
		AssertOK().AssertJSONPath("invoice.plan_title", "Granularity Plan")

	// Another user's rows are 404, never leaked.
	client.ActingAs(&user).Get(idPath("/billing/recharges", foreign.ID, "")).AssertNotFound()
	client.ActingAs(&user).Get(idPath("/billing/recharges", foreign.ID, "/print")).AssertNotFound()
	client.ActingAs(&user).Get(idPath("/billing/subscribers", foreignSub.ID, "")).AssertNotFound()
	client.ActingAs(&user).Get(idPath("/billing/subscribers", foreignSub.ID, "/print")).AssertNotFound()

	// Filter: status + search + date, own rows only.
	resp := client.ActingAs(&user).PostJSON("/billing/recharges/filter",
		map[string]any{"status": "approved"})
	resp.AssertOK().AssertJSONPath("recharges.total", float64(1))
	resp = client.ActingAs(&user).PostJSON("/billing/recharges/filter",
		map[string]any{"search": "FOREIGN"})
	resp.AssertOK().AssertJSONPath("recharges.total", float64(0))
	today := time.Now().Format("2006-01-02")
	resp = client.ActingAs(&user).PostJSON("/billing/subscribers/filter",
		map[string]any{"status": "approved", "from": today, "to": today, "search": "Granularity"})
	resp.AssertOK().AssertJSONPath("subscribers.total", float64(1))
	client.ActingAs(&user).PostJSON("/billing/recharges/filter",
		map[string]any{"from": "not-a-date"}).AssertStatus(400)
}

func TestAdminRechargeSubscriberShowPrintFilter(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, func(u *models.User) { u.Role = models.RoleAdmin })
	user := client.Create(factories.User, func(u *models.User) { u.Name = "Filter Target" })
	plan := models.Plan{Title: "Admin Plan", PricePaisa: 30000,
		MaskingRatePaisa: 70, NonMaskingRatePaisa: 35, Duration: "monthly", Status: true}
	if err := model.Create(client.Context(), &plan); err != nil {
		t.Fatal(err)
	}
	recharge := models.Recharge{UserID: user.ID, AmountPaisa: 15000,
		InvoiceNo: "RCH-ADM-1", Status: "pending"}
	if err := model.Create(client.Context(), &recharge); err != nil {
		t.Fatal(err)
	}
	sub := models.PlanSubscribe{PlanID: plan.ID, UserID: user.ID,
		PricePaisa: plan.PricePaisa, Status: "pending"}
	if err := model.Create(client.Context(), &sub); err != nil {
		t.Fatal(err)
	}

	// Non-admin is forbidden even for their own row via admin routes.
	client.ActingAs(&user).Get(idPath("/admin/billing/recharges", recharge.ID, "")).AssertForbidden()
	client.ActingAs(&user).PostJSON("/admin/billing/recharges/filter", map[string]any{}).AssertForbidden()

	client.ActingAs(&admin).Get(idPath("/admin/billing/recharges", recharge.ID, "")).
		AssertOK().AssertInertia("BillingInvoice")
	client.ActingAs(&admin).Get(idPath("/admin/billing/recharges", recharge.ID, "/print")).AssertOK()
	client.ActingAs(&admin).GetJSON(idPath("/admin/billing/subscribers", sub.ID, "")).
		AssertOK().AssertJSONPath("invoice.plan_title", "Admin Plan")
	client.ActingAs(&admin).Get(idPath("/admin/billing/subscribers", sub.ID, "/print")).AssertOK()

	resp := client.ActingAs(&admin).PostJSON("/admin/billing/recharges/filter",
		map[string]any{"search": "Filter Target", "status": "pending"})
	resp.AssertOK().AssertJSONPath("recharges.total", float64(1))
	resp = client.ActingAs(&admin).PostJSON("/admin/billing/subscribers/filter",
		map[string]any{"user_id": user.ID})
	resp.AssertOK().AssertJSONPath("subscribers.total", float64(1))
}

func TestAdminUserDeleteFilterRechargeAssignPlanTariffsBulk(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, func(u *models.User) { u.Role = models.RoleAdmin })
	superadmin := client.Create(factories.User, func(u *models.User) { u.Role = models.RoleSuperAdmin })
	customer := client.Create(factories.User, func(u *models.User) {
		u.BalancePaisa = 20000
		u.Name = "Ops Customer"
	})
	victim := client.Create(factories.User)
	victim2 := client.Create(factories.User)
	plan := models.Plan{Title: "Assign Plan", PricePaisa: 40000, AllowAPI: true,
		MaskingRatePaisa: 60, NonMaskingRatePaisa: 30, TotalSMS: 500,
		Duration: "monthly", Status: true}
	if err := model.Create(client.Context(), &plan); err != nil {
		t.Fatal(err)
	}

	// Filter (admin only via middleware).
	client.ActingAs(&customer).PostJSON("/admin/users/filter", map[string]any{}).AssertForbidden()
	resp := client.ActingAs(&admin).PostJSON("/admin/users/filter",
		map[string]any{"search": "Ops Customer", "role": "customer", "status": "active"})
	resp.AssertOK().AssertJSONPath("users.total", float64(1))

	// Admin recharge add: balance + approved recharge row + ledger.
	resp = client.ActingAs(&admin).PostJSON(idPath("/admin/users", customer.ID, "/recharge"),
		map[string]any{"amount_paisa": 30000, "type": "add", "notes": "cash"})
	resp.AssertOK().AssertJSONPath("balance_paisa", float64(50000))
	client.AssertDatabaseHas("users", db.Values{"id": customer.ID, "balance_paisa": 50000})
	client.AssertDatabaseHas("recharges", db.Values{
		"user_id": customer.ID, "amount_paisa": 30000, "status": "approved"})
	client.AssertDatabaseHas("transactions", db.Values{
		"user_id": customer.ID, "type": "recharge", "amount_paisa": 30000,
		"balance_after_paisa": 50000})

	// Deduct with ledger; overdraw refused; self-recharge forbidden.
	resp = client.ActingAs(&admin).PostJSON("/admin/users/recharge",
		map[string]any{"user_id": customer.ID, "amount_paisa": 5000, "type": "deduct"})
	resp.AssertOK().AssertJSONPath("balance_paisa", float64(45000))
	client.AssertDatabaseHas("transactions", db.Values{
		"user_id": customer.ID, "type": "adjustment", "amount_paisa": -5000})
	client.ActingAs(&admin).PostJSON(idPath("/admin/users", customer.ID, "/recharge"),
		map[string]any{"amount_paisa": 99999900, "type": "deduct"}).AssertStatus(400)
	client.AssertDatabaseHas("users", db.Values{"id": customer.ID, "balance_paisa": 45000})
	client.ActingAs(&admin).PostJSON(idPath("/admin/users", admin.ID, "/recharge"),
		map[string]any{"amount_paisa": 10000, "type": "add"}).AssertForbidden()
	client.ActingAs(&customer).PostJSON(idPath("/admin/users", victim.ID, "/recharge"),
		map[string]any{"amount_paisa": 10000, "type": "add"}).AssertForbidden()

	// Assign plan: subscribe + rates/plan/expiry + balance credit + ledger.
	resp = client.ActingAs(&admin).PostJSON(idPath("/admin/users", customer.ID, "/assign-plan"),
		map[string]any{"plan_id": plan.ID})
	resp.AssertOK().AssertJSONPath("balance_paisa", float64(85000))
	client.AssertDatabaseHas("users", db.Values{
		"id": customer.ID, "balance_paisa": 85000, "plan_id": plan.ID,
		"masking_rate_paisa": 60, "non_masking_rate_paisa": 30})
	client.AssertDatabaseHas("plan_subscribes", db.Values{
		"user_id": customer.ID, "plan_id": plan.ID, "status": "approved"})
	client.AssertDatabaseHas("transactions", db.Values{
		"user_id": customer.ID, "type": "plan_purchase", "amount_paisa": 40000})

	// Tariffs bulk-update by ids (admin target skipped for plain admin)
	// and by role scope.
	resp = client.ActingAs(&admin).PostJSON("/admin/tariffs/bulk-update",
		map[string]any{"ids": []int64{customer.ID, victim.ID, admin.ID},
			"masking_rate_paisa": 55, "non_masking_rate_paisa": 25})
	resp.AssertOK().AssertJSONPath("updated", float64(2)).
		AssertJSONPath("skipped", float64(1))
	client.AssertDatabaseHas("users", db.Values{
		"id": customer.ID, "masking_rate_paisa": 55, "non_masking_rate_paisa": 25})
	resp = client.ActingAs(&admin).PostJSON("/admin/tariffs/bulk-update",
		map[string]any{"role": "customer", "masking_rate_paisa": 50,
			"non_masking_rate_paisa": 20})
	resp.AssertOK()
	client.AssertDatabaseHas("users", db.Values{"id": victim2.ID, "masking_rate_paisa": 50})
	client.ActingAs(&admin).PostJSON("/admin/tariffs/bulk-update",
		map[string]any{"masking_rate_paisa": 50, "non_masking_rate_paisa": 20}).AssertStatus(400)

	// Delete guards: self, superadmin, admin-by-plain-admin forbidden.
	client.ActingAs(&admin).Delete(idPath("/admin/users", admin.ID, "")).AssertForbidden()
	client.ActingAs(&superadmin).Delete(idPath("/admin/users", superadmin.ID, "")).AssertForbidden()
	otherAdmin := client.Create(factories.User, func(u *models.User) { u.Role = models.RoleAdmin })
	client.ActingAs(&admin).Delete(idPath("/admin/users", otherAdmin.ID, "")).AssertForbidden()
	client.ActingAs(&customer).Delete(idPath("/admin/users", victim.ID, "")).AssertForbidden()

	// Delete-all skips protected, deletes the rest; empty ids is 400.
	resp = client.ActingAs(&admin).PostJSON("/admin/users/delete-all",
		map[string]any{"ids": []int64{victim.ID, victim2.ID, superadmin.ID, admin.ID}})
	resp.AssertOK().AssertJSONPath("deleted", float64(2)).
		AssertJSONPath("skipped", float64(2))
	client.AssertDatabaseMissing("users", db.Values{"id": victim.ID})
	client.AssertDatabaseHas("users", db.Values{"id": superadmin.ID})
	client.ActingAs(&admin).PostJSON("/admin/users/delete-all",
		map[string]any{"ids": []int64{}}).AssertStatus(400)

	// Single delete (form-style, redirect back without errors).
	client.ActingAs(&admin).From("/admin/users").
		Delete(idPath("/admin/users", customer.ID, "")).AssertRedirect("/admin/users")
	client.AssertDatabaseMissing("users", db.Values{"id": customer.ID})
}
