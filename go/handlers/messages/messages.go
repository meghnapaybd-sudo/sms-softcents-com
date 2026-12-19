// Package messages serves the Messages page (PHP users/messages): every
// SMS this user sent, newest first, with delivery status, search and a
// status filter. The combined delivery+ledger view stays at /reports.
package messages

import (
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type filters struct {
	Search string `json:"search"`
	Status string `json:"status"`
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	f, err := r.Query[filters]()
	if err != nil {
		return web.Fail(err)
	}
	q := model.Query[models.Message]().
		WhereEq("user_id", user.ID).
		With("campaign")
	if search := strings.TrimSpace(f.Search); search != "" {
		pattern := "%" + search + "%"
		q = q.WhereGroup(func(q *model.Builder[models.Message]) *model.Builder[models.Message] {
			return q.WhereLike("recipient", pattern, false).
				OrWhereLike("body", pattern, false)
		})
	}
	if f.Status != "" {
		q = q.WhereEq("status", f.Status)
	}
	messages, err := q.Latest().Latest("id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Messages", inertia.Props{
		"messages": messages, "search": f.Search, "status": f.Status,
		"balance_paisa": user.BalancePaisa,
	})
}
