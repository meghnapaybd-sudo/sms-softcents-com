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

// Separate SP/SSP pages (PHP sidebar parity): each menu item is its own
// page, downline isolation is strict, recharge approve credits once.
func TestResellerSeparatePagesAndIsolation(t *testing.T) {
	client := tests.New(t)
	sp := client.Create(factories.User, func(u *models.User) {
		u.Role = models.RoleSP
		u.BalancePaisa = 100000
	})
	ssp := client.Create(factories.User, func(u *models.User) {
		u.Role = models.RoleSSP
		u.ParentID = &sp.ID
		u.BalancePaisa = 50000
	})
	customer := client.Create(factories.User, func(u *models.User) {
		u.Role = models.RoleCustomer
		u.ParentID = &ssp.ID
	})
	otherSP := client.Create(factories.User, func(u *models.User) {
		u.Role = models.RoleSP
		u.BalancePaisa = 100000
	})

	// SP sees every page; SSP is forbidden from sub-reseller pages;
	// a plain customer is forbidden from all of them.
	spPages := map[string]string{
		"/reseller/sub-resellers/create": "ResellerSubCreate",
		"/reseller/sub-resellers":        "ResellerSubManage",
		"/reseller/customers/create":     "ResellerCustomerCreate",
		"/reseller/customers":            "ResellerCustomerManage",
		"/reseller/tariffs":              "ResellerTariffs",
		"/reseller/recharge-requests":    "ResellerRechargeRequests",
		"/reseller/my-recharge":          "ResellerMyRecharge",
		"/reseller/gateways/create":      "ResellerGatewayCreate",
		"/reseller/gateways":             "ResellerGateways",
		"/reseller/traffic-reports":      "ResellerTraffic",
	}
	for path, page := range spPages {
		client.ActingAs(&sp).Get(path).AssertOK().AssertInertia(page)
		client.ActingAs(&customer).Get(path).AssertForbidden()
	}
	client.ActingAs(&ssp).Get("/reseller/sub-resellers").AssertForbidden()
	client.ActingAs(&ssp).Get("/reseller/sub-resellers/create").AssertForbidden()
	for _, path := range []string{
		"/reseller/customers", "/reseller/customers/create", "/reseller/tariffs",
		"/reseller/recharge-requests", "/reseller/my-recharge",
		"/reseller/gateways", "/reseller/gateways/create", "/reseller/traffic-reports",
	} {
		client.ActingAs(&ssp).Get(path).AssertOK()
	}

	// Status toggle: own child works, another reseller's child 404s.
	sspPath := "/reseller/children/" + strconv.FormatInt(ssp.ID, 10) + "/status"
	client.ActingAs(&otherSP).From("/reseller/sub-resellers").Post(sspPath, url.Values{}).
		AssertNotFound()
	client.ActingAs(&sp).From("/reseller/sub-resellers").Post(sspPath, url.Values{}).
		AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("users", db.Values{"id": ssp.ID, "status": "suspend"})
	client.ActingAs(&sp).From("/reseller/sub-resellers").Post(sspPath, url.Values{}).
		AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("users", db.Values{"id": ssp.ID, "status": "active"})
}

