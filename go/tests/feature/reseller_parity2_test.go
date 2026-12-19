package feature_test

import (
	"net/url"
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// SP/SSP parity round 2: username/confirm/company on create, child
// edit page, hierarchy customers, tariff bulk, gateway logo/charge%/
// requirements, recharge receipt, white-label company, report props.
// NOTE: edit/bulk/traffic-export routes are wired by the parent from
// the reported snippet; until then those subtests 404.

func TestResellerChildCreateUsernameConfirmCompany(t *testing.T) {
	client := tests.New(t)
	sp := client.Create(factories.User, func(u *models.User) { u.Role = models.RoleSP })

	// Confirm mismatch is refused, nothing created.
	client.ActingAs(&sp).From("/reseller/sub-resellers/create").
		Post("/reseller/children", url.Values{
			"role": {"ssp"}, "name": {"Bad Confirm"}, "email": {"bad@example.com"},
			"password": {"secret1"}, "password_confirmation": {"secret2"},
		}).AssertRedirectBackWithErrors("password_confirmation")
	if _, err := model.Query[models.User]().
		WhereEq("email", "bad@example.com").First(client.Context()); err == nil {
		t.Fatal("mismatched confirm must not create the child")
	}

	// Explicit username + company are stored (username normalized).
	client.ActingAs(&sp).From("/reseller/sub-resellers/create").
		Post("/reseller/children", url.Values{
			"role": {"ssp"}, "name": {"Good SSP"}, "username": {"Good.SSP"},
			"email": {"good@example.com"}, "phone": {"01710000000"},
			"password": {"secret1"}, "password_confirmation": {"secret1"},
			"company_name": {"Good Brand"},
		}).AssertRedirectBackWithoutErrors()
	ssp, err := model.Query[models.User]().
		WhereEq("email", "good@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if ssp.Username == nil || *ssp.Username != "good_ssp" {
		t.Fatalf("username not normalized/stored: %+v", ssp.Username)
	}
	if ssp.CompanyName == nil || *ssp.CompanyName != "Good Brand" {
		t.Fatalf("company_name not stored: %+v", ssp.CompanyName)
	}

	// Duplicate explicit username is refused.
	client.ActingAs(&sp).From("/reseller/customers/create").
		Post("/reseller/children", url.Values{
			"role": {"customer"}, "name": {"Dup"}, "username": {"good_ssp"},
			"email":    {"dup@example.com"},
			"password": {"secret1"}, "password_confirmation": {"secret1"},
		}).AssertRedirectBackWithErrors("username")

	// Blank username auto-derives from email, suffixing on collision.
	client.ActingAs(&sp).From("/reseller/customers/create").
		Post("/reseller/children", url.Values{
			"role": {"customer"}, "name": {"Auto"}, "email": {"good_ssp@example.com"},
			"password": {"secret1"}, "password_confirmation": {"secret1"},
		}).AssertRedirectBackWithoutErrors()
	auto, err := model.Query[models.User]().
		WhereEq("email", "good_ssp@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if auto.Username == nil || *auto.Username != "good_ssp_2" {
		t.Fatalf("auto username should suffix on collision: %+v", auto.Username)
	}
}

func TestResellerCustomerHierarchyAndUsernameSearch(t *testing.T) {
	client := tests.New(t)
	sp := client.Create(factories.User, func(u *models.User) { u.Role = models.RoleSP })
	ssp := client.Create(factories.User, func(u *models.User) {
		u.Role = models.RoleSSP
		u.ParentID = &sp.ID
	})
	directName := "directcust"
	client.Create(factories.User, func(u *models.User) {
		u.Role = models.RoleCustomer
		u.ParentID = &sp.ID
		u.Username = &directName
	})
	grandName := "grandcust"
	grand := client.Create(factories.User, func(u *models.User) {
		u.Role = models.RoleCustomer
		u.ParentID = &ssp.ID
		u.Username = &grandName
	})

	// All scope lists direct + SSP-under customers.
	res := client.ActingAs(&sp).Get("/reseller/customers").AssertOK()
	if !strings.Contains(string(res.Body), "grandcust") ||
		!strings.Contains(string(res.Body), "directcust") {
		t.Fatal("hierarchy list should include direct and SSP-under customers")
	}
	// Direct scope excludes the grandchild; SSP scope only it.
	res = client.ActingAs(&sp).Get("/reseller/customers?scope=direct").AssertOK()
	if strings.Contains(string(res.Body), "grandcust") {
		t.Fatal("scope=direct must exclude SSP-under customers")
	}
	res = client.ActingAs(&sp).Get("/reseller/customers?scope=ssp").AssertOK()
	if !strings.Contains(string(res.Body), "grandcust") ||
		strings.Contains(string(res.Body), "directcust") {
		t.Fatal("scope=ssp should list only SSP-under customers")
	}
	// Username search finds the grandchild.
	res = client.ActingAs(&sp).Get("/reseller/customers?search=grandcust").AssertOK()
	if !strings.Contains(string(res.Body), "grandcust") {
		t.Fatal("username search should find the customer")
	}
	// Grandchild is read-only: status toggle (direct-child only) 404s.
	client.ActingAs(&sp).From("/reseller/customers").
		Post("/reseller/children/"+strconv.FormatInt(grand.ID, 10)+"/status", url.Values{}).
		AssertNotFound()
}

func TestResellerChildEditAndTariffBulk(t *testing.T) {
	client := tests.New(t)
	sp := client.Create(factories.User, func(u *models.User) { u.Role = models.RoleSP })
	otherSP := client.Create(factories.User, func(u *models.User) { u.Role = models.RoleSP })
	ssp := client.Create(factories.User, func(u *models.User) {
		u.Role = models.RoleSSP
		u.ParentID = &sp.ID
	})
	customer := client.Create(factories.User, func(u *models.User) {
		u.Role = models.RoleCustomer
		u.ParentID = &sp.ID
	})
	foreign := client.Create(factories.User, func(u *models.User) {
		u.Role = models.RoleCustomer
		u.ParentID = &otherSP.ID
	})
	editPath := "/reseller/children/" + strconv.FormatInt(ssp.ID, 10) + "/edit"
	updatePath := "/reseller/children/" + strconv.FormatInt(ssp.ID, 10)

	client.ActingAs(&sp).Get(editPath).AssertOK().AssertInertia("ResellerChildEdit")
	client.ActingAs(&otherSP).Get(editPath).AssertNotFound()

	// Update name/username/company/status; blank password keeps old.
	client.ActingAs(&sp).From(editPath).Put(updatePath, url.Values{
		"name": {"Renamed SSP"}, "username": {"renamed_ssp"},
		"email": {ssp.Email}, "company_name": {"Renamed Brand"},
		"status": {"pending"}, "password": {""}, "password_confirmation": {""},
		"masking_rate_paisa": {"70"}, "non_masking_rate_paisa": {"40"},
	}).AssertRedirect("/reseller/sub-resellers")
	client.AssertDatabaseHas("users", db.Values{
		"id": ssp.ID, "name": "Renamed SSP", "username": "renamed_ssp",
		"company_name": "Renamed Brand", "status": "pending",
		"masking_rate_paisa": 70, "non_masking_rate_paisa": 40,
	})
	// Another reseller cannot update it.
	client.ActingAs(&otherSP).From("/reseller/sub-resellers").Put(updatePath, url.Values{
		"name": {"Hijack"}, "email": {ssp.Email},
	}).AssertNotFound()

	// Bulk tariff touches only own direct children.
	client.ActingAs(&sp).From("/reseller/tariffs").
		Post("/reseller/tariffs/bulk", url.Values{
			"child_ids[]": {
				strconv.FormatInt(ssp.ID, 10),
				strconv.FormatInt(customer.ID, 10),
				strconv.FormatInt(foreign.ID, 10),
			},
			"masking_rate_paisa": {"80"}, "non_masking_rate_paisa": {"45"},
		}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("users", db.Values{
		"id": customer.ID, "masking_rate_paisa": 80, "non_masking_rate_paisa": 45,
	})
	foreignAfter, err := model.Find[models.User](client.Context(), foreign.ID)
	if err != nil {
		t.Fatal(err)
	}
	if foreignAfter.MaskingRatePaisa == 80 {
		t.Fatal("bulk tariff must not touch another reseller's child")
	}
}

func TestResellerGatewayParityFieldsAndReceipt(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	sp := client.Create(factories.User, func(u *models.User) {
		u.Role = models.RoleSP
		u.BalancePaisa = 100000
	})
	ssp := client.Create(factories.User, func(u *models.User) {
		u.Role = models.RoleSSP
		u.ParentID = &sp.ID
	})

	// Gateway with logo, charge %, phone_required, accept_img.
	client.ActingAs(&sp).From("/reseller/gateways/create").
		Upload("/reseller/gateways", url.Values{
			"name": {"bKash Personal"}, "driver": {"manual"},
			"charge_percent": {"1.5"}, "charge_paisa": {"0"},
			"status": {"true"}, "is_manual": {"true"},
			"phone_required": {"true"}, "accept_img": {"true"},
			"instructions": {"Send money to 017XXXXXXXX then submit TrxID"},
		}, webtest.FakeImage("logo_file", "logo.png", 10, 10)).
		AssertRedirect("/reseller/gateways")
	gw, err := model.Query[models.PaymentGateway]().
		WhereEq("name", "bKash Personal").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if gw.ChargePercentX100 != 150 || !gw.PhoneRequired || !gw.AcceptImg {
		t.Fatalf("gateway parity fields wrong: %+v", gw)
	}
	if gw.Image == nil || !strings.HasPrefix(*gw.Image, "uploads/gateways/") {
		t.Fatalf("gateway logo not stored: %+v", gw.Image)
	}

	// SSP recharge through parent gateway: phone required enforced.
	client.ActingAs(&ssp).From("/reseller/my-recharge").
		Post("/reseller/my-recharge", url.Values{
			"amount_paisa": {"20000"},
			"gateway_id":   {strconv.FormatInt(gw.ID, 10)},
		}).AssertRedirectBackWithErrors("sender_phone")

	// With sender phone + receipt upload the request files pending.
	client.ActingAs(&ssp).From("/reseller/my-recharge").
		Upload("/reseller/my-recharge", url.Values{
			"amount_paisa": {"20000"},
			"gateway_id":   {strconv.FormatInt(gw.ID, 10)},
			"sender_phone": {"01712345678"},
			"manual_data":  {"TrxID: TEST99"},
		}, webtest.FakeImage("attachment", "receipt.png", 10, 10)).
		AssertRedirect("/reseller/my-recharge")
	req, err := model.Query[models.Recharge]().
		WhereEq("user_id", ssp.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if req.Status != "pending" || req.ResellerID == nil || *req.ResellerID != sp.ID {
		t.Fatalf("receipt recharge should be pending to parent: %+v", req)
	}
	if req.Attachment == nil || !strings.HasPrefix(*req.Attachment, "uploads/receipts/") {
		t.Fatalf("receipt attachment not stored: %+v", req.Attachment)
	}
	if req.ManualData == nil || !strings.Contains(*req.ManualData, "01712345678") {
		t.Fatalf("sender phone should be in manual_data: %+v", req.ManualData)
	}
}

func TestResellerWhiteLabelCompanyAndReports(t *testing.T) {
	client := tests.New(t)
	sp := client.Create(factories.User, func(u *models.User) {
		u.Role = models.RoleSP
		u.MaskingRatePaisa = 60
		u.NonMaskingRatePaisa = 35
	})
	customer := client.Create(factories.User, func(u *models.User) {
		u.Role = models.RoleCustomer
		u.ParentID = &sp.ID
		u.BalancePaisa = 5000
	})

	client.ActingAs(&sp).From("/reseller/white-label").
		Post("/reseller/white-label", url.Values{
			"company_name":      {"My SMS Brand"},
			"white_label_title": {"My Portal"},
		}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("users", db.Values{
		"id": sp.ID, "company_name": "My SMS Brand",
	})

	// Profit/loss + traffic pages render with the new props.
	client.ActingAs(&sp).Get("/reseller/profit-loss?preset=this_month").
		AssertOK().AssertInertia("ProfitLoss")
	client.ActingAs(&sp).Get("/reseller/profit-loss?preset=today&route=masking&account_id=" +
		strconv.FormatInt(customer.ID, 10)).AssertOK()
	client.ActingAs(&sp).Get("/reseller/traffic-reports?preset=today&status=delivered").
		AssertOK().AssertInertia("ResellerTraffic")
	client.ActingAs(&sp).Get("/reseller/tariffs").AssertOK().AssertInertia("ResellerTariffs")
	// Queue monitor payload carries role/scope for the action UI.
	res := client.ActingAs(&sp).Get("/reseller/queue-monitor/data").AssertOK()
	if !strings.Contains(string(res.Body), `"role":"sp"`) {
		t.Fatalf("queue data should carry actor role: %s", res.Body)
	}
}
