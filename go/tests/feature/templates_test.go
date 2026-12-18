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

func TestCustomerCanManageOwnTemplates(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)

	client.ActingAs(&owner).Get("/templates").AssertOK().AssertInertia("Templates")

	client.ActingAs(&owner).
		From("/templates").
		Post("/templates", url.Values{
			"name":   {"Eid Offer"},
			"text":   {"Eid Mubarak! Special offer for you."},
			"status": {"true"},
		}).
		AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("templates", db.Values{
		"user_id": owner.ID, "name": "Eid Offer", "status": true,
	})

	template, err := model.Query[models.Template]().WhereEq("user_id", owner.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	path := "/templates/" + strconv.FormatInt(template.ID, 10)

	// Search matches name/text case-insensitively on every database.
	client.ActingAs(&owner).Get("/templates?search=eid").AssertOK().AssertInertia("Templates")
	client.ActingAs(&owner).Get("/templates?search=nomatch").AssertOK()

	// Another customer cannot update or delete it; it does not exist for them.
	client.ActingAs(&other).
		From("/templates").
		Put(path, url.Values{"name": {"Hacked"}, "text": {"x"}, "status": {"true"}}).
		AssertNotFound()
	client.ActingAs(&other).Delete(path).AssertNotFound()
	client.AssertDatabaseHas("templates", db.Values{"id": template.ID, "name": "Eid Offer"})

	// Owner updates, then deletes.
	client.ActingAs(&owner).
		From("/templates").
		Put(path, url.Values{"name": {"Eid Offer 2"}, "text": {"Updated"}, "status": {"false"}}).
		AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("templates", db.Values{
		"id": template.ID, "name": "Eid Offer 2", "text": "Updated", "status": false,
	})

	client.ActingAs(&owner).From("/templates").Delete(path).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseCount("templates", 0)
}

func TestTemplateValidationMatchesPhpRules(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).
		From("/templates").
		Post("/templates", url.Values{"name": {""}, "text": {""}}).
		AssertRedirectBackWithErrors("name", "text")
	client.AssertDatabaseCount("templates", 0)
}

func TestGuestsCannotSeeTemplates(t *testing.T) {
	client := tests.New(t)

	client.Get("/templates").AssertRedirect("/login")
}
