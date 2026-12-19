// Package tariff serves the panel's "My Tariff & Rates" page: the signed-in
// user's own masking/non-masking per-segment rates, current plan and
// balance (the PHP sidebar item pointed at the plans page; this is the
// in-panel equivalent, not the public /pricing page).
package tariff

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/sendsms"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	rates := sendsms.UserRates(r, user)

	var plan *models.Plan
	if user.PlanID != nil {
		if p, err := model.Query[models.Plan]().WhereEq("id", *user.PlanID).First(r); err == nil {
			plan = &p
		}
	}
	// Latest approved subscription is the plan actually in force when the
	// user row has no plan_id snapshot.
	var subscription *models.PlanSubscribe
	if sub, err := model.Query[models.PlanSubscribe]().
		WhereEq("user_id", user.ID).
		WhereEq("status", "approved").
		With("plan").
		Latest().Latest("id").
		First(r); err == nil {
		subscription = &sub
		if plan == nil {
			plan = sub.Plan
		}
	}

	senderCount, err := model.Query[models.SenderID]().
		WhereEq("user_id", user.ID).WhereEq("status", "approved").Count(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("MyTariff", inertia.Props{
		"rates":           rates,
		"own_masking":     user.MaskingRatePaisa > 0,
		"own_non_masking": user.NonMaskingRatePaisa > 0,
		"balance_paisa":   user.BalancePaisa,
		"plan":            plan,
		"subscription":    subscription,
		"will_expire":     user.WillExpire,
		"sender_count":    senderCount,
		"role":            user.Role,
	})
}
