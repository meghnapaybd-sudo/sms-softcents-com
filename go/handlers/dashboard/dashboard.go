package dashboard

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Show renders the role's PHP-parity dashboard (admin / SP / SSP /
// customer), defaulting to the Today filter exactly like the PHP
// index() actions. The filter bar and chart year dropdowns then refresh
// through the JSON endpoints in statistics.go.
func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	data, err := dashboardData(r, user, statsFilters{Filter: "today"})
	if err != nil {
		return web.Fail(err)
	}

	// Legacy props kept for compatibility (own recent campaigns).
	campaigns, err := model.Query[models.Campaign]().
		WhereEq("user_id", user.ID).
		Latest().Latest("id").
		Paginate(r, r.Page(5))
	if err != nil {
		return web.Fail(err)
	}

	stats, _ := data["stats"].(map[string]int64)
	legacy := map[string]int64{}
	for k, v := range stats {
		legacy[k] = v
	}
	legacy["messages_sent"] = stats["total_sms"]
	legacy["delivered"] = stats["success_sms"]

	return inertia.Render("Dashboard", inertia.Props{
		"dashboard":     data,
		"balance_paisa": user.BalancePaisa,
		"campaigns":     campaigns,
		"stats":         legacy,
	})
}
