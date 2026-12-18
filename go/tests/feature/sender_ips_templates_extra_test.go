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

func TestTemplateToggleDeleteAllAndPopup(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)

	for _, name := range []string{"A", "B"} {
		client.ActingAs(&owner).From("/templates").
			Post("/templates", url.Values{"name": {name}, "text": {"hi"}, "status": {"true"}}).
			AssertRedirectBackWithoutErrors()
	}
	client.ActingAs(&other).From("/templates").
		Post("/templates", url.Values{"name": {"Other"}, "text": {"hi"}, "status": {"true"}}).
		AssertRedirectBackWithoutErrors()

	// Popup lists only own active templates.
	client.ActingAs(&owner).Get("/templates-popup").AssertOK()

	tpl, err := model.Query[models.Template]().WhereEq("user_id", owner.ID).WhereEq("name", "A").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	path := "/templates/" + strconv.FormatInt(tpl.ID, 10) + "/toggle-status"
	client.ActingAs(&other).Post(path, nil).AssertNotFound()
	client.ActingAs(&owner).From("/templates").Post(path, nil).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("templates", db.Values{"id": tpl.ID, "status": false})

	// Delete-all removes only own templates.
	client.ActingAs(&owner).From("/templates").Post("/templates/delete-all", nil).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseCount("templates", 1)
	client.AssertDatabaseHas("templates", db.Values{"user_id": other.ID, "name": "Other"})
}

func TestSenderIPWhitelist(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)

	client.ActingAs(&owner).Get("/sender-ips").AssertOK().AssertInertia("SenderIps")
	client.ActingAs(&owner).From("/sender-ips").
		Post("/sender-ips", url.Values{"ip_address": {"103.10.20.30"}, "note": {"office"}}).
		AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("sender_ips", db.Values{
		"user_id": owner.ID, "ip_address": "103.10.20.30", "status": true,
	})

	// Invalid IP rejected, nothing stored.
	client.ActingAs(&owner).From("/sender-ips").
		Post("/sender-ips", url.Values{"ip_address": {"not-an-ip"}}).
		AssertRedirectBackWithErrors("ip_address")
	client.AssertDatabaseCount("sender_ips", 1)

	row, err := model.Query[models.SenderIP]().WhereEq("user_id", owner.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	base := "/sender-ips/" + strconv.FormatInt(row.ID, 10)
	client.ActingAs(&other).Post(base+"/toggle-status", nil).AssertNotFound()
	client.ActingAs(&other).Delete(base).AssertNotFound()

	client.ActingAs(&owner).From("/sender-ips").Post(base+"/toggle-status", nil).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("sender_ips", db.Values{"id": row.ID, "status": false})

	// Re-adding same IP reactivates instead of duplicating.
	client.ActingAs(&owner).From("/sender-ips").
		Post("/sender-ips", url.Values{"ip_address": {"103.10.20.30"}}).
		AssertRedirectBackWithoutErrors()
	client.AssertDatabaseCount("sender_ips", 1)
	client.AssertDatabaseHas("sender_ips", db.Values{"id": row.ID, "status": true})

	client.ActingAs(&owner).From("/sender-ips").Delete(base).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseCount("sender_ips", 0)

	client.Get("/sender-ips").AssertRedirect("/login")
}
