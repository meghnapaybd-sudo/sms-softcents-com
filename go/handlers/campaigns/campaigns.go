package campaigns

import (
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type campaignFilters struct {
	Search string `json:"search"`
	Status string `json:"status"`
	Source string `json:"source"`
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	filters, err := r.Query[campaignFilters]()
	if err != nil {
		return web.Fail(err)
	}
	q := model.Query[models.Campaign]().WhereEq("user_id", user.ID)
	if s := strings.TrimSpace(filters.Search); s != "" {
		pattern := "%" + s + "%"
		q = q.WhereGroup(func(q *model.Builder[models.Campaign]) *model.Builder[models.Campaign] {
			return q.WhereLike("body", pattern, false).
				OrWhereLike("sender_label", pattern, false).
				OrWhereLike("name", pattern, false)
		})
	}
	if filters.Status != "" {
		q = q.WhereEq("status", filters.Status)
	}
	if filters.Source != "" {
		q = q.WhereEq("source", filters.Source)
	}
	campaigns, err := q.Latest().Latest("id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	lists, err := OwnLists(r, user)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Campaigns", inertia.Props{
		"campaigns": campaigns, "search": filters.Search,
		"status": filters.Status, "source": filters.Source,
		"recipient_lists": lists,
	})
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

func ownCampaign(r *web.Request) (models.Campaign, error) {
	user := models.CurrentUser(r)
	return model.Query[models.Campaign]().
		WhereEq("id", r.PathValue("campaign")).
		WhereEq("user_id", user.ID).
		First(r)
}

// Destroy deletes an own campaign and its messages (PHP campaign delete).
func Destroy(r *web.Request) *web.Response {
	campaign, err := ownCampaign(r)
	if err != nil {
		return web.Fail(err)
	}
	if _, err := model.Query[models.Message]().WhereEq("campaign_id", campaign.ID).Delete(r); err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &campaign); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Campaign has been deleted.")
	return web.RedirectRoute("campaigns.index")
}

// Cancel cancels queued messages of an own campaign (scheduled/queued).
func Cancel(r *web.Request) *web.Response {
	campaign, err := ownCampaign(r)
	if err != nil {
		return web.Fail(err)
	}
	if _, err := model.Query[models.Message]().
		WhereEq("campaign_id", campaign.ID).WhereEq("status", "queued").
		Update(r, db.Values{"status": "cancelled"}); err != nil {
		return web.Fail(err)
	}
	campaign.Status = "cancelled"
	if err := model.Save(r, &campaign); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Campaign has been cancelled.")
	return web.Back()
}
