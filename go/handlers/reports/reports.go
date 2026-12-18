package reports

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Index is the delivery report plus the balance ledger, each paginated.
func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	messages, err := model.Query[models.Message]().
		WhereEq("user_id", user.ID).
		Latest().Latest("id").
		Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	transactions, err := model.Query[models.Transaction]().
		WhereEq("user_id", user.ID).
		Latest().Latest("id").
		Paginate(r, r.PageNamed("transactions", 20))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Reports", inertia.Props{
		"messages":      messages,
		"transactions":  transactions,
		"balance_paisa": user.BalancePaisa,
	})
}
