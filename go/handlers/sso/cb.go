package sso

import (
	"crypto/subtle"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

// CB ticket sync + client lookup (PHP /cb-ticket-webhook, /cb-client-lookup).
// Bearer token = CB_TICKETS_API_TOKEN (services CBSSOToken fallback chain);
// empty token fails closed. Values are never logged.

func cbAuthorized(r *web.Request) bool {
	expected := strings.TrimSpace(services.From(r).CBSSOToken)
	got := strings.TrimSpace(r.BearerToken())
	return expected != "" && subtle.ConstantTimeCompare([]byte(expected), []byte(got)) == 1
}

type cbTicketForm struct {
	CbTicketNo string `json:"cb_ticket_no"`
	Action     string `json:"action"`
	Message    string `json:"message"`
	AgentName  string `json:"agent_name"`
	Status     string `json:"status"`
	Priority   string `json:"priority"`
}

func CbTicketWebhook(r *web.Request) *web.Response {
	if !cbAuthorized(r) {
		return web.JSON(map[string]any{"ok": false, "message": "Unauthorized"}).WithStatus(http.StatusUnauthorized)
	}
	form, err := r.Validate[cbTicketForm]()
	if err != nil {
		return web.Fail(err)
	}
	cbNo := strings.TrimSpace(form.CbTicketNo)
	if cbNo == "" {
		return web.JSON(map[string]any{"ok": false, "message": "Missing cb_ticket_no"}).WithStatus(http.StatusUnprocessableEntity)
	}
	ticket, err := model.Query[models.SupportTicket]().WhereEq("cb_ticket_no", cbNo).First(r)
	if err != nil {
		return web.JSON(map[string]any{"ok": false, "message": "Ticket not found"}).WithStatus(http.StatusNotFound)
	}
	action := form.Action
	if action == "" {
		action = "reply"
	}
	now := time.Now()
	switch action {
	case "reply":
		if msg := strings.TrimSpace(form.Message); msg != "" {
			agent := strings.TrimSpace(form.AgentName)
			if agent == "" {
				agent = "Support Agent"
			}
			reply := models.SupportTicketReply{TicketID: ticket.ID, SenderType: "agent", SenderName: &agent, Message: msg}
			if err := model.Create(r, &reply); err != nil {
				return web.Fail(err)
			}
			ticket.Status = "answered"
			ticket.LastReplyAt = &now
			if err := model.Save(r, &ticket); err != nil {
				return web.Fail(err)
			}
			_ = models.NotifyTicketReplied(r, ticket.UserID, ticket.ID, ticket.TicketNo)
		}
	case "status":
		statusMap := map[string]string{"open": "open", "in_progress": "in_progress", "pending": "open", "resolved": "resolved", "closed": "closed"}
		if mapped, ok := statusMap[form.Status]; ok {
			ticket.Status = mapped
		}
		if form.Priority != "" {
			ticket.Priority = strings.ToLower(form.Priority)
		}
		if err := model.Save(r, &ticket); err != nil {
			return web.Fail(err)
		}
	}
	return web.JSON(map[string]any{"ok": true, "sms_ticket": ticket.TicketNo})
}

type cbLookupQuery struct {
	Phone string `json:"phone"`
	Email string `json:"email"`
}

func CbClientLookup(r *web.Request) *web.Response {
	if !cbAuthorized(r) {
		return web.JSON(map[string]any{"ok": false, "message": "Unauthorized"}).WithStatus(http.StatusUnauthorized)
	}
	q, err := r.Query[cbLookupQuery]()
	if err != nil {
		return web.Fail(err)
	}
	digits := ""
	for _, c := range q.Phone {
		if c >= '0' && c <= '9' {
			digits += string(c)
		}
	}
	if len(digits) > 10 {
		digits = digits[len(digits)-10:]
	}
	email := strings.ToLower(strings.TrimSpace(q.Email))
	if len(digits) < 10 && email == "" {
		return web.JSON(map[string]any{"ok": true, "found": false})
	}
	users, err := model.Query[models.User]().Get(r)
	if err != nil {
		return web.Fail(err)
	}
	var found *models.User
	for i := range users {
		u := &users[i]
		phoneDigits := ""
		if u.Phone != nil {
			for _, c := range *u.Phone {
				if c >= '0' && c <= '9' {
					phoneDigits += string(c)
				}
			}
		}
		if len(phoneDigits) > 10 {
			phoneDigits = phoneDigits[len(phoneDigits)-10:]
		}
		if (len(digits) == 10 && phoneDigits == digits) || (email != "" && strings.EqualFold(u.Email, email)) {
			found = u
			break
		}
	}
	if found == nil {
		return web.JSON(map[string]any{"ok": true, "found": false})
	}
	senders, _ := model.Query[models.SenderID]().WhereEq("user_id", found.ID).Get(r)
	senderNames := make([]string, 0, len(senders))
	for _, s := range senders {
		senderNames = append(senderNames, s.Name)
	}
	tickets, _ := model.Query[models.SupportTicket]().WhereEq("user_id", found.ID).Get(r)
	recent := make([]map[string]any, 0)
	for i := len(tickets) - 1; i >= 0 && len(recent) < 5; i-- {
		recent = append(recent, map[string]any{"ticket_no": tickets[i].TicketNo, "subject": tickets[i].Subject, "status": tickets[i].Status})
	}
	company := ""
	if found.CompanyName != nil {
		company = *found.CompanyName
	}
	phone := ""
	if found.Phone != nil {
		phone = *found.Phone
	}
	return web.JSON(map[string]any{"ok": true, "found": true, "client": map[string]any{
		"id": found.ID, "name": found.Name, "company": company, "email": found.Email,
		"phone": phone, "role": found.Role, "balance_paisa": found.BalancePaisa,
		"sender_ids": senderNames, "recent_tickets": recent,
		"admin_url": "https://sms.softcents.com/admin/users",
	}})
}
