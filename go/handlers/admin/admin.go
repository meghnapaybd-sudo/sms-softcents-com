package admin

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Index is the admin overview: platform totals, customers, and sender ID
// requests waiting for approval. Every handler here checks the admin ability.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdminOnly()); err != nil {
		return web.Fail(err)
	}

	users, err := model.Query[models.User]().
		Latest().Latest("id").
		Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	pendingSenders, err := model.Query[models.SenderID]().
		WhereEq("status", "pending").
		With("user").
		Latest().Latest("id").
		Paginate(r, r.PageNamed("senders", 20))
	if err != nil {
		return web.Fail(err)
	}

	customers, err := model.Query[models.User]().WhereEq("role", models.RoleCustomer).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	messages, err := model.Query[models.Message]().Count(r)
	if err != nil {
		return web.Fail(err)
	}
	revenuePaisa, err := model.Query[models.Campaign]().Sum[int64](r, "total_cost_paisa")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin", inertia.Props{
		"users":           users,
		"pending_senders": pendingSenders,
		"stats": map[string]int64{
			"customers":     int64(customers),
			"messages":      int64(messages),
			"revenue_paisa": revenuePaisa,
		},
	})
}

func ApproveSender(r *web.Request) *web.Response {
	return decideSender(r, "approved")
}

func RejectSender(r *web.Request) *web.Response {
	return decideSender(r, "rejected")
}

func decideSender(r *web.Request, status string) *web.Response {
	if err := auth.Authorize(r, models.AdminOnly()); err != nil {
		return web.Fail(err)
	}

	sender, err := model.FromRoute[models.SenderID](r, "sender")
	if err != nil {
		return web.Fail(err)
	}
	sender.Status = status
	if err := model.Save(r, &sender); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Sender ID "+status+" করা হয়েছে।")
	return web.Back()
}
