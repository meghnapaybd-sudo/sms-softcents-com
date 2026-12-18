package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/admin"
	"app/handlers/apikeys"
	"app/handlers/billing"
	"app/handlers/campaigns"
	"app/handlers/contactgroups"
	"app/handlers/contacts"
	"app/handlers/dashboard"
	"app/handlers/home"
	"app/handlers/inbox"
	"app/handlers/registrations"
	"app/handlers/reports"
	"app/handlers/reseller"
	"app/handlers/senderids"
	"app/handlers/senderips"
	"app/handlers/sendsms"
	"app/handlers/sessions"
	"app/handlers/templates"
	"app/handlers/tickets"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", home.Show).Name("home")
	route.Get("/pricing", home.Pricing).Name("pricing")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
		route.Get("/register", registrations.Create).Name("register")
		route.Post("/register", registrations.Store)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy).Name("logout")
		route.Get("/dashboard", dashboard.Show).Name("dashboard")

		route.Get("/send", sendsms.Create).Name("send.create")
		route.Post("/send", sendsms.Store).Name("send.store")

		route.Get("/contacts", contacts.Index).Name("contacts.index")
		route.Post("/contacts", contacts.Store).Name("contacts.store")
		route.Put("/contacts/{contact}", contacts.Update).Name("contacts.update")
		route.Delete("/contacts/{contact}", contacts.Destroy).Name("contacts.destroy")
		route.Post("/contact-groups", contactgroups.Store).Name("contact-groups.store")
		route.Delete("/contact-groups/{group}", contactgroups.Destroy).Name("contact-groups.destroy")

		route.Get("/campaigns", campaigns.Index).Name("campaigns.index")
		route.Get("/campaigns/{campaign}", campaigns.Show).Name("campaigns.show")
		route.Get("/reports", reports.Index).Name("reports.index")

		route.Get("/sender-ids", senderids.Index).Name("sender-ids.index")
		route.Post("/sender-ids", senderids.Store).Name("sender-ids.store")
		route.Delete("/sender-ids/{sender}", senderids.Destroy).Name("sender-ids.destroy")

		route.Get("/templates", templates.Index).Name("templates.index")
		route.Post("/templates", templates.Store).Name("templates.store")
		route.Put("/templates/{template}", templates.Update).Name("templates.update")
		route.Delete("/templates/{template}", templates.Destroy).Name("templates.destroy")
		route.Post("/templates/delete-all", templates.DestroyAll).Name("templates.destroy-all")
		route.Post("/templates/{template}/toggle-status", templates.ToggleStatus).Name("templates.toggle-status")
		route.Get("/templates-popup", templates.Popup).Name("templates.popup")

		route.Get("/sender-ips", senderips.Index).Name("sender-ips.index")
		route.Post("/sender-ips", senderips.Store).Name("sender-ips.store")
		route.Post("/sender-ips/{ip}/toggle-status", senderips.ToggleStatus).Name("sender-ips.toggle-status")
		route.Delete("/sender-ips/{ip}", senderips.Destroy).Name("sender-ips.destroy")

		route.Get("/inbox", inbox.Index).Name("inbox.index")
		route.Post("/inbox/read-all", inbox.MarkAllRead).Name("inbox.read-all")
		route.Post("/inbox/{message}/read", inbox.MarkRead).Name("inbox.read")
		route.Delete("/inbox/{message}", inbox.Destroy).Name("inbox.destroy")

		route.Get("/api-keys", apikeys.Index).Name("api-keys.index")
		route.Post("/api-keys", apikeys.Store).Name("api-keys.store")
		route.Delete("/api-keys/{key}", apikeys.Destroy).Name("api-keys.destroy")

		route.Get("/tickets", tickets.Index).Name("tickets.index")
		route.Post("/tickets", tickets.Store).Name("tickets.store")
		route.Get("/tickets/{ticket}", tickets.Show).Name("tickets.show")
		route.Post("/tickets/{ticket}/reply", tickets.Reply).Name("tickets.reply")
		route.Get("/admin/tickets", tickets.AdminIndex).Name("admin.tickets.index")
		route.Post("/admin/tickets/{ticket}/status", tickets.AdminStatus).Name("admin.tickets.status")

		route.Get("/reseller", reseller.Index).Name("reseller.index")
		route.Post("/reseller/children", reseller.Store).Name("reseller.children.store")
		route.Put("/reseller/children/{child}/rate", reseller.UpdateRate).Name("reseller.children.rate")
		route.Post("/reseller/children/{child}/recharge", reseller.Recharge).Name("reseller.children.recharge")

		route.Get("/billing", billing.Index).Name("billing.index")
		route.Post("/billing/recharge", billing.RechargeStore).Name("billing.recharge.store")
		route.Post("/billing/plans/{plan}/subscribe", billing.Subscribe).Name("billing.plans.subscribe")
		route.Get("/admin/billing", billing.AdminIndex).Name("admin.billing.index")
		route.Post("/admin/billing/recharges/{recharge}/approve", billing.ApproveRecharge).Name("admin.billing.recharges.approve")
		route.Post("/admin/billing/recharges/{recharge}/reject", billing.RejectRecharge).Name("admin.billing.recharges.reject")
		route.Post("/admin/billing/subscribes/{subscribe}/approve", billing.ApproveSubscribe).Name("admin.billing.subscribes.approve")

		route.Get("/admin", admin.Index).Name("admin.index")
		route.Post("/admin/sender-ids/{sender}/approve", admin.ApproveSender).Name("admin.sender-ids.approve")
		route.Post("/admin/sender-ids/{sender}/reject", admin.RejectSender).Name("admin.sender-ids.reject")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
