package dashboard

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	campaigns, err := model.Query[models.Campaign]().
		WhereEq("user_id", user.ID).
		Latest().Latest("id").
		Paginate(r, r.Page(5))
	if err != nil {
		return web.Fail(err)
	}

	messagesSent, err := model.Query[models.Message]().WhereEq("user_id", user.ID).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	delivered, err := model.Query[models.Message]().
		WhereEq("user_id", user.ID).WhereEq("status", "delivered").Count(r)
	if err != nil {
		return web.Fail(err)
	}
	contacts, err := model.Query[models.Contact]().WhereEq("user_id", user.ID).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Dashboard", inertia.Props{
		"balance_paisa": user.BalancePaisa,
		"campaigns":     campaigns,
		"stats": map[string]int64{
			"messages_sent": int64(messagesSent),
			"delivered":     int64(delivered),
			"contacts":      int64(contacts),
		},
	})
}
