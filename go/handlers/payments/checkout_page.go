package payments

// Customer payment checkout page (PHP users/payment gateway tabs):
// one tab per active gateway with amount / currency / charge /
// payable, instructions, and — for manual gateways — proof image +
// TrxID. Pay Now starts a live PipraPay hosted checkout when its
// credentials are wired (mock completion in test/dev); manual
// gateways file a pending recharge request for admin approval.
//
// Route needed (integrator, inside the auth group):
//   GET /payments/checkout   payments.CheckoutPage

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func CheckoutPage(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	rows, err := model.Query[models.PaymentGateway]().
		WhereEq("status", true).OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	visible := make([]models.PaymentGateway, 0, len(rows))
	for _, g := range rows {
		if g.UserID == nil || *g.UserID == user.ID || user.IsAdmin() {
			visible = append(visible, g)
		}
	}
	plans, err := model.Query[models.Plan]().WhereEq("status", true).
		Oldest("price_paisa").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("PaymentsCheckout", inertia.Props{
		"gateways":       visible,
		"plans":          plans,
		"balance_paisa":  user.BalancePaisa,
		"mock_enabled":   mockEnabled(r),
		"online_enabled": onlineEnabled(r),
	})
}
