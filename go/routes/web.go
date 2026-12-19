package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/admin"
	"app/handlers/adminpanel"
	"app/handlers/api"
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
	"app/handlers/legacy"
	"app/handlers/mailsettings"
	"app/handlers/messages"
	"app/handlers/notifications"
	"app/handlers/passwords"
	"app/handlers/payments"
	"app/handlers/permissions"
	"app/handlers/profile"
	"app/handlers/queuemonitor"
	"app/handlers/registrations"
	"app/handlers/reports"
	"app/handlers/reseller"
	"app/handlers/senderids"
	"app/handlers/senderips"
	"app/handlers/sendsms"
	"app/handlers/sessions"
	"app/handlers/settings"
	"app/handlers/sso"
	"app/handlers/tariff"
	"app/handlers/templates"
	"app/handlers/tickets"
	"app/models"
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

	// Online payment webhooks. PipraPay confirms with the provider
	// before crediting; other drivers fail closed without a secret.
	route.Post("/pipra-pay/webhook", payments.PipraPayWebhook).Without(middleware.ValidateCSRFToken{})
	route.Post("/pipra-pay/webhook/plan", payments.PipraPayWebhook).Without(middleware.ValidateCSRFToken{})
	route.Post("/pipra-pay/webhook/recharge", payments.PipraPayWebhook).Without(middleware.ValidateCSRFToken{})
	route.Post("/ssl-commerz/payment/success", payments.Webhook("sslcommerz")).Without(middleware.ValidateCSRFToken{})
	route.Post("/ssl-commerz/recharge/success", payments.Webhook("sslcommerz")).Without(middleware.ValidateCSRFToken{})
	route.Post("/bkash/webhook", payments.Webhook("bkash")).Without(middleware.ValidateCSRFToken{})

	// Signed 1-click admin SSO from cb.softcents.com (PHP /cb-admin-sso).
	// Guest route: the HMAC signature is the credential; fail-closed
	// when CB_SSO_TOKEN/CB_TICKETS_API_TOKEN is not configured.
	route.Get("/cb-admin-sso", sso.AdminSSO).Name("cb-admin-sso")
	route.Post("/cb-ticket-webhook", sso.CbTicketWebhook).Name("cb-ticket-webhook")
	route.Get("/cb-client-lookup", sso.CbClientLookup).Name("cb-client-lookup")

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
		route.Delete("/campaigns/{campaign}", campaigns.Destroy).Name("campaigns.destroy")
		route.Post("/campaigns/{campaign}/cancel", campaigns.Cancel).Name("campaigns.cancel")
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
		route.Get("/users/developer-options", apikeys.DeveloperOptions).Name("developer-options")
		route.Post("/users/developer-options/regenerate-secret", apikeys.RegenerateSecret).Name("developer-options.regenerate")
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
		route.Post("/billing/recharges/filter", billing.RechargesFilter).Name("billing.recharges.filter")
		route.Get("/billing/recharges/{recharge}", billing.RechargeShow).Name("billing.recharges.show")
		route.Get("/billing/recharges/{recharge}/print", billing.RechargePrint).Name("billing.recharges.print")
		route.Post("/billing/subscribers/filter", billing.SubscribersFilter).Name("billing.subscribers.filter")
		route.Get("/billing/subscribers/{subscribe}", billing.SubscriberShow).Name("billing.subscribers.show")
		route.Get("/billing/subscribers/{subscribe}/print", billing.SubscriberPrint).Name("billing.subscribers.print")
		route.Post("/admin/billing/recharges/filter", billing.AdminRechargesFilter).
			Middleware(permissions.Admin(models.PermUsersRead)).Name("admin.billing.recharges.filter")
		route.Get("/admin/billing/recharges/{recharge}", billing.AdminRechargeShow).
			Middleware(permissions.Admin(models.PermUsersRead)).Name("admin.billing.recharges.show")
		route.Get("/admin/billing/recharges/{recharge}/print", billing.AdminRechargePrint).
			Middleware(permissions.Admin(models.PermUsersRead)).Name("admin.billing.recharges.print")
		route.Post("/admin/billing/subscribers/filter", billing.AdminSubscribersFilter).
			Middleware(permissions.Admin(models.PermUsersRead)).Name("admin.billing.subscribers.filter")
		route.Get("/admin/billing/subscribers/{subscribe}", billing.AdminSubscriberShow).
			Middleware(permissions.Admin(models.PermUsersRead)).Name("admin.billing.subscribers.show")
		route.Get("/admin/billing/subscribers/{subscribe}/print", billing.AdminSubscriberPrint).
			Middleware(permissions.Admin(models.PermUsersRead)).Name("admin.billing.subscribers.print")
		route.Post("/admin/users/filter", adminpanel.UsersFilter).
			Middleware(permissions.Admin(models.PermUsersRead)).Name("admin.users.filter")
		route.Post("/admin/users/delete-all", adminpanel.UserDeleteAll).
			Middleware(permissions.Admin(models.PermUsersDelete)).Name("admin.users.delete-all")
		route.Delete("/admin/users/{user}", adminpanel.UserDestroy).
			Middleware(permissions.Admin(models.PermUsersDelete)).Name("admin.users.destroy")
		route.Post("/admin/users/recharge", adminpanel.UserRecharge).
			Middleware(permissions.Admin(models.PermUsersUpdate)).Name("admin.users.recharge")
		route.Post("/admin/users/{user}/recharge", adminpanel.UserRecharge).
			Middleware(permissions.Admin(models.PermUsersUpdate)).Name("admin.users.recharge.user")
		route.Post("/admin/users/assign-plan", adminpanel.UserAssignPlan).
			Middleware(permissions.Admin(models.PermUsersUpdate)).Name("admin.users.assign-plan")
		route.Post("/admin/users/{user}/assign-plan", adminpanel.UserAssignPlan).
			Middleware(permissions.Admin(models.PermUsersUpdate)).Name("admin.users.assign-plan.user")
		route.Post("/admin/tariffs/bulk-update", adminpanel.TariffsBulkUpdate).
			Middleware(permissions.Admin(models.PermUsersUpdate)).Name("admin.tariffs.bulk-update")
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
		route.Post("/admin/users/{child}/login-as", reseller.LoginAs).Name("admin.users.login-as")
		route.Get("/return-to-admin", reseller.ReturnToAdmin).Name("return-to-admin")
		route.Post("/return-to-admin", reseller.ReturnToAdmin)
		route.Get("/reseller/white-label", reseller.WhiteLabel).Name("reseller.white-label")
		route.Post("/reseller/white-label", reseller.WhiteLabelUpdate).Name("reseller.white-label.update")
		route.Get("/reseller/profit-loss", reseller.ProfitLoss).Name("reseller.profit-loss")

		route.Get("/gateways", payments.Gateways).
			Middleware(permissions.Require(models.PermGatewaysRead)).Name("gateways.index")
		route.Post("/gateways", payments.GatewayStore).
			Middleware(permissions.Require(models.PermGatewaysCreate)).Name("gateways.store")
		route.Put("/gateways/{gateway}", payments.GatewayUpdate).
			Middleware(permissions.Require(models.PermGatewaysUpdate)).Name("gateways.update")
		route.Delete("/gateways/{gateway}", payments.GatewayDestroy).
			Middleware(permissions.Require(models.PermGatewaysDelete)).Name("gateways.destroy")
		route.Get("/payments/checkout", payments.CheckoutPage).Name("payments.checkout.page")
		route.Post("/payments/checkout", payments.Checkout).Name("payments.checkout")
		route.Post("/payments/mock/complete", payments.MockComplete).Name("payments.mock.complete")

		route.Get("/admin/cms", cms.AdminIndex).Name("admin.cms.index")
		route.Post("/admin/cms", cms.AdminStore).Name("admin.cms.store")
		route.Put("/admin/cms/{item}", cms.AdminUpdate).Name("admin.cms.update")
		route.Delete("/admin/cms/{item}", cms.AdminDestroy).Name("admin.cms.destroy")

		route.Get("/admin", admin.Index).Name("admin.index")
		route.Post("/admin/sender-ids/{sender}/approve", admin.ApproveSender).Name("admin.sender-ids.approve")
		route.Post("/admin/sender-ids/{sender}/reject", admin.RejectSender).Name("admin.sender-ids.reject")
		route.Post("/admin/sender-ids/delete-all", admin.SenderDeleteAll).Name("admin.sender-ids.delete-all")
		route.Delete("/admin/sender-ids/{sender}", admin.SenderDestroy).Name("admin.sender-ids.destroy")

		// Admin panel sections (PHP /admin/...), guarded by spatie-style
		// permission middleware on top of the admin role check.
		route.Get("/admin/sender-ips", adminpanel.SenderIPs).
			Middleware(permissions.Admin(models.PermSenderIPsRead)).Name("admin.sender-ips.index")
		route.Post("/admin/sender-ips", adminpanel.SenderIPStore).
			Middleware(permissions.Admin(models.PermSenderIPsUpdate)).Name("admin.sender-ips.store")
		route.Post("/admin/sender-ips/delete-all", adminpanel.SenderIPDeleteAll).
			Middleware(permissions.Admin(models.PermSenderIPsUpdate)).Name("admin.sender-ips.delete-all")
		route.Post("/admin/sender-ips/{ip}/toggle-status", adminpanel.SenderIPToggle).
			Middleware(permissions.Admin(models.PermSenderIPsUpdate)).Name("admin.sender-ips.toggle-status")
		route.Delete("/admin/sender-ips/{ip}", adminpanel.SenderIPDestroy).
			Middleware(permissions.Admin(models.PermSenderIPsUpdate)).Name("admin.sender-ips.destroy")

		route.Get("/admin/inbox", adminpanel.Inbox).
			Middleware(permissions.Admin(models.PermInboxRead)).Name("admin.inbox.index")
		route.Post("/admin/inbox/read-all", adminpanel.InboxMarkAllRead).
			Middleware(permissions.Admin(models.PermInboxUpdate)).Name("admin.inbox.read-all")
		route.Post("/admin/inbox/sync", adminpanel.InboxSync).
			Middleware(permissions.Admin(models.PermInboxUpdate)).Name("admin.inbox.sync")
		route.Post("/admin/inbox/{message}/read", adminpanel.InboxMarkRead).
			Middleware(permissions.Admin(models.PermInboxUpdate)).Name("admin.inbox.read")
		route.Delete("/admin/inbox/{message}", adminpanel.InboxDestroy).
			Middleware(permissions.Admin(models.PermInboxUpdate)).Name("admin.inbox.destroy")

		route.Get("/admin/users", adminpanel.Users).
			Middleware(permissions.Admin(models.PermUsersRead)).Name("admin.users.index")
		route.Post("/admin/users/{user}/toggle-status", adminpanel.UserToggleStatus).
			Middleware(permissions.Admin(models.PermUsersUpdate)).Name("admin.users.toggle-status")
		route.Post("/admin/users", adminpanel.UserStore).
			Middleware(permissions.Admin(models.PermUsersCreate)).Name("admin.users.store")
		route.Get("/admin/users/{user}/edit", adminpanel.UserEdit).
			Middleware(permissions.Admin(models.PermUsersRead)).Name("admin.users.edit")
		route.Put("/admin/users/{user}", adminpanel.UserUpdate).
			Middleware(permissions.Admin(models.PermUsersUpdate)).Name("admin.users.update")
		route.Put("/admin/users/{user}/tariff", adminpanel.UserTariffUpdate).
			Middleware(permissions.Admin(models.PermUsersUpdate)).Name("admin.users.tariff.update")
		route.Post("/admin/users/{user}/permissions", adminpanel.UserPermissionUpdate).
			Middleware(permissions.Admin(models.PermPermissionsCreate)).Name("admin.users.permissions.update")
		route.Post("/admin/users/{user}/permissions/reset", adminpanel.UserPermissionsReset).
			Middleware(permissions.Admin(models.PermPermissionsCreate)).Name("admin.users.permissions.reset")
		route.Get("/admin/tariffs", adminpanel.Tariffs).
			Middleware(permissions.Admin(models.PermUsersRead)).Name("admin.tariffs.index")

		route.Get("/admin/queue-monitor", adminpanel.QueueMonitor).
			Middleware(permissions.Admin(models.PermQueueMonitorRead)).Name("admin.queue-monitor.index")

		// Options/settings (PHP admin/settings, sms-settings, notice,
		// website-settings). System-settings (.env rewrite) not replicated.
		route.Get("/admin/settings", settings.Index).
			Middleware(permissions.Admin(models.PermSettingsRead)).Name("admin.settings.index")
		route.Post("/admin/settings/general", settings.UpdateGeneral).
			Middleware(permissions.Admin(models.PermSettingsUpdate)).Name("admin.settings.general.update")
		route.Get("/admin/sms-settings", settings.Index).
			Middleware(permissions.Admin(models.PermSmsSettingsRead)).Name("admin.sms-settings.index")
		route.Post("/admin/sms-settings", settings.UpdateSms).
			Middleware(permissions.Admin(models.PermSmsSettingsUpdate)).Name("admin.sms-settings.store")
		route.Get("/admin/notice", settings.Index).
			Middleware(permissions.Admin(models.PermSettingsRead)).Name("admin.notice.index")
		route.Post("/admin/notice", settings.UpdateNotice).
			Middleware(permissions.Admin(models.PermSettingsUpdate)).Name("admin.notice.store")
		route.Get("/admin/website-settings", settings.Index).
			Middleware(permissions.Admin(models.PermSettingsRead)).Name("admin.website-settings.index")
		route.Post("/admin/website-settings", settings.UpdateManagePages).
			Middleware(permissions.Admin(models.PermSettingsUpdate)).Name("admin.website-settings.update")
	})

	// A-to-Z chunk B: docs/downloads/compat root aliases + blog comments.
	route.Post("/blogs/{slug}/comments", cms.CommentStore).Name("blogs.comments.store")
	route.Get("/docs", legacy.DocsIndex).Name("docs.index")
	route.Get("/documentation", legacy.Redirect("/docs"))
	route.Get("/developer-options", legacy.DocsIndex).Name("public.developer-options")
	route.Get("/integrations", legacy.Integrations).Name("integrations.index")
	route.Get("/api-docs", legacy.Swagger).Name("api-docs.swagger")
	route.Get("/swagger", legacy.Swagger).Name("swagger.index")
	route.Get("/swagger/index.html", legacy.Swagger).Name("swagger.html")
	route.Get("/api-docs/openapi.json", legacy.OpenAPIJSON).Name("api-docs.json")
	route.Get("/swagger.json", legacy.OpenAPIJSON)
	route.Get("/swagger/v1/swagger.json", legacy.SmsPanelSwaggerJSON).Name("smspanel.swagger.json")
	route.Get("/download-module/{type}", legacy.DownloadModule).Name("public.modules.download")
	route.Get("/download-sdk/{type}", legacy.DownloadSDK).Name("public.sdks.download")
	route.Get("/download-extension/{browser}", legacy.DownloadExtension).Name("public.extensions.download")
	route.Get("/users/download-module/{type}", legacy.DownloadModule)
	route.Get("/users/download-sdk/{type}", legacy.DownloadSDK)
	route.Get("/users/download-extension/{browser}", legacy.DownloadExtension)
	route.Get("/bulksms-api-bangladesh.php", legacy.BulkSmsBdDoc)
	route.Post("/bulksms-api-bangladesh.php", legacy.BulkSmsBdDoc)
	route.Get("/bulksms-api-bangladesh", legacy.BulkSmsBdDoc)
	route.Post("/bulksms-api-bangladesh", legacy.BulkSmsBdDoc)
	route.Get("/smspanel-api-bangladesh.php", legacy.SmsPanelDoc)
	route.Post("/smspanel-api-bangladesh.php", legacy.SmsPanelDoc)
	route.Get("/smspanel-api-bangladesh", legacy.SmsPanelDoc)
	route.Post("/smspanel-api-bangladesh", legacy.SmsPanelDoc)
	route.Get("/smspanel-api", legacy.SmsPanelDoc)
	route.Post("/smspanel-api", legacy.SmsPanelDoc)
	route.Get("/send-sms", legacy.SendSmsDisabled)
	route.Get("/smsapi", api.BulkSmsBdSend)
	route.Post("/smsapi", api.BulkSmsBdSend)
	route.Get("/smsapimany", api.BulkSmsBdSend)
	route.Post("/smsapimany", api.BulkSmsBdSend)
	route.Get("/getBalanceApi", api.BulkSmsBdBalance)
	route.Post("/getBalanceApi", api.BulkSmsBdBalance)
	route.Get("/getDeliveryReportApi", api.BulkSmsBdDLR)
	route.Post("/getDeliveryReportApi", api.BulkSmsBdDLR)
	route.Get("/send-message", api.SendMessage)
	route.Post("/send-message", api.SendMessage)
	route.Get("/check-balance", api.CheckBalance)
	route.Post("/check-balance", api.CheckBalance)
	route.Get("/incoming-sms", api.Incoming)
	route.Post("/incoming-sms", api.Incoming)

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/forgot-password", passwords.ShowForgot).Name("password.request")
		route.Post("/forgot-password", passwords.SendResetLink).Name("password.email")
		route.Get("/reset-password/{token}", passwords.ShowReset).Name("password.reset")
		route.Post("/reset-password", passwords.Reset).Name("password.store")
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/verify-email", passwords.ShowVerifyNotice).Name("verification.notice")
		route.Get("/verify-email/{id}/{hash}", passwords.Verify).Name("verification.verify")
		route.Post("/email/verification-notification", passwords.Resend).Name("verification.send")
		route.Get("/profile", profile.Index).Name("profile.index")
		route.Put("/profile", profile.Update).Name("profile.update")
		route.Get("/notifications", notifications.Index).Name("notifications.index")
		route.Post("/notifications/read-all", notifications.ReadAll).Name("notifications.read-all")
		route.Post("/notifications/{notification}/read", notifications.Read).Name("notifications.read")
		route.Get("/admin/notifications", notifications.AdminIndex).Name("admin.notifications.index")
		route.Post("/admin/notifications/read-all", notifications.AdminReadAll).Name("admin.notifications.read-all")
		route.Get("/admin/notifications/{notification}", notifications.AdminView).Name("admin.notifications.view")
		route.Get("/reseller/mail-settings", mailsettings.Index).Name("reseller.mail-settings.index")
		route.Post("/reseller/mail-settings", mailsettings.Update).Name("reseller.mail-settings.update")
		route.Post("/reseller/mail-settings/test", mailsettings.SendTest).Name("reseller.mail-settings.test")
		for _, from := range legacy.SortedGETPaths() {
			route.Get(from, legacy.Redirect(legacy.GETRedirects[from]))
		}
		for _, from := range legacy.SortedPOSTPaths() {
			route.Post(from, legacy.PostRedirect(legacy.POSTRedirects[from]))
		}
		route.Post("/users/tickets/{id}/reply", legacy.TicketReplyRedirect)
		route.Post("/users/inbox/{id}/read", legacy.InboxItemRedirect(""))
		route.Get("/payment/success", payments.PaymentSuccess).Name("payment.success")
		route.Get("/payment/failed", payments.PaymentFailed).Name("payment.failed")
		route.Get("/users/recharge/success", payments.PaymentSuccess).Name("recharge.success")
		route.Get("/users/recharge/failed", payments.PaymentFailed).Name("recharge.failed")
		route.Get("/users/payment/paypal", payments.LegacyCallback("paypal"))
		route.Get("/users/payment/mollie", payments.LegacyCallback("mollie"))
		route.Post("/users/payment/paystack", payments.LegacyCallback("paystack")).Without(middleware.ValidateCSRFToken{})
		route.Get("/users/paystack", payments.LegacyCheckoutView("paystack"))
		route.Get("/users/razorpay/payment", payments.LegacyCheckoutView("razorpay"))
		route.Post("/users/razorpay/status", payments.LegacyCallback("razorpay")).Without(middleware.ValidateCSRFToken{})
		route.Get("/users/mercadopago/pay", payments.LegacyCallback("mercadopago"))
		route.Get("/users/payment/flutterwave", payments.LegacyCallback("flutterwave"))
		route.Get("/users/payment/thawani", payments.LegacyCallback("thawani"))
		route.Get("/users/payment/instamojo", payments.LegacyCallback("instamojo"))
		route.Get("/users/payment/toyyibpay", payments.LegacyCallback("toyyibpay"))
		route.Get("/users/manual/payment", payments.LegacyCallback("manual"))
		route.Get("/users/payu/payment", payments.LegacyCheckoutView("payu"))
		route.Post("/users/payu/status", payments.LegacyCallback("payu")).Without(middleware.ValidateCSRFToken{})
		route.Post("/users/phonepe/status", payments.LegacyCallback("phonepe")).Without(middleware.ValidateCSRFToken{})
		route.Post("/users/paytm/status", payments.LegacyCallback("paytm")).Without(middleware.ValidateCSRFToken{})
		route.Get("/users/tap-payment/status", payments.LegacyCallback("tappayment"))
		route.Get("/users/pipra-pay/status", payments.PipraPayStatus)
		// SMS gateways admin (PHP admin/sms-gateways + senderids/assign-gateway).
		route.Get("/admin/sms-gateways", adminpanel.SmsGateways).
			Middleware(permissions.Admin(models.PermSmsGatewaysRead)).Name("admin.sms-gateways.index")
		route.Post("/admin/sms-gateways", adminpanel.SmsGatewayStore).
			Middleware(permissions.Admin(models.PermSmsGatewaysCreate)).Name("admin.sms-gateways.store")
		route.Post("/admin/sms-gateways/delete-all", adminpanel.SmsGatewayDeleteAll).
			Middleware(permissions.Admin(models.PermSmsGatewaysDelete)).Name("admin.sms-gateways.delete-all")
		route.Get("/admin/sms-gateways/balances/all", adminpanel.SmsGatewayAllBalances).
			Middleware(permissions.Admin(models.PermSmsGatewaysRead)).Name("admin.sms-gateways.all-balances")
		route.Get("/admin/sms-gateways/{gateway}/balance", adminpanel.SmsGatewayBalance).
			Middleware(permissions.Admin(models.PermSmsGatewaysRead)).Name("admin.sms-gateways.balance")
		route.Put("/admin/sms-gateways/{gateway}", adminpanel.SmsGatewayUpdate).
			Middleware(permissions.Admin(models.PermSmsGatewaysUpdate)).Name("admin.sms-gateways.update")
		route.Post("/admin/sms-gateways/{gateway}/toggle-status", adminpanel.SmsGatewayToggleStatus).
			Middleware(permissions.Admin(models.PermSmsGatewaysUpdate)).Name("admin.sms-gateways.toggle-status")
		route.Delete("/admin/sms-gateways/{gateway}", adminpanel.SmsGatewayDestroy).
			Middleware(permissions.Admin(models.PermSmsGatewaysDelete)).Name("admin.sms-gateways.destroy")
		route.Post("/admin/sender-ids/assign-gateway", adminpanel.SenderAssignGateway).
			Middleware(permissions.Admin(models.PermSmsGatewaysUpdate)).Name("admin.sender-ids.assign-gateway")
		// Currencies + gateway types (PHP admin/currencies, admin/gateways-types).
		route.Get("/admin/currencies", adminpanel.Currencies).
			Middleware(permissions.Admin(models.PermCurrenciesRead)).Name("admin.currencies.index")
		route.Post("/admin/currencies", adminpanel.CurrencyStore).
			Middleware(permissions.Admin(models.PermCurrenciesCreate)).Name("admin.currencies.store")
		route.Put("/admin/currencies/{currency}", adminpanel.CurrencyUpdate).
			Middleware(permissions.Admin(models.PermCurrenciesUpdate)).Name("admin.currencies.update")
		route.Post("/admin/currencies/{currency}/default", adminpanel.CurrencyDefault).
			Middleware(permissions.Admin(models.PermCurrenciesUpdate)).Name("admin.currencies.default")
		route.Delete("/admin/currencies/{currency}", adminpanel.CurrencyDestroy).
			Middleware(permissions.Admin(models.PermCurrenciesDelete)).Name("admin.currencies.destroy")
		route.Get("/admin/gateway-types", adminpanel.GatewayTypes).
			Middleware(permissions.Admin(models.PermGatewayTypesRead)).Name("admin.gateway-types.index")
		route.Post("/admin/gateway-types", adminpanel.GatewayTypeStore).
			Middleware(permissions.Admin(models.PermGatewayTypesCreate)).Name("admin.gateway-types.store")
		route.Post("/admin/gateway-types/delete-all", adminpanel.GatewayTypeDeleteAll).
			Middleware(permissions.Admin(models.PermGatewayTypesDelete)).Name("admin.gateway-types.delete-all")
		route.Put("/admin/gateway-types/{type}", adminpanel.GatewayTypeUpdate).
			Middleware(permissions.Admin(models.PermGatewayTypesUpdate)).Name("admin.gateway-types.update")
		route.Delete("/admin/gateway-types/{type}", adminpanel.GatewayTypeDestroy).
			Middleware(permissions.Admin(models.PermGatewayTypesDelete)).Name("admin.gateway-types.destroy")
		// Blog comments / newsletters / contact messages admin.
		route.Get("/admin/comments", adminpanel.Comments).
			Middleware(permissions.Admin(models.PermBlogsRead)).Name("admin.comments.index")
		route.Post("/admin/comments/delete-all", adminpanel.CommentDeleteAll).
			Middleware(permissions.Admin(models.PermBlogsDelete)).Name("admin.comments.delete-all")
		route.Post("/admin/comments/{comment}/toggle-status", adminpanel.CommentToggleStatus).
			Middleware(permissions.Admin(models.PermBlogsUpdate)).Name("admin.comments.toggle-status")
		route.Delete("/admin/comments/{comment}", adminpanel.CommentDestroy).
			Middleware(permissions.Admin(models.PermBlogsDelete)).Name("admin.comments.destroy")
		route.Get("/admin/newsletters", adminpanel.Newsletters).
			Middleware(permissions.Admin(models.PermNewslettersRead)).Name("admin.newsletters.index")
		route.Post("/admin/newsletters/delete-all", adminpanel.NewsletterDeleteAll).
			Middleware(permissions.Admin(models.PermNewslettersDelete)).Name("admin.newsletters.delete-all")
		route.Delete("/admin/newsletters/{newsletter}", adminpanel.NewsletterDestroy).
			Middleware(permissions.Admin(models.PermNewslettersDelete)).Name("admin.newsletters.destroy")
		route.Get("/admin/contact-messages", adminpanel.ContactMessages).
			Middleware(permissions.Admin(models.PermBlogsRead)).Name("admin.contact-messages.index")
		route.Post("/admin/contact-messages/delete-all", adminpanel.ContactMessageDeleteAll).
			Middleware(permissions.Admin(models.PermBlogsDelete)).Name("admin.contact-messages.delete-all")
		route.Post("/admin/contact-messages/{message}/read", adminpanel.ContactMessageMarkRead).
			Middleware(permissions.Admin(models.PermBlogsUpdate)).Name("admin.contact-messages.read")
		route.Delete("/admin/contact-messages/{message}", adminpanel.ContactMessageDestroy).
			Middleware(permissions.Admin(models.PermBlogsDelete)).Name("admin.contact-messages.destroy")
		// Plans + campaigns admin (PHP admin/plans, admin/campaigns).
		route.Get("/admin/plans", adminpanel.Plans).
			Middleware(permissions.Admin(models.PermPlansRead)).Name("admin.plans.index")
		route.Post("/admin/plans", adminpanel.PlanStore).
			Middleware(permissions.Admin(models.PermPlansCreate)).Name("admin.plans.store")
		route.Post("/admin/plans/delete-all", adminpanel.PlanDeleteAll).
			Middleware(permissions.Admin(models.PermPlansDelete)).Name("admin.plans.delete-all")
		route.Put("/admin/plans/{plan}", adminpanel.PlanUpdate).
			Middleware(permissions.Admin(models.PermPlansUpdate)).Name("admin.plans.update")
		route.Post("/admin/plans/{plan}/status", adminpanel.PlanStatus).
			Middleware(permissions.Admin(models.PermPlansUpdate)).Name("admin.plans.status")
		route.Delete("/admin/plans/{plan}", adminpanel.PlanDestroy).
			Middleware(permissions.Admin(models.PermPlansDelete)).Name("admin.plans.destroy")
		route.Get("/admin/campaigns", adminpanel.Campaigns).
			Middleware(permissions.Admin(models.PermCampaignsRead)).Name("admin.campaigns.index")
		route.Post("/admin/campaigns/delete-all", adminpanel.CampaignDeleteAll).
			Middleware(permissions.Admin(models.PermCampaignsDelete)).Name("admin.campaigns.delete-all")
		route.Post("/admin/campaigns/{campaign}/status", adminpanel.CampaignStatus).
			Middleware(permissions.Admin(models.PermCampaignsUpdate)).Name("admin.campaigns.status")
		route.Delete("/admin/campaigns/{campaign}", adminpanel.CampaignDestroy).
			Middleware(permissions.Admin(models.PermCampaignsDelete)).Name("admin.campaigns.destroy")
		route.Get("/queue-monitor", queuemonitor.Index).Name("queue-monitor.index")
		route.Get("/queue-monitor/data", queuemonitor.Data).Name("queue-monitor.data")
		route.Post("/queue-monitor/cancel-sms/{message}", queuemonitor.CancelSms).Name("queue-monitor.cancel-sms")
		route.Post("/queue-monitor/cancel-pending", queuemonitor.CancelPending).Name("queue-monitor.cancel-pending")
		route.Post("/queue-monitor/retry-sms/{message}", queuemonitor.RetrySms).Name("queue-monitor.retry-sms")
		route.Post("/queue-monitor/retry-failed", queuemonitor.RetryFailedSms).Name("queue-monitor.retry-failed")
		route.Post("/queue-monitor/cancel-campaign/{campaign}", queuemonitor.CancelCampaign).Name("queue-monitor.cancel-campaign")
		route.Get("/reports/expenses", reports.Named("expenses", "user")).Name("reports.expenses")
		route.Get("/reports/expenses/export", reports.Export("expenses", "user")).Name("reports.expenses.export")
		route.Get("/reports/analytics", reports.Named("analytics", "user")).Name("reports.analytics")
		route.Get("/reports/analytics/export", reports.Export("analytics", "user")).Name("reports.analytics.export")
		route.Get("/reports/quick-sms", reports.Named("quick", "user")).Name("reports.quick-sms")
		route.Get("/reports/quick-sms/export", reports.Export("quick", "user")).Name("reports.quick-sms.export")
		route.Get("/reports/group-sms", reports.Named("group", "user")).Name("reports.group-sms")
		route.Get("/reports/group-sms/export", reports.Export("group", "user")).Name("reports.group-sms.export")
		route.Get("/reports/campaigns-sms", reports.Named("campaign", "user")).Name("reports.campaigns-sms")
		route.Get("/reports/campaigns-sms/export", reports.Export("campaign", "user")).Name("reports.campaigns-sms.export")
		route.Get("/reports/subscriptions-sms", reports.Named("subscription", "user")).Name("reports.subscriptions")
		route.Get("/reports/subscriptions-sms/export", reports.Export("subscription", "user")).Name("reports.subscriptions.export")
		route.Get("/reports/recharges-sms", reports.Named("recharge", "user")).Name("reports.recharges")
		route.Get("/reports/recharges-sms/export", reports.Export("recharge", "user")).Name("reports.recharges.export")
		route.Get("/reports/transactions", reports.Named("transactions", "user")).Name("reports.transactions")
		route.Get("/reports/transactions/export", reports.Export("transactions", "user")).Name("reports.transactions.export")
		route.Get("/reports/advanced", reports.Named("advanced", "user")).Name("reports.advanced")
		route.Get("/reports/advanced/export", reports.Export("advanced", "user")).Name("reports.advanced.export")
		route.Get("/reseller/reports/advanced", reports.Named("advanced", "reseller")).Name("reseller.reports.advanced")
		route.Get("/reseller/reports/advanced/export", reports.Export("advanced", "reseller")).Name("reseller.reports.advanced.export")
		route.Get("/reseller/profit-loss/export", reseller.ProfitLossExport).Name("reseller.profit-loss.export")
		route.Get("/dashboard/data", dashboard.Data("user")).Name("dashboard.data")
		route.Get("/dashboard/yearly-statistics", dashboard.Statistics("user")).Name("dashboard.statistics")
		route.Get("/dashboard/users-overview", dashboard.Overview("user")).Name("dashboard.sms-overview")
		route.Get("/admin/dashboard/data", dashboard.Data("admin")).Name("admin.dashboard.data")
		route.Get("/admin/dashboard/yearly-statistics", dashboard.Statistics("admin")).Name("admin.dashboard.statistics")
		route.Get("/admin/dashboard/users-overview", dashboard.Overview("admin")).Name("admin.dashboard.sms-overview")
		route.Get("/admin/reports/expenses", reports.Named("expenses", "admin")).Name("admin.reports.expenses")
		route.Get("/admin/reports/expenses/export", reports.Export("expenses", "admin")).Name("admin.reports.expenses.export")
		route.Get("/admin/reports/analytics", reports.Named("analytics", "admin")).Name("admin.reports.analytics")
		route.Get("/admin/reports/analytics/export", reports.Export("analytics", "admin")).Name("admin.reports.analytics.export")
		route.Get("/admin/reports/quick-sms", reports.Named("quick", "admin")).Name("admin.reports.quick-sms")
		route.Get("/admin/reports/quick-sms/export", reports.Export("quick", "admin")).Name("admin.reports.quick-sms.export")
		route.Get("/admin/reports/group-sms", reports.Named("group", "admin")).Name("admin.reports.group-sms")
		route.Get("/admin/reports/group-sms/export", reports.Export("group", "admin")).Name("admin.reports.group-sms.export")
		route.Get("/admin/reports/campaigns-sms", reports.Named("campaign", "admin")).Name("admin.reports.campaigns-sms")
		route.Get("/admin/reports/campaigns-sms/export", reports.Export("campaign", "admin")).Name("admin.reports.campaigns-sms.export")
		route.Get("/admin/reports/subscriptions-sms", reports.Named("subscription", "admin")).Name("admin.reports.subscriptions")
		route.Get("/admin/reports/subscriptions-sms/export", reports.Export("subscription", "admin")).Name("admin.reports.subscriptions.export")
		route.Get("/admin/reports/recharges-sms", reports.Named("recharge", "admin")).Name("admin.reports.recharges")
		route.Get("/admin/reports/recharges-sms/export", reports.Export("recharge", "admin")).Name("admin.reports.recharges.export")
		route.Get("/admin/reports/transactions", reports.Named("transactions", "admin")).Name("admin.reports.transactions")
		route.Get("/admin/reports/transactions/export", reports.Export("transactions", "admin")).Name("admin.reports.transactions.export")
		route.Get("/admin/reports/advanced", reports.Named("advanced", "admin")).Name("admin.reports.advanced")
		route.Get("/admin/reports/advanced/export", reports.Export("advanced", "admin")).Name("admin.reports.advanced.export")
		route.Get("/admin/cron-jobs", adminpanel.CronJobs).Middleware(permissions.Admin(models.PermSettingsRead)).Name("admin.cron-jobs.index")
		route.Get("/admin/roles", adminpanel.RolesPermissions).Middleware(permissions.Admin(models.PermRolesRead)).Name("admin.roles.index")
		route.Get("/admin/queue-monitor/data", queuemonitor.Data).Name("admin.queue-monitor.data")
		route.Get("/admin/queue-monitor/failed-jobs", queuemonitor.FailedJobs).Name("admin.queue-monitor.failed-jobs")
		route.Post("/admin/queue-monitor/retry-failed", queuemonitor.RetryFailedJob).Name("admin.queue-monitor.retry-failed")
		route.Post("/admin/queue-monitor/retry-failed/{job}", queuemonitor.RetryFailedJob).Name("admin.queue-monitor.retry-failed.one")
		route.Post("/admin/queue-monitor/flush-failed", queuemonitor.FlushFailed).Name("admin.queue-monitor.flush-failed")
		route.Post("/admin/queue-monitor/purge/{queue}", queuemonitor.PurgeQueue).Name("admin.queue-monitor.purge")
		route.Get("/admin/queue-monitor/inspect/{user}", queuemonitor.Inspect).Name("admin.queue-monitor.inspect-user")
		route.Get("/admin/queue-monitor/customer-queue/{user}", queuemonitor.Inspect).Name("admin.queue-monitor.customer-queue")
		route.Post("/admin/queue-monitor/sms/cancel/{message}", queuemonitor.CancelSms).Name("admin.queue-monitor.sms.cancel")
		route.Post("/admin/queue-monitor/sms/retry/{message}", queuemonitor.RetrySms).Name("admin.queue-monitor.sms.retry")
		route.Get("/reseller/queue-monitor", queuemonitor.Index).Name("reseller.queue-monitor.index")
		route.Get("/reseller/queue-monitor/data", queuemonitor.Data).Name("reseller.queue-monitor.data")
		route.Get("/reseller/queue-monitor/inspect/{user}", queuemonitor.Inspect).Name("reseller.queue-monitor.inspect")
		route.Get("/reseller/queue-monitor/customer-queue/{user}", queuemonitor.Inspect).Name("reseller.queue-monitor.customer-queue")
		route.Post("/reseller/queue-monitor/sms/cancel/{message}", queuemonitor.CancelSms).Name("reseller.queue-monitor.sms.cancel")
		route.Post("/reseller/queue-monitor/sms/retry/{message}", queuemonitor.RetrySms).Name("reseller.queue-monitor.sms.retry")
		route.Post("/reseller/queue-monitor/cancel-customer-pending/{user}", queuemonitor.CancelPending).Name("reseller.queue-monitor.cancel-customer-pending")
		route.Post("/reseller/queue-monitor/retry-customer-failed/{user}", queuemonitor.RetryFailedSms).Name("reseller.queue-monitor.retry-customer-failed")
		route.Post("/reseller/queue-monitor/cancel-campaign/{campaign}", queuemonitor.CancelCampaign).Name("reseller.queue-monitor.cancel-campaign")
		route.Get("/reseller/dashboard/data", dashboard.Data("reseller")).Name("reseller.dashboard.data")
		route.Get("/reseller/dashboard/yearly-statistics", dashboard.Statistics("reseller")).Name("reseller.dashboard.statistics")
		route.Get("/reseller/dashboard/users-overview", dashboard.Overview("reseller")).Name("reseller.dashboard.sms-overview")
		route.Post("/tickets/{ticket}/close", tickets.Close).Name("tickets.close")
		route.Post("/sender-ids/filter", senderids.Filter).Name("sender-ids.filter")
		route.Get("/sender-ids/default", senderids.Default).Name("sender-ids.default")
		route.Post("/sender-ids/{sender}/default", senderids.MakeDefault).Name("sender-ids.make-default")
		route.Post("/contacts/delete-all", contacts.DestroyAll).Name("contacts.delete-all")
		route.Post("/contacts/filter", contacts.Filter).Name("contacts.filter")
		route.Post("/contact-groups/delete-all", contactgroups.DestroyAll).Name("contact-groups.delete-all")
		route.Post("/contact-groups/filter", contactgroups.Filter).Name("contact-groups.filter")
		route.Put("/contact-groups/{group}", contactgroups.Update).Name("contact-groups.update")

		// Separate panel pages (PHP sidebar parity: every old menu item
		// is its own page with its own form/table, not a shared page).
		route.Get("/quick-sms", sendsms.QuickCreate).Name("quick-sms.index")
		route.Post("/quick-sms", sendsms.QuickStore).Name("quick-sms.store")
		route.Get("/group-sms", sendsms.GroupCreate).Name("group-sms.index")
		route.Post("/group-sms", sendsms.GroupStore).Name("group-sms.store")
		route.Get("/bulk-sms", sendsms.BulkCreate).Name("bulk-sms.index")
		route.Post("/bulk-sms", sendsms.BulkStore).Name("bulk-sms.store")
		route.Get("/campaigns/create", campaigns.Create).Name("campaigns.create")
		route.Post("/campaigns", campaigns.Store).Name("campaigns.store")
		route.Get("/contact-groups", contactgroups.ManagePage).Name("contact-groups.index")
		route.Get("/contacts/create", contacts.CreatePage).Name("contacts.create")
		route.Post("/contacts/create", contacts.CreateStore).Name("contacts.create.store")
		route.Get("/contacts/manage", contacts.ManagePage).Name("contacts.manage")
		route.Get("/contacts/{contact}/edit", contacts.EditPage).Name("contacts.edit")
		route.Put("/contacts/{contact}/edit", contacts.EditUpdate).Name("contacts.edit.update")
		route.Get("/bulk-contacts", contacts.BulkPage).Name("bulk-contacts.index")
		route.Get("/my-tariff", tariff.Show).Name("my-tariff.index")
		route.Get("/messages", messages.Index).Name("messages.index")

		// Reseller SP/SSP separate pages.
		route.Get("/reseller/sub-resellers/create", reseller.SubResellersCreate).Name("reseller.sub-resellers.create")
		route.Get("/reseller/sub-resellers", reseller.SubResellersIndex).Name("reseller.sub-resellers.index")
		route.Get("/reseller/customers/create", reseller.CustomersCreate).Name("reseller.customers.create")
		route.Get("/reseller/customers", reseller.CustomersIndex).Name("reseller.customers.index")
		route.Post("/reseller/children/{child}/status", reseller.ChildStatusToggle).Name("reseller.children.status")
		route.Get("/reseller/tariffs", reseller.Tariffs).Name("reseller.tariffs.index")
		route.Get("/reseller/recharge-requests", reseller.RechargeRequests).Name("reseller.recharge-requests.index")
		route.Post("/reseller/recharge-requests/{recharge}/approve", reseller.RechargeApprove).Name("reseller.recharge-requests.approve")
		route.Post("/reseller/recharge-requests/{recharge}/reject", reseller.RechargeReject).Name("reseller.recharge-requests.reject")
		route.Get("/reseller/my-recharge", reseller.MyRecharge).Name("reseller.my-recharge.index")
		route.Post("/reseller/my-recharge", reseller.MyRechargeStore).Name("reseller.my-recharge.store")
		route.Get("/reseller/gateways/create", reseller.GatewaysCreate).Name("reseller.gateways.create")
		route.Post("/reseller/gateways", reseller.GatewayStorePage).Name("reseller.gateways.store")
		route.Get("/reseller/gateways", reseller.GatewaysManage).Name("reseller.gateways.index")
		route.Put("/reseller/gateways/{gateway}", reseller.GatewayUpdatePage).Name("reseller.gateways.update")
		route.Delete("/reseller/gateways/{gateway}", reseller.GatewayDestroyPage).Name("reseller.gateways.destroy")
		route.Get("/reseller/traffic-reports", reseller.TrafficReports).Name("reseller.traffic-reports.index")
		route.Post("/campaign-lists", campaigns.ListStore).Name("campaign-lists.store")
		route.Get("/campaign-lists/{list}/edit", campaigns.ListEditPage).Name("campaign-lists.edit")
		route.Put("/campaign-lists/{list}", campaigns.ListUpdate).Name("campaign-lists.update")
		route.Delete("/campaign-lists/{list}", campaigns.ListDestroy).Name("campaign-lists.destroy")
		route.Get("/reseller/children/{child}/edit", reseller.ChildEdit).Name("reseller.children.edit")
		route.Put("/reseller/children/{child}", reseller.ChildUpdate).Name("reseller.children.update")
		route.Post("/reseller/tariffs/bulk", reseller.TariffsBulkUpdate).Name("reseller.tariffs.bulk")
		route.Get("/reseller/traffic-reports/export", reseller.TrafficExport).Name("reseller.traffic-reports.export")

		// Admin separate pages.
		route.Get("/admin/sender-ids", adminpanel.SenderIDsIndex).
			Middleware(permissions.Admin(models.PermSmsGatewaysRead)).Name("admin.sender-ids.index")
		route.Get("/admin/sender-ids/create", adminpanel.SenderIDCreatePage).
			Middleware(permissions.Admin(models.PermSmsGatewaysCreate)).Name("admin.sender-ids.create")
		route.Post("/admin/sender-ids", adminpanel.SenderIDStore).
			Middleware(permissions.Admin(models.PermSmsGatewaysCreate)).Name("admin.sender-ids.store")
		route.Get("/admin/sender-ids/{sender}/edit", adminpanel.SenderIDEditPage).
			Middleware(permissions.Admin(models.PermSmsGatewaysUpdate)).Name("admin.sender-ids.edit")
		route.Put("/admin/sender-ids/{sender}", adminpanel.SenderIDUpdate).
			Middleware(permissions.Admin(models.PermSmsGatewaysUpdate)).Name("admin.sender-ids.update")
		route.Post("/admin/sender-ids/{sender}/status", adminpanel.SenderIDStatus).
			Middleware(permissions.Admin(models.PermSmsGatewaysUpdate)).Name("admin.sender-ids.status")
		route.Post("/admin/sender-ids/assign-user", adminpanel.SenderAssignUser).
			Middleware(permissions.Admin(models.PermSmsGatewaysUpdate)).Name("admin.sender-ids.assign-user")
		route.Get("/admin/campaigns/create", adminpanel.CampaignCreatePage).
			Middleware(permissions.Admin(models.PermCampaignsCreate)).Name("admin.campaigns.create")
		route.Get("/admin/campaign-groups", adminpanel.CampaignGroupsIndex).
			Middleware(permissions.Admin(models.PermCampaignsRead)).Name("admin.campaign-groups.index")
		route.Post("/admin/campaign-groups", adminpanel.CampaignGroupStore).
			Middleware(permissions.Admin(models.PermCampaignsCreate)).Name("admin.campaign-groups.store")
		route.Post("/admin/campaign-groups/delete-all", adminpanel.CampaignGroupDeleteAll).
			Middleware(permissions.Admin(models.PermCampaignsDelete)).Name("admin.campaign-groups.delete-all")
		route.Get("/admin/campaign-groups/{group}/edit", adminpanel.CampaignGroupEditPage).
			Middleware(permissions.Admin(models.PermCampaignsUpdate)).Name("admin.campaign-groups.edit")
		route.Put("/admin/campaign-groups/{group}", adminpanel.CampaignGroupUpdate).
			Middleware(permissions.Admin(models.PermCampaignsUpdate)).Name("admin.campaign-groups.update")
		route.Post("/admin/campaign-groups/{group}/status", adminpanel.CampaignGroupStatus).
			Middleware(permissions.Admin(models.PermCampaignsUpdate)).Name("admin.campaign-groups.status")
		route.Delete("/admin/campaign-groups/{group}", adminpanel.CampaignGroupDestroy).
			Middleware(permissions.Admin(models.PermCampaignsDelete)).Name("admin.campaign-groups.destroy")
		route.Get("/admin/campaign-requests", adminpanel.CampaignRequestsIndex).
			Middleware(permissions.Admin(models.PermCampaignsRead)).Name("admin.campaign-requests.index")
		route.Get("/admin/users/create", adminpanel.UserCreatePage).
			Middleware(permissions.Admin(models.PermUsersCreate)).Name("admin.users.create")
		route.Get("/admin/users/{user}", adminpanel.UserShowPage).
			Middleware(permissions.Admin(models.PermUsersRead)).Name("admin.users.show")
		route.Get("/admin/roles/create", adminpanel.RoleCreatePage).
			Middleware(permissions.Admin(models.PermRolesCreate)).Name("admin.roles.create")
		route.Post("/admin/roles", adminpanel.RoleStore).
			Middleware(permissions.Admin(models.PermRolesCreate)).Name("admin.roles.store")
		route.Get("/admin/roles/{role}/edit", adminpanel.RoleEditPage).
			Middleware(permissions.Admin(models.PermRolesUpdate)).Name("admin.roles.edit")
		route.Put("/admin/roles/{role}", adminpanel.RoleUpdate).
			Middleware(permissions.Admin(models.PermRolesUpdate)).Name("admin.roles.update")
		route.Post("/admin/roles/{role}/reset", adminpanel.RoleReset).
			Middleware(permissions.Admin(models.PermRolesUpdate)).Name("admin.roles.reset")
		route.Delete("/admin/roles/{role}", adminpanel.RoleDestroy).
			Middleware(permissions.Admin(models.PermRolesDelete)).Name("admin.roles.destroy")
		route.Get("/admin/permissions", adminpanel.PermissionsIndex).
			Middleware(permissions.Admin(models.PermPermissionsRead)).Name("admin.permissions.index")
		route.Post("/admin/permissions/assign-role", adminpanel.PermissionAssignRole).
			Middleware(permissions.Admin(models.PermPermissionsCreate)).Name("admin.permissions.assign-role")
		route.Get("/admin/blogs", adminpanel.WebsiteList("blog")).
			Middleware(permissions.Admin(models.PermBlogsRead)).Name("admin.blogs.index")
		route.Get("/admin/blogs/create", adminpanel.WebsiteCreatePage("blog")).
			Middleware(permissions.Admin(models.PermBlogsCreate)).Name("admin.blogs.create")
		route.Post("/admin/blogs", adminpanel.WebsiteStore("blog")).
			Middleware(permissions.Admin(models.PermBlogsCreate)).Name("admin.blogs.store")
		route.Post("/admin/blogs/delete-all", adminpanel.WebsiteDeleteAll("blog")).
			Middleware(permissions.Admin(models.PermBlogsDelete)).Name("admin.blogs.delete-all")
		route.Get("/admin/blogs/{item}/edit", adminpanel.WebsiteEditPage("blog")).
			Middleware(permissions.Admin(models.PermBlogsUpdate)).Name("admin.blogs.edit")
		route.Put("/admin/blogs/{item}", adminpanel.WebsiteUpdate("blog")).
			Middleware(permissions.Admin(models.PermBlogsUpdate)).Name("admin.blogs.update")
		route.Post("/admin/blogs/{item}/status", adminpanel.WebsiteStatus("blog")).
			Middleware(permissions.Admin(models.PermBlogsUpdate)).Name("admin.blogs.status")
		route.Delete("/admin/blogs/{item}", adminpanel.WebsiteDestroy("blog")).
			Middleware(permissions.Admin(models.PermBlogsDelete)).Name("admin.blogs.destroy")
		route.Get("/admin/faqs", adminpanel.WebsiteList("faq")).
			Middleware(permissions.Admin(models.PermBlogsRead)).Name("admin.faqs.index")
		route.Get("/admin/faqs/create", adminpanel.WebsiteCreatePage("faq")).
			Middleware(permissions.Admin(models.PermBlogsCreate)).Name("admin.faqs.create")
		route.Post("/admin/faqs", adminpanel.WebsiteStore("faq")).
			Middleware(permissions.Admin(models.PermBlogsCreate)).Name("admin.faqs.store")
		route.Post("/admin/faqs/delete-all", adminpanel.WebsiteDeleteAll("faq")).
			Middleware(permissions.Admin(models.PermBlogsDelete)).Name("admin.faqs.delete-all")
		route.Get("/admin/faqs/{item}/edit", adminpanel.WebsiteEditPage("faq")).
			Middleware(permissions.Admin(models.PermBlogsUpdate)).Name("admin.faqs.edit")
		route.Put("/admin/faqs/{item}", adminpanel.WebsiteUpdate("faq")).
			Middleware(permissions.Admin(models.PermBlogsUpdate)).Name("admin.faqs.update")
		route.Post("/admin/faqs/{item}/status", adminpanel.WebsiteStatus("faq")).
			Middleware(permissions.Admin(models.PermBlogsUpdate)).Name("admin.faqs.status")
		route.Delete("/admin/faqs/{item}", adminpanel.WebsiteDestroy("faq")).
			Middleware(permissions.Admin(models.PermBlogsDelete)).Name("admin.faqs.destroy")
		route.Get("/admin/services", adminpanel.WebsiteList("service")).
			Middleware(permissions.Admin(models.PermBlogsRead)).Name("admin.services.index")
		route.Get("/admin/services/create", adminpanel.WebsiteCreatePage("service")).
			Middleware(permissions.Admin(models.PermBlogsCreate)).Name("admin.services.create")
		route.Post("/admin/services", adminpanel.WebsiteStore("service")).
			Middleware(permissions.Admin(models.PermBlogsCreate)).Name("admin.services.store")
		route.Post("/admin/services/delete-all", adminpanel.WebsiteDeleteAll("service")).
			Middleware(permissions.Admin(models.PermBlogsDelete)).Name("admin.services.delete-all")
		route.Get("/admin/services/{item}/edit", adminpanel.WebsiteEditPage("service")).
			Middleware(permissions.Admin(models.PermBlogsUpdate)).Name("admin.services.edit")
		route.Put("/admin/services/{item}", adminpanel.WebsiteUpdate("service")).
			Middleware(permissions.Admin(models.PermBlogsUpdate)).Name("admin.services.update")
		route.Post("/admin/services/{item}/status", adminpanel.WebsiteStatus("service")).
			Middleware(permissions.Admin(models.PermBlogsUpdate)).Name("admin.services.status")
		route.Delete("/admin/services/{item}", adminpanel.WebsiteDestroy("service")).
			Middleware(permissions.Admin(models.PermBlogsDelete)).Name("admin.services.destroy")
		route.Get("/admin/testimonials", adminpanel.WebsiteList("testimonial")).
			Middleware(permissions.Admin(models.PermBlogsRead)).Name("admin.testimonials.index")
		route.Get("/admin/testimonials/create", adminpanel.WebsiteCreatePage("testimonial")).
			Middleware(permissions.Admin(models.PermBlogsCreate)).Name("admin.testimonials.create")
		route.Post("/admin/testimonials", adminpanel.WebsiteStore("testimonial")).
			Middleware(permissions.Admin(models.PermBlogsCreate)).Name("admin.testimonials.store")
		route.Post("/admin/testimonials/delete-all", adminpanel.WebsiteDeleteAll("testimonial")).
			Middleware(permissions.Admin(models.PermBlogsDelete)).Name("admin.testimonials.delete-all")
		route.Get("/admin/testimonials/{item}/edit", adminpanel.WebsiteEditPage("testimonial")).
			Middleware(permissions.Admin(models.PermBlogsUpdate)).Name("admin.testimonials.edit")
		route.Put("/admin/testimonials/{item}", adminpanel.WebsiteUpdate("testimonial")).
			Middleware(permissions.Admin(models.PermBlogsUpdate)).Name("admin.testimonials.update")
		route.Post("/admin/testimonials/{item}/status", adminpanel.WebsiteStatus("testimonial")).
			Middleware(permissions.Admin(models.PermBlogsUpdate)).Name("admin.testimonials.status")
		route.Delete("/admin/testimonials/{item}", adminpanel.WebsiteDestroy("testimonial")).
			Middleware(permissions.Admin(models.PermBlogsDelete)).Name("admin.testimonials.destroy")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
