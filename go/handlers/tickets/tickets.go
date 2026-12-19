package tickets

import (
	"fmt"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type TicketForm struct {
	Department string `json:"department"`
	Subject    string `json:"subject"`
	Message    string `json:"message"`
	Priority   string `json:"priority"`
}

func (f *TicketForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Department, rule.Required, rule.Max(100)),
		rule.Field(&f.Subject, rule.Required, rule.Max(255)),
		rule.Field(&f.Message, rule.Required),
		rule.Field(&f.Priority, rule.Max(20)),
	)
}

type ReplyForm struct {
	Message string `json:"message"`
}

func (f *ReplyForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Message, rule.Required))
}

type StatusForm struct {
	Status string `json:"status"`
}

func (f *StatusForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Status, rule.Required, rule.Max(30)))
}

var validPriorities = map[string]bool{"low": true, "medium": true, "high": true, "urgent": true}
var validStatuses = map[string]bool{"open": true, "answered": true, "customer_reply": true, "closed": true}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	tickets, err := model.Query[models.SupportTicket]().
		WhereEq("user_id", user.ID).
		Latest().Latest("id").
		Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	// PHP stats cards: Open-Pending / Answered / Resolved-Closed.
	stats := map[string]int64{}
	for key, statuses := range map[string][]string{
		"open_pending":    {"open", "customer_reply"},
		"answered":        {"answered"},
		"resolved_closed": {"closed"},
	} {
		n, err := model.Query[models.SupportTicket]().
			WhereEq("user_id", user.ID).WhereIn("status", statuses).Count(r)
		if err != nil {
			return web.Fail(err)
		}
		stats[key] = int64(n)
	}
	return inertia.Render("Tickets", inertia.Props{
		"tickets": tickets, "stats": stats,
	})
}

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	form, err := r.Validate[TicketForm]()
	if err != nil {
		return web.Fail(err)
	}
	priority := form.Priority
	if !validPriorities[priority] {
		priority = "medium"
	}
	now := time.Now()
	// PHP numbering: SMS-<1001 + max(id)>.
	maxID, err := model.Query[models.SupportTicket]().Max[int64](r, "id")
	if err != nil {
		maxID = 0
	}
	ticket := models.SupportTicket{
		TicketNo:    fmt.Sprintf("SMS-%d", 1001+maxID),
		UserID:      user.ID,
		Department:  form.Department,
		Subject:     form.Subject,
		Message:     form.Message,
		Priority:    priority,
		Status:      "open",
		LastReplyAt: &now,
	}
	if err := model.Create(r, &ticket); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Support ticket created: "+ticket.TicketNo)
	return web.Back()
}

func Show(r *web.Request) *web.Response {
	ticket, err := visibleTicket(r)
	if err != nil {
		return web.Fail(err)
	}
	replies, err := model.Query[models.SupportTicketReply]().
		WhereEq("ticket_id", ticket.ID).Oldest().Oldest("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("TicketShow", inertia.Props{
		"ticket": ticket, "replies": replies,
	})
}

func Reply(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	ticket, err := visibleTicket(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[ReplyForm]()
	if err != nil {
		return web.Fail(err)
	}
	senderType := "customer"
	if user.IsAdmin() {
		senderType = "admin"
	}
	reply := models.SupportTicketReply{
		TicketID: ticket.ID, UserID: &user.ID,
		SenderType: senderType, SenderName: &user.Name, Message: form.Message,
	}
	if err := model.Create(r, &reply); err != nil {
		return web.Fail(err)
	}
	now := time.Now()
	ticket.LastReplyAt = &now
	if user.IsAdmin() {
		ticket.Status = "answered"
	} else {
		ticket.Status = "customer_reply"
	}
	if err := model.Save(r, &ticket); err != nil {
		return web.Fail(err)
	}
	if user.IsAdmin() {
		_ = models.NotifyTicketReplied(r, ticket.UserID, ticket.ID, ticket.TicketNo)
	}
	inertia.Flash(r, "toast", "Reply has been sent.")
	return web.Back()
}

// AdminIndex lists every ticket for admins.
func AdminIndex(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdminOnly()); err != nil {
		return web.Fail(err)
	}
	tickets, err := model.Query[models.SupportTicket]().
		With("user").Latest().Latest("id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("AdminTickets", inertia.Props{"tickets": tickets})
}

// AdminStatus changes a ticket status (admin only).
func AdminStatus(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdminOnly()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[StatusForm]()
	if err != nil {
		return web.Fail(err)
	}
	if !validStatuses[form.Status] {
		return web.Back().WithError("status", "Enter a valid status.")
	}
	ticket, err := model.FromRoute[models.SupportTicket](r, "ticket")
	if err != nil {
		return web.Fail(err)
	}
	ticket.Status = form.Status
	if err := model.Save(r, &ticket); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Ticket status has been updated.")
	return web.Back()
}

// visibleTicket: owner or admin; anyone else gets 404.
func visibleTicket(r *web.Request) (models.SupportTicket, error) {
	user := models.CurrentUser(r)
	query := model.Query[models.SupportTicket]().WhereEq("id", r.PathValue("ticket"))
	if !user.IsAdmin() {
		query = query.WhereEq("user_id", user.ID)
	}
	return query.First(r)
}
