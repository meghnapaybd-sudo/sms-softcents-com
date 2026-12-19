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

// Full role chain: superadmin -> SP -> SSP -> customer, with balance
// transfers, forbidden creations, and panel isolation at each level.
func TestRoleChainSuperadminSpSspCustomer(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, func(u *models.User) {
		u.Role = models.RoleSuperAdmin
		u.BalancePaisa = 1000000
	})

	create := func(actor *models.User, email, role string) models.User {
		client.ActingAs(actor).From("/reseller").Post("/reseller/children", url.Values{
			"name": {"Role " + role}, "email": {email},
			"password": {"secret123"}, "role": {role},
		}).AssertRedirectBackWithoutErrors()
		child, err := model.Query[models.User]().WhereEq("email", email).First(client.Context())
		if err != nil {
			t.Fatalf("child %s not created: %v", email, err)
		}
		return child
	}
	transfer := func(actor *models.User, child models.User, amount string) {
		client.ActingAs(actor).From("/reseller").
			Post("/reseller/children/"+strconv.FormatInt(child.ID, 10)+"/recharge",
				url.Values{"amount_paisa": {amount}, "type": {"add"}}).
			AssertRedirectBackWithoutErrors()
	}

	sp := create(&admin, "chain-sp@example.com", "sp")
	if sp.Role != models.RoleSP || sp.ParentID == nil || *sp.ParentID != admin.ID {
		t.Fatalf("SP role/parent wrong: %+v", sp)
	}
	transfer(&admin, sp, "100000")

	// SP cannot create another SP; SSP cannot create another SSP.
	client.ActingAs(&sp).From("/reseller").Post("/reseller/children", url.Values{
		"name": {"Bad"}, "email": {"chain-bad-sp@example.com"},
		"password": {"secret123"}, "role": {"sp"},
	}).AssertRedirectBackWithErrors("role")

	ssp := create(&sp, "chain-ssp@example.com", "ssp")
	transfer(&sp, ssp, "40000")
	client.ActingAs(&ssp).From("/reseller").Post("/reseller/children", url.Values{
		"name": {"Bad"}, "email": {"chain-bad-ssp@example.com"},
		"password": {"secret123"}, "role": {"ssp"},
	}).AssertRedirectBackWithErrors("role")

	customer := create(&ssp, "chain-user@example.com", "customer")
	transfer(&ssp, customer, "10000")

	client.AssertDatabaseHas("users", db.Values{"id": admin.ID, "balance_paisa": 900000})
	client.AssertDatabaseHas("users", db.Values{"id": sp.ID, "balance_paisa": 60000})
	client.AssertDatabaseHas("users", db.Values{"id": ssp.ID, "balance_paisa": 30000})
	client.AssertDatabaseHas("users", db.Values{"id": customer.ID, "balance_paisa": 10000})

	// Panel isolation.
	client.ActingAs(&admin).Get("/admin").AssertOK()
	client.ActingAs(&sp).Get("/admin").AssertForbidden()
	client.ActingAs(&ssp).Get("/admin").AssertForbidden()
	client.ActingAs(&customer).Get("/admin").AssertForbidden()
	client.ActingAs(&customer).Get("/reseller").AssertForbidden()
	client.ActingAs(&sp).Get("/reseller").AssertOK()
	client.ActingAs(&ssp).Get("/reseller").AssertOK()
	client.ActingAs(&customer).Get("/dashboard").AssertOK()

	// SSP cannot move balance on someone who is not its own child.
	client.ActingAs(&ssp).From("/reseller").
		Post("/reseller/children/"+strconv.FormatInt(sp.ID, 10)+"/recharge",
			url.Values{"amount_paisa": {"100"}, "type": {"add"}}).
		AssertNotFound()
}
