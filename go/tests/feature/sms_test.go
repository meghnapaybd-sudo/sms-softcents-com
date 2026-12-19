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

// All sends in these tests go through the mock gateway: no network, no real
// SMS, and balance moves only inside the test database.

func TestCustomerCanSendMockSMSAndBalanceIsCharged(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.BalancePaisa = 10000 }) // ৳100

	client.ActingAs(&user).
		From("/send").
		Post("/send", url.Values{
			"recipients": {"01712345678, 01912345678"},
			"body":       {"আসসালামু আলাইকুম"}, // Bangla: 1 UCS-2 segment
		}).
		AssertRedirect("/reports")

	// 2 recipients × 1 segment × 35 paisa non-masking = 70 paisa.
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "balance_paisa": 9930})
	client.AssertDatabaseHas("campaigns", db.Values{
		"user_id": user.ID, "recipient_count": 2, "segments": 1,
		"encoding": "ucs2", "total_cost_paisa": 70, "status": "completed",
	})
	client.AssertDatabaseCount("messages", 2)
	client.AssertDatabaseHas("transactions", db.Values{
		"user_id": user.ID, "type": "sms_debit",
		"amount_paisa": -70, "balance_after_paisa": 9930,
	})
}

func TestSendIsRejectedWhenBalanceIsTooLow(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.BalancePaisa = 10 })

	client.ActingAs(&user).
		From("/send").
		Post("/send", url.Values{
			"recipients": {"01712345678"},
			"body":       {"Hello"},
		}).
		AssertRedirectBackWithErrors("body")

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "balance_paisa": 10})
	client.AssertDatabaseCount("campaigns", 0)
	client.AssertDatabaseCount("messages", 0)
}

func TestSendRejectsInvalidNumbers(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.BalancePaisa = 10000 })

	client.ActingAs(&user).
		From("/send").
		Post("/send", url.Values{
			"recipients": {"01712345678, 12345"},
			"body":       {"Hello"},
		}).
		AssertRedirectBackWithErrors("recipients")

	client.AssertDatabaseCount("messages", 0)
}

func TestGuestsCannotSeeDashboard(t *testing.T) {
	client := tests.New(t)

	client.Get("/dashboard").AssertRedirect("/login")
	client.Get("/admin").AssertRedirect("/login")
}

func TestOnlyAdminsSeeTheAdminOverview(t *testing.T) {
	client := tests.New(t)
	customer := client.Create(factories.User)
	admin := client.Create(factories.User, func(u *models.User) { u.Role = models.RoleAdmin })

	client.ActingAs(&customer).Get("/admin").AssertForbidden()
	client.ActingAs(&admin).Get("/admin").AssertOK().AssertInertia("Admin")
}

func TestRegisterCreatesACustomerAccount(t *testing.T) {
	client := tests.New(t)

	client.From("/register").Post("/register", url.Values{
		"name":                  {"Sophia"},
		"email":                 {"sophia@example.com"},
		"phone":                 {"01712345678"},
		"password":              {"secret-password"},
		"password_confirmation": {"secret-password"},
		"terms":                 {"true"},
	}).AssertRedirect("/dashboard")

	client.AssertDatabaseHas("users", db.Values{
		"email": "sophia@example.com", "phone": "8801712345678", "role": "customer",
	})
}

func TestContactsAreScopedToTheirOwner(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)

	client.ActingAs(&owner).
		From("/contacts").
		Post("/contacts", url.Values{"name": {"Rahim"}, "phone": {"01712345678"}}).
		AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("contacts", db.Values{"user_id": owner.ID, "phone": "8801712345678"})

	contact, err := model.Query[models.Contact]().WhereEq("user_id", owner.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Another customer cannot delete it; it does not exist for them.
	client.ActingAs(&other).
		Delete("/contacts/" + strconv.FormatInt(contact.ID, 10)).
		AssertNotFound()
	client.AssertDatabaseCount("contacts", 1)
}

// Regression (2026-12-19 live): quick-SMS with no sender selected used
// to send with the literal label "Non-Masking", which live providers
// reject ("Invalid Sender ID"). It must default to the user's first
// approved Sender ID and charge that sender's rate.
func TestQuickSMSDefaultsToFirstApprovedSender(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.BalancePaisa = 10000 })
	sender := models.SenderID{UserID: user.ID, Name: "8809617510202", Masking: false, Status: "approved"}
	if err := model.Create(client.Context(), &sender); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).
		From("/quick-sms").
		Post("/quick-sms", url.Values{
			"recipients":    {"01712345678"},
			"body":          {"Hello"},
			"schedule_type": {"now"},
		}).
		AssertRedirect("/messages")

	client.AssertDatabaseHas("campaigns", db.Values{
		"user_id": user.ID, "sender_label": "8809617510202", "status": "completed",
	})
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "balance_paisa": 10000 - 35})
}
