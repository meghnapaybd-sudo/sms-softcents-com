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

func TestInboxListReadAndDelete(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)

	msg := models.InboxMessage{
		UserID: &owner.ID, Sender: "8801711111111", Receiver: "8801822222222",
		Message: "Hello inbox", IsRead: false,
	}
	if err := model.Create(client.Context(), &msg); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&owner).Get("/inbox").AssertOK().AssertInertia("Inbox")
	client.ActingAs(&owner).Get("/inbox?unread=1&search=hello").AssertOK()
	base := "/inbox/" + strconv.FormatInt(msg.ID, 10)
	client.ActingAs(&other).Post(base+"/read", nil).AssertNotFound()
	client.ActingAs(&other).Delete(base).AssertNotFound()

	client.ActingAs(&owner).From("/inbox").Post(base+"/read", nil).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("inbox_messages", db.Values{"id": msg.ID, "is_read": true})

	client.ActingAs(&owner).From("/inbox").Delete(base).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseCount("inbox_messages", 0)
	client.Get("/inbox").AssertRedirect("/login")
}

func TestSupportTicketFlow(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)
	admin := client.Create(factories.User, func(u *models.User) { u.Role = models.RoleAdmin })

	client.ActingAs(&owner).From("/tickets").Post("/tickets", url.Values{
		"department": {"support"}, "subject": {"SMS not delivered"},
		"message": {"Please check"}, "priority": {"high"},
	}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("support_tickets", db.Values{
		"user_id": owner.ID, "subject": "SMS not delivered", "status": "open", "priority": "high",
	})

	ticket, err := model.Query[models.SupportTicket]().WhereEq("user_id", owner.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	base := "/tickets/" + strconv.FormatInt(ticket.ID, 10)
	client.ActingAs(&other).Get(base).AssertNotFound()
	client.ActingAs(&owner).Get(base).AssertOK().AssertInertia("TicketShow")
	client.ActingAs(&admin).Get(base).AssertOK()

	client.ActingAs(&admin).From(base).Post(base+"/reply", url.Values{"message": {"Checking now"}}).
		AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("support_tickets", db.Values{"id": ticket.ID, "status": "answered"})
	client.AssertDatabaseHas("support_ticket_replies", db.Values{
		"ticket_id": ticket.ID, "sender_type": "admin", "message": "Checking now",
	})

	client.ActingAs(&owner).From(base).Post(base+"/reply", url.Values{"message": {"Thanks"}}).
		AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("support_tickets", db.Values{"id": ticket.ID, "status": "customer_reply"})

	client.ActingAs(&owner).Get("/admin/tickets").AssertForbidden()
	client.ActingAs(&admin).Get("/admin/tickets").AssertOK().AssertInertia("AdminTickets")
	client.ActingAs(&admin).From("/admin/tickets").
		Post("/admin/tickets/"+strconv.FormatInt(ticket.ID, 10)+"/status", url.Values{"status": {"closed"}}).
		AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("support_tickets", db.Values{"id": ticket.ID, "status": "closed"})
}
