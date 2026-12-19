package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// Separate user-panel pages (Quick/Group/Bulk SMS, Create Campaign,
// Contacts Book, My Tariff, Messages). All sends go through the mock
// gateway: no real SMS, balance moves only in the test database.

func TestUserPanelPagesRender(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.BalancePaisa = 10000 })

	pages := map[string]string{
		"/quick-sms":        "QuickSms",
		"/group-sms":        "GroupSms",
		"/bulk-sms":         "BulkSms",
		"/campaigns/create": "CampaignCreate",
		"/contact-groups":   "ManageGroups",
		"/contacts/create":  "CreateContacts",
		"/bulk-contacts":    "BulkContacts",
		"/contacts/manage":  "ManageContacts",
		"/my-tariff":        "MyTariff",
		"/messages":         "Messages",
	}
	for path, component := range pages {
		client.ActingAs(&user).Get(path).AssertOK().AssertInertia(component)
	}
	client.Get("/quick-sms").AssertRedirect("/login")
}

func TestQuickSmsPageSendsMockAndDebits(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.BalancePaisa = 10000 })

	client.ActingAs(&user).
		From("/quick-sms").
		Post("/quick-sms", url.Values{
			"recipients": {"01712345678"},
			"body":       {"Hello"},
		}).
		AssertRedirect("/messages")

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "balance_paisa": 9965})
	client.AssertDatabaseHas("campaigns", db.Values{
		"user_id": user.ID, "source": "web", "recipient_count": 1, "status": "completed",
	})
	client.AssertDatabaseCount("messages", 1)
}

func TestGroupSmsSendsToGroupContactsOnly(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.BalancePaisa = 10000 })
	other := client.Create(factories.User, func(u *models.User) { u.BalancePaisa = 10000 })

	group := models.ContactGroup{UserID: user.ID, Name: "Customers"}
	if err := model.Create(client.Context(), &group); err != nil {
		t.Fatal(err)
	}
	for _, phone := range []string{"8801712345678", "8801912345678"} {
		contact := models.Contact{UserID: user.ID, Name: "C", Phone: phone}
		if err := model.Create(client.Context(), &contact); err != nil {
			t.Fatal(err)
		}
		if err := model.Attach(client.Context(), &group, contact); err != nil {
			t.Fatal(err)
		}
	}

	client.ActingAs(&user).
		From("/group-sms").
		Post("/group-sms", url.Values{
			"group_id": {strconv.FormatInt(group.ID, 10)},
			"body":     {"Hello group"},
		}).
		AssertRedirect("/campaigns")
	client.AssertDatabaseHas("campaigns", db.Values{
		"user_id": user.ID, "source": "group", "recipient_count": 2,
	})
	client.AssertDatabaseCount("messages", 2)

	// Another user cannot send to this group.
	client.ActingAs(&other).
		From("/group-sms").
		Post("/group-sms", url.Values{
			"group_id": {strconv.FormatInt(group.ID, 10)},
			"body":     {"Hello group"},
		}).
		AssertRedirectBackWithErrors("group_id")
	client.AssertDatabaseCount("messages", 2)
}

func TestBulkSmsReadsNumbersFromUploadedFile(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.BalancePaisa = 10000 })

	client.ActingAs(&user).
		From("/bulk-sms").
		Upload("/bulk-sms", url.Values{
			"recipients": {"01712345678"},
			"body":       {"Bulk hello"},
		}, webtest.File{
			Field:   "file",
			Name:    "numbers.csv",
			Content: []byte("Number,Name\n01912345678,Karim\n01812345678,Rahim\n01712345678,Dup\n"),
		}).
		AssertRedirect("/campaigns")

	// Textarea number + 2 file numbers, duplicate removed.
	client.AssertDatabaseHas("campaigns", db.Values{
		"user_id": user.ID, "source": "file", "recipient_count": 3,
	})
	client.AssertDatabaseCount("messages", 3)
}