func TestResellerRechargeRequestApproveOnce(t *testing.T) {
	client := tests.New(t)
	ssp := client.Create(factories.User, func(u *models.User) {
		u.Role = models.RoleSSP
		u.BalancePaisa = 50000
	})
	customer := client.Create(factories.User, func(u *models.User) {
		u.Role = models.RoleCustomer
		u.ParentID = &ssp.ID
		u.BalancePaisa = 1000
	})
	otherSSP := client.Create(factories.User, func(u *models.User) {
		u.Role = models.RoleSSP
		u.BalancePaisa = 50000
	})

	// Customer files a recharge request addressed to the SSP parent.
	client.ActingAs(&customer).From("/billing").Post("/billing/recharge", url.Values{
		"amount_paisa": {"20000"}, "manual_data": {"TrxID TEST1"},
	}).AssertRedirectBackWithoutErrors()
	req, err := model.Query[models.Recharge]().
		WhereEq("user_id", customer.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if req.ResellerID == nil || *req.ResellerID != ssp.ID {
		t.Fatalf("recharge should be addressed to parent ssp, got %+v", req.ResellerID)
	}
	approve := "/reseller/recharge-requests/" + strconv.FormatInt(req.ID, 10) + "/approve"
	reject := "/reseller/recharge-requests/" + strconv.FormatInt(req.ID, 10) + "/reject"

	// Another reseller cannot approve/reject it (404, balances intact).
	client.ActingAs(&otherSSP).From("/reseller/recharge-requests").
		Post(approve, url.Values{}).AssertNotFound()
	client.AssertDatabaseHas("users", db.Values{"id": customer.ID, "balance_paisa": 1000})

	// Owner approves: balance moves ssp -> customer exactly once.
	client.ActingAs(&ssp).From("/reseller/recharge-requests").
		Post(approve, url.Values{}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("users", db.Values{"id": ssp.ID, "balance_paisa": 30000})
	client.AssertDatabaseHas("users", db.Values{"id": customer.ID, "balance_paisa": 21000})
	client.AssertDatabaseHas("recharges", db.Values{"id": req.ID, "status": "approved"})

	// Second approve/reject are refused, no double credit.
	client.ActingAs(&ssp).From("/reseller/recharge-requests").
		Post(approve, url.Values{}).AssertRedirectBackWithErrors("status")
	client.ActingAs(&ssp).From("/reseller/recharge-requests").
		Post(reject, url.Values{}).AssertRedirectBackWithErrors("status")
	client.AssertDatabaseHas("users", db.Values{"id": customer.ID, "balance_paisa": 21000})
	client.AssertDatabaseHas("users", db.Values{"id": ssp.ID, "balance_paisa": 30000})

	// SSP recharge-my-account files a pending request to its parent SP.
	sp := client.Create(factories.User, func(u *models.User) { u.Role = models.RoleSP })
	childSSP := client.Create(factories.User, func(u *models.User) {
		u.Role = models.RoleSSP
		u.ParentID = &sp.ID
	})
	client.ActingAs(&childSSP).From("/reseller/my-recharge").
		Post("/reseller/my-recharge", url.Values{"amount_paisa": {"30000"}}).
		AssertRedirect("/reseller/my-recharge")
	mine, err := model.Query[models.Recharge]().
		WhereEq("user_id", childSSP.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if mine.Status != "pending" || mine.ResellerID == nil || *mine.ResellerID != sp.ID {
		t.Fatalf("my-recharge should be pending to parent sp: %+v", mine)
	}
}

func TestResellerGatewayPagesIsolation(t *testing.T) {
	client := tests.New(t)
	sp := client.Create(factories.User, func(u *models.User) { u.Role = models.RoleSP })
	other := client.Create(factories.User, func(u *models.User) { u.Role = models.RoleSSP })

	client.ActingAs(&sp).From("/reseller/gateways/create").
		Post("/reseller/gateways", url.Values{
			"name": {"bKash Personal"}, "driver": {"manual"},
			"charge_paisa": {"150"}, "status": {"true"}, "is_manual": {"true"},
			"instructions": {"Send money then submit TrxID"},
		}).AssertRedirect("/reseller/gateways")
	gw, err := model.Query[models.PaymentGateway]().
		WhereEq("name", "bKash Personal").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if gw.UserID == nil || *gw.UserID != sp.ID || !gw.Status {
		t.Fatalf("gateway owner/status wrong: %+v", gw)
	}
	gwPath := "/reseller/gateways/" + strconv.FormatInt(gw.ID, 10)

	// Another reseller cannot edit or delete it.
	client.ActingAs(&other).From("/reseller/gateways").Put(gwPath, url.Values{
		"name": {"Hijack"}, "driver": {"manual"},
	}).AssertForbidden()
	client.ActingAs(&other).From("/reseller/gateways").Delete(gwPath).
		AssertForbidden()

	// Owner edits, then deletes.
	client.ActingAs(&sp).From("/reseller/gateways").Put(gwPath, url.Values{
		"name": {"bKash Merchant"}, "driver": {"bkash"},
		"charge_paisa": {"100"}, "status": {"true"},
	}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("payment_gateways",
		db.Values{"id": gw.ID, "name": "bKash Merchant", "charge_paisa": 100})
	client.ActingAs(&sp).From("/reseller/gateways").Delete(gwPath).
		AssertRedirectBackWithoutErrors()
	if _, err := model.Find[models.PaymentGateway](client.Context(), gw.ID); err == nil {
		t.Fatal("gateway should be deleted")
	}
}
