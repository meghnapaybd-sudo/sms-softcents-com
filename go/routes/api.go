package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/api"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	// HTTP SMS API (API-key auth) and the provider DLR webhook (shared secret).
	route.Post("/sms/send", api.Send)
	route.Get("/sms/balance", api.Balance)
	route.Post("/dlr", api.DLR)

	// BulkSmsBd compat (GET+POST in PHP; router registers both verbs).
	route.Get("/smsapi", api.BulkSmsBdSend)
	route.Post("/smsapi", api.BulkSmsBdSend)
	route.Get("/smsapimany", api.BulkSmsBdSend)
	route.Post("/smsapimany", api.BulkSmsBdSend)
	route.Get("/getBalanceApi", api.BulkSmsBdBalance)
	route.Post("/getBalanceApi", api.BulkSmsBdBalance)
	route.Get("/getDeliveryReportApi", api.BulkSmsBdDLR)
	route.Post("/getDeliveryReportApi", api.BulkSmsBdDLR)
	route.Get("/v1/smsapi", api.BulkSmsBdSend)
	route.Post("/v1/smsapi", api.BulkSmsBdSend)
	route.Get("/v1/getBalanceApi", api.BulkSmsBdBalance)

	// SmsPanel compat v2/v3.
	route.Get("/v2/SendSMS", api.SmsPanelSend)
	route.Post("/v2/SendSMS", api.SmsPanelSend)
	route.Get("/v2/SendBulkSMS", api.SmsPanelSend)
	route.Post("/v2/SendBulkSMS", api.SmsPanelSend)
	route.Get("/v2/Balance", api.SmsPanelBalance)
	route.Post("/v2/Balance", api.SmsPanelBalance)
	route.Get("/v2/SMS/Status", api.SmsPanelStatus)
	route.Get("/v2/MessageStatus", api.SmsPanelStatus)
	route.Get("/v3/SendSMS", api.SmsPanelSend)
	route.Post("/v3/SendSMS", api.SmsPanelSend)
	route.Get("/v3/SendBulkSMS", api.SmsPanelSend)
	route.Post("/v3/SendBulkSMS", api.SmsPanelSend)

	// WHMCS provisioning (Bearer API-key operator auth).
	route.Get("/whmcs/ping", api.WhmcsPing)
	route.Get("/whmcs/resources", api.WhmcsResources)
	route.Get("/whmcs/accounts/lookup", api.WhmcsLookup)
	route.Post("/whmcs/accounts", api.WhmcsProvision)
	route.Get("/whmcs/accounts/{userId}", api.WhmcsShow)
	route.Post("/whmcs/accounts/{userId}/credit", api.WhmcsCredit)
	route.Post("/whmcs/accounts/{userId}/suspend", api.WhmcsSuspend)
	route.Post("/whmcs/accounts/{userId}/unsuspend", api.WhmcsUnsuspend)
	route.Post("/whmcs/accounts/{userId}/terminate", api.WhmcsTerminate)
	route.Put("/whmcs/accounts/{userId}/package", api.WhmcsPackage)
	route.Put("/whmcs/accounts/{userId}/password", api.WhmcsPassword)
	route.Post("/sso/token", api.WhmcsSSOToken)

	// Incoming SMS webhook -> inbox.
	route.Get("/incoming", api.Incoming)
	route.Post("/incoming", api.Incoming)
	route.Get("/v1/smsapimany", api.BulkSmsBdSend)
	route.Post("/v1/smsapimany", api.BulkSmsBdSend)
	route.Post("/v1/getBalanceApi", api.BulkSmsBdBalance)
	route.Get("/v1/getDeliveryReportApi", api.BulkSmsBdDLR)
	route.Post("/v1/getDeliveryReportApi", api.BulkSmsBdDLR)
	route.Get("/v1/send-sms", api.SendMessage)
	route.Post("/v1/send-sms", api.SendMessage)
	route.Get("/v1/check-balance", api.CheckBalance)
	route.Post("/v1/check-balance", api.CheckBalance)
	route.Get("/v1/incoming-sms", api.Incoming)
	route.Post("/v1/incoming-sms", api.Incoming)
	route.Get("/v1/inbox/webhook", api.Incoming)
	route.Post("/v1/inbox/webhook", api.Incoming)
	route.Get("/v1/gateways/balances", api.GatewayBalances)
	route.Get("/v1/gateways/{id}/balance", api.GatewayBalance)
	route.Get("/v2/SenderId", api.SmsPanelSenderIDs)
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
