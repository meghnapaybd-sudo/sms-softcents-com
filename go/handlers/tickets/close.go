package tickets

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

// Close closes the owner's ticket (PHP POST tickets/{id}/close).
// Owner or admin (visibleTicket); anyone else gets 404. Idempotent:
// closing an already-closed ticket succeeds. The PHP CbTicketSync
// push is not replicated here (no live external call from a handler).
func Close(r *web.Request) *web.Response {
	ticket, err := visibleTicket(r)
	if err != nil {
		return web.Fail(err)
	}
	ticket.Status = "closed"
	if err := model.Save(r, &ticket); err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{
			"success": true, "message": "Ticket closed.",
			"ticket_no": ticket.TicketNo, "status": ticket.Status,
		})
	}
	inertia.Flash(r, "toast", "Ticket has been closed.")
	return web.Back()
}
