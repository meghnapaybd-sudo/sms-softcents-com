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
	"app/handlers/cms"
	"app/handlers/contactgroups"
	"app/handlers/contacts"
	"app/handlers/dashboard"
	"app/handlers/home"
	"app/handlers/importexport"
	"app/handlers/inbox"
	"app/handlers/payments"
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

	// Public CMS pages (PHP routes: about-us, blogs, contact-us,
	// term/services, services/{id}, privacy, refund, newsletter).
	route.Get("/about-us", cms.Page("about-us")).Name("about")
	route.Get("/privacy", cms.Page("privacy")).Name("privacy")
	route.Get("/refund", cms.Page("refund")).Name("refund")
	route.Get("/term/services", cms.Page("terms")).Name("terms")
	route.Get("/blogs", cms.List("blog", "Blogs")).Name("blogs.index")
	route.Get("/blogs/{slug}", cms.Show("blog", "BlogShow")).Name("blogs.show")
	route.Get("/faqs", cms.List("faq", "Faqs")).Name("faqs.index")
	route.Get("/services", cms.List("service", "Services")).Name("services.index")
	route.Get("/services/{slug}", cms.Show("service", "ServiceShow")).Name("services.show")
	route.Get("/contact-us", cms.Page("contact-us")).Name("contact")
	route.Post("/contact/store", cms.ContactStore).Name("contact.store")
	route.Post("/newsletter", cms.NewsletterStore).Name("newsletter.store")

	// Online payment webhooks (structure only, fail-closed without secret).
	route.Post("/pipra-pay/webhook", payments.Webhook("piprapay"))
	route.Post("/pipra-pay/webhook/plan", payments.Webhook("piprapay"))
	route.Post("/pipra-pay/webhook/recharge", payments.Webhook("piprapay"))
	route.Post("/ssl-commerz/payment/success", payments.Webhook("sslcommerz"))
	route.Post("/ssl-commerz/recharge/success", payments.Webhook("sslcommerz"))
	route.Post("/bkash/webhook", payments.Webhook("bkash"))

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

		route.Post("/contacts/import", importexport.ImportContacts).Name("contacts.import")
		route.Get("/contacts/export", importexport.ExportContacts).Name("contacts.export")
		route.Get("/contacts/template", importexport.TemplateFile).Name("contacts.template")
		route.Get("/reports/export", importexport.ExportReports).Name("reports.export")

		route.Post("/reseller/children/{child}/login-as", reseller.LoginAs).Name("reseller.children.login-as")
		route.Get("/return-to-admin", reseller.ReturnToAdmin).Name("return-to-admin")
		route.Post("/return-to-admin", reseller.ReturnToAdmin)
		route.Get("/reseller/white-label", reseller.WhiteLabel).Name("reseller.white-label")
		route.Post("/reseller/white-label", reseller.WhiteLabelUpdate).Name("reseller.white-label.update")
		route.Get("/reseller/profit-loss", reseller.ProfitLoss).Name("reseller.profit-loss")

		route.Get("/gateways", payments.Gateways).Name("gateways.index")
		route.Post("/gateways", payments.GatewayStore).Name("gateways.store")
		route.Delete("/gateways/{gateway}", payments.GatewayDestroy).Name("gateways.destroy")
		route.Post("/payments/checkout", payments.Checkout).Name("payments.checkout")
		route.Post("/payments/mock/complete", payments.MockComplete).Name("payments.mock.complete")

		route.Get("/admin/cms", cms.AdminIndex).Name("admin.cms.index")
		route.Post("/admin/cms", cms.AdminStore).Name("admin.cms.store")
		route.Put("/admin/cms/{item}", cms.AdminUpdate).Name("admin.cms.update")
		route.Delete("/admin/cms/{item}", cms.AdminDestroy).Name("admin.cms.destroy")

		route.Get("/admin", admin.Index).Name("admin.index")
		route.Post("/admin/sender-ids/{sender}/approve", admin.ApproveSender).Name("admin.sender-ids.approve")
		route.Post("/admin/sender-ids/{sender}/reject", admin.RejectSender).Name("admin.sender-ids.reject")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
