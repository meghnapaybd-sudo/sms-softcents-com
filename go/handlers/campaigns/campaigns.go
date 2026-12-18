package campaigns

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	campaigns, err := model.Query[models.Campaign]().
		WhereEq("user_id", user.ID).
		Latest().Latest("id").
		Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Campaigns", inertia.Props{"campaigns": campaigns})
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	campaign, err := model.Query[models.Campaign]().
		WhereEq("id", r.PathValue("campaign")).
		WhereEq("user_id", user.ID).
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	messages, err := model.Query[models.Message]().
		WhereEq("campaign_id", campaign.ID).
		OrderBy("id").
		Paginate(r, r.Page(50))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("CampaignShow", inertia.Props{
		"campaign": campaign,
		"messages": messages,
	})
}