func TestBulkSmsScheduleQueuesMessages(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.BalancePaisa = 10000 })

	client.ActingAs(&user).
		From("/bulk-sms").
		Post("/bulk-sms", url.Values{
			"recipients":    {"01712345678"},
			"body":          {"Later"},
			"schedule_type": {"schedule"},
			"scheduled_at":  {"2030-01-02T03:04"},
		}).
		AssertRedirect("/campaigns")

	client.AssertDatabaseHas("campaigns", db.Values{
		"user_id": user.ID, "source": "file", "status": "queued",
	})
	client.AssertDatabaseHas("messages", db.Values{"user_id": user.ID, "status": "queued"})
}

func TestCreateCampaignPageCreatesAndSends(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.BalancePaisa = 10000 })

	client.ActingAs(&user).
		From("/campaigns/create").
		Post("/campaigns", url.Values{
			"name":       {"Eid Offer"},
			"recipients": {"01712345678, 01912345678"},
			"body":       {"Offer!"},
		}).
		AssertRedirect("/campaigns")

	client.AssertDatabaseHas("campaigns", db.Values{
		"user_id": user.ID, "source": "campaign", "recipient_count": 2, "status": "completed",
	})
	client.AssertDatabaseCount("messages", 2)

	// No group and no numbers is a validation error, nothing sent.
	client.ActingAs(&user).
		From("/campaigns/create").
		Post("/campaigns", url.Values{"name": {"Empty"}, "body": {"Hi"}}).
		AssertRedirectBackWithErrors("recipients")
	client.AssertDatabaseCount("messages", 2)
}

func TestContactsBookPagesFlow(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).
		From("/contact-groups").
		Post("/contact-groups", url.Values{"name": {"VIP"}}).
		AssertRedirectBackWithoutErrors()
	group, err := model.Query[models.ContactGroup]().WhereEq("user_id", user.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).
		From("/contacts/create").
		Post("/contacts/create", url.Values{
			"name":     {"Rahim"},
			"phone":    {"01712345678"},
			"group_id": {strconv.FormatInt(group.ID, 10)},
		}).
		AssertRedirect("/contacts/manage")
	contact, err := model.Query[models.Contact]().WhereEq("user_id", user.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if contact.Phone != "8801712345678" {
		t.Fatalf("phone not normalized: %s", contact.Phone)
	}

	// Edit page renders and update moves the contact out of the group.
	editPath := "/contacts/" + strconv.FormatInt(contact.ID, 10) + "/edit"
	client.ActingAs(&user).Get(editPath).AssertOK().AssertInertia("EditContact")
	client.ActingAs(&user).
		From(editPath).
		Put(editPath, url.Values{"name": {"Rahim Uddin"}, "phone": {"01912345678"}}).
		AssertRedirect("/contacts/manage")
	client.AssertDatabaseHas("contacts", db.Values{
		"id": contact.ID, "name": "Rahim Uddin", "phone": "8801912345678",
	})
	members, err := model.Query[models.Contact]().
		WhereRelationEq("groups", "id", group.ID).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(members) != 0 {
		t.Fatalf("contact should have left the group, %d members remain", len(members))
	}
}

func TestMyTariffAndMessagesPagesShowOwnData(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) {
		u.BalancePaisa = 5000
		u.MaskingRatePaisa = 55
		u.NonMaskingRatePaisa = 30
	})

	client.ActingAs(&user).
		From("/quick-sms").
		Post("/quick-sms", url.Values{"recipients": {"01712345678"}, "body": {"Hello"}}).
		AssertRedirect("/messages")
	// Own non-masking rate 30 paisa applies, not the 35 default.
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "balance_paisa": 4970})

	client.ActingAs(&user).Get("/my-tariff").AssertOK().AssertInertia("MyTariff")
	client.ActingAs(&user).Get("/messages?status=sent").AssertOK().AssertInertia("Messages")
	client.ActingAs(&user).Get("/messages?search=8801712345678").AssertOK().AssertInertia("Messages")
}
