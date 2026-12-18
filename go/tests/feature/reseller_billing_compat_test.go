package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/tests"
)

func TestResellerCreatesChildAndTransfersBalance(t *testing.T) {
	client := tests.New(t)
	sp := client.Create(factories.User, func(u *models.User) {
		u.Role = models.RoleSP
		u.BalancePaisa = 100000
		u.MaskingRatePaisa = 55
		u.NonMaskingRatePaisa = 28
	})
	customer := client.Create(factories.User)

	client.ActingAs(&customer).Get("/reseller").AssertForbidden()
	client.ActingAs(&sp).Get("/reseller").AssertOK().AssertInertia("Reseller")

	client.ActingAs(&sp).From("/reseller").Post("/reseller/children", url.Values{
		"name": {"Child One"}, "email": {"child1@example.com"},
		"password": {"secret123"}, "role": {"ssp"},
	}).AssertRedirectBackWithoutErrors()
	child, err := model.Query[models.User]().WhereEq("email", "child1@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if child.Role != models.RoleSSP || child.ParentID == nil || *child.ParentID != sp.ID {
		t.Fatalf("child role/parent wrong: %+v", child)
	}
	if child.MaskingRatePaisa != 55 || child.NonMaskingRatePaisa != 28 {
		t.Fatalf("rates should default to actor rates, got %d/%d", child.MaskingRatePaisa, child.NonMaskingRatePaisa)
	}

	// SSP cannot create another SSP.
	client.ActingAs(&child).From("/reseller").Post("/reseller/children", url.Values{
		"name": {"Bad"}, "email": {"bad@example.com"}, "password": {"secret123"}, "role": {"ssp"},
	}).AssertRedirectBackWithErrors("role")

	base := "/reseller/children/" + strconv.FormatInt(child.ID, 10)
	client.ActingAs(&sp).From("/reseller").Post(base+"/recharge", url.Values{
		"amount_paisa": {"20000"}, "type": {"add"},
	}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("users", db.Values{"id": sp.ID, "balance_paisa": 80000})
	client.AssertDatabaseHas("users", db.Values{"id": child.ID, "balance_paisa": 20000})

	// Overdraw is refused, balances unchanged.
	client.ActingAs(&sp).From("/reseller").Post(base+"/recharge", url.Values{
		"amount_paisa": {"99999900"}, "type": {"add"},
	}).AssertRedirectBackWithErrors("amount_paisa")
	client.AssertDatabaseHas("users", db.Values{"id": child.ID, "balance_paisa": 20000})

	client.ActingAs(&sp).From("/reseller").Put(base+"/rate", url.Values{
		"masking_rate_paisa": {"62"}, "non_masking_rate_paisa": {"32"},
	}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("users", db.Values{"id": child.ID, "masking_rate_paisa": 62})
}

func TestBillingRechargeAndPlanApprovalCreditsOnce(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	admin := client.Create(factories.User, func(u *models.User) { u.Role = models.RoleAdmin })
	plan := models.Plan{Title: "Starter", PricePaisa: 50000, AllowAPI: true,
		MaskingRatePaisa: 80, NonMaskingRatePaisa: 40, Duration: "30 days", Status: true}
	if err := model.Create(client.Context(), &plan); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).Get("/billing").AssertOK().AssertInertia("Billing")
	client.ActingAs(&user).From("/billing").Post("/billing/recharge", url.Values{
		"amount_paisa": {"50000"}, "manual_data": {"test-trx"},
	}).AssertRedirectBackWithoutErrors()
	recharge, err := model.Query[models.Recharge]().WhereEq("user_id", user.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	approve := "/admin/billing/recharges/" + strconv.FormatInt(recharge.ID, 10) + "/approve"
	client.ActingAs(&user).Post(approve, nil).AssertForbidden()
	client.ActingAs(&admin).From("/admin/billing").Post(approve, nil).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "balance_paisa": 50000})
	// Second approve must not credit again.
	client.ActingAs(&admin).From("/admin/billing").Post(approve, nil).AssertRedirectBackWithErrors("status")
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "balance_paisa": 50000})

	client.ActingAs(&user).From("/billing").
		Post("/billing/plans/"+strconv.FormatInt(plan.ID, 10)+"/subscribe", nil).
		AssertRedirectBackWithoutErrors()
	sub, err := model.Query[models.PlanSubscribe]().WhereEq("user_id", user.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&admin).From("/admin/billing").
		Post("/admin/billing/subscribes/"+strconv.FormatInt(sub.ID, 10)+"/approve", nil).
		AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("users", db.Values{
		"id": user.ID, "balance_paisa": 100000, "masking_rate_paisa": 80, "non_masking_rate_paisa": 40,
	})
}

func TestCompatApisAndIncoming(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.BalancePaisa = 100000 })
	plain, key, err := models.NewAPIKey(user.ID, "compat")
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &key); err != nil {
		t.Fatal(err)
	}

	client.Get("/api/getBalanceApi?api_key=" + plain).AssertOK()
	client.Get("/api/getBalanceApi?api_key=wrong").AssertOK()
	client.Get("/api/smsapi?api_key=" + plain + "&number=01711111111&message=Hello").AssertOK()
	client.Get("/api/v2/Balance?api_key=" + plain).AssertOK()
	client.Get("/api/v2/SendSMS?api_key=" + plain + "&MobileNumbers=01711111111&Message=Hi").AssertOK()
	client.AssertDatabaseCount("campaigns", 2)

	// Incoming webhook stores to inbox, dedupes by message_id.
	client.Post("/api/incoming", url.Values{
		"sender": {"8801711111111"}, "receiver": {"8801822222222"},
		"message": {"Reply"}, "message_id": {"in-1"},
	}).AssertOK()
	client.Post("/api/incoming", url.Values{
		"sender": {"8801711111111"}, "receiver": {"8801822222222"},
		"message": {"Reply"}, "message_id": {"in-1"},
	}).AssertOK()
	client.AssertDatabaseCount("inbox_messages", 1)
}

func TestSendSmsJobProcessesQueuedMessageOnce(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	campaign := models.Campaign{UserID: user.ID, SenderLabel: "Non-Masking",
		Body: "Hi", Encoding: "gsm7", Segments: 1, RecipientCount: 1, Status: "sending", Source: "web"}
	if err := model.Create(client.Context(), &campaign); err != nil {
		t.Fatal(err)
	}
	message := models.Message{CampaignID: campaign.ID, UserID: user.ID,
		Recipient: "8801711111111", Body: "Hi", Encoding: "gsm7", Segments: 1, Status: "queued"}
	if err := model.Create(client.Context(), &message); err != nil {
		t.Fatal(err)
	}
	job := jobs.SendSmsJob{MessageID: message.ID}
	if err := job.Handle(client.Context()); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("messages", db.Values{"id": message.ID, "status": "sent"})
	if err := job.Handle(client.Context()); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("messages", db.Values{"id": message.ID, "status": "sent"})
}
