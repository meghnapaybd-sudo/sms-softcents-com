package api

import (
	"errors"
	"net/http"
	"strconv"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/sms"
)

// Compat aliases completing the PHP surface (checklist §6): SmsPanel
// GET /api/v2/SenderId, the native send-message/check-balance URLs
// (root + /api/v1/send-sms, /api/v1/check-balance), incoming aliases
// (existing Incoming handler, new routes), and the SMS-gateway balance
// API (GET /api/v1/gateways/balances, /api/v1/gateways/{id}/balance).
// v1 BulkSmsBd smsapimany/balance/DLR reuse the existing
// BulkSmsBdSend/Balance/DLR handlers via new route lines only.

// SmsPanelSenderIDs: GET /api/v2/SenderId. PHP returned the account's
// senderids with a gateway assigned, hardcoding senderIdType=2,
// isDefault=true, status=1. Go returns approved sender IDs with truthful
// type (1=masking, 2=non-masking, matching SmsPanelBalance productType)
// and isDefault on the first entry only.
func SmsPanelSenderIDs(r *web.Request) *web.Response {
	user, err := compatAuth(r)
	if err != nil {
		return web.JSON(map[string]any{"errorCode": 1001,
			"errorDescription": "Invalid ApiKey or ClientId", "data": nil})
	}
	rows, err := model.Query[models.SenderID]().
		WhereEq("user_id", user.ID).WhereEq("status", "approved").
		OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	data := make([]map[string]any, 0, len(rows))
	for i, row := range rows {
		senderType := 2
		if row.Masking {
			senderType = 1
		}
		data = append(data, map[string]any{
			"senderId": row.Name, "senderIdType": senderType,
			"isDefault": i == 0, "status": 1,
		})
	}
	return web.JSON(map[string]any{"errorCode": 0,
		"errorDescription": "Success", "data": data})
}

// nativeError mirrors the PHP SoftcentsSmsApi/BalanceCheck envelope.
func nativeError(status, code int, errCode, message string) *web.Response {
	return web.JSON(map[string]any{
		"status": status, "response_code": code, "error_code": errCode,
		"success": false, "message": message,
	}).WithStatus(status)
}

// ipNotAllowed mirrors the PHP envelope, which included client_ip so
// integrators can whitelist the exact address the server saw.
func ipNotAllowed(r *web.Request) *web.Response {
	return web.JSON(map[string]any{
		"status": 403, "response_code": 1002, "error_code": "IP_NOT_ALLOWED",
		"success": false, "message": "IP not whitelisted.",
		"client_ip": clientIPOf(r),
	}).WithStatus(http.StatusForbidden)
}

// SendMessage: GET|POST /send-message and /api/v1/send-sms
// (PHP SoftcentsSmsApiController). Parameter aliases match PHP.
func SendMessage(r *web.Request) *web.Response {
	user, err := compatAuth(r)
	if err != nil {
		return nativeError(http.StatusUnauthorized, 1001, "AUTH_FAILED",
			"User not found or invalid credentials.")
	}
	if !ipAllowed(r, user.ID) {
		return ipNotAllowed(r)
	}
	numbers := compatParam(r, "numbers", "mobile", "MobileNumbers", "msisdn", "phone", "number")
	message := compatParam(r, "contents", "message", "Message", "msg", "sms", "text")
	if numbers == "" || message == "" {
		return nativeError(http.StatusUnprocessableEntity, 1003, "VALIDATION_ERROR",
			"Numbers and message are required.")
	}
	result, err := compatSend(r, user, numbers, message,
		compatParam(r, "senderId", "SenderId", "sender_id", "senderid", "masking"))
	if err != nil {
		if errors.Is(err, sms.ErrInsufficientBalance) {
			return nativeError(http.StatusPaymentRequired, 1005, "INSUFFICIENT_BALANCE",
				"You don't have enough balance. Please recharge now.")
		}
		return nativeError(http.StatusBadRequest, 1006, "INVALID_NUMBER", err.Error())
	}
	return web.JSON(map[string]any{
		"status": 200, "response_code": 1000, "error_code": "SUCCESS",
		"success": true, "message": "SMS sent successfully.",
		"message_id": result.Campaign.ID,
		"balance":    float64(result.BalanceAfter) / 100,
	})
}

// CheckBalance: GET|POST /check-balance and /api/v1/check-balance
// (PHP BalanceCheckController shape).
func CheckBalance(r *web.Request) *web.Response {
	user, err := compatAuth(r)
	if err != nil {
		return nativeError(http.StatusUnauthorized, 1001, "AUTH_FAILED",
			"User not found. Please provide valid credentials.")
	}
	if !ipAllowed(r, user.ID) {
		return ipNotAllowed(r)
	}
	return web.JSON(map[string]any{
		"status": 200, "response_code": 1000, "error_code": "SUCCESS",
		"success": true, "balance": float64(user.BalancePaisa) / 100,
		"currency": "BDT", "message": "Balance retrieved successfully.",
	})
}

// GatewayBalances: GET /api/v1/gateways/balances (PHP
// SmsGatewayController@checkAllBalances). Read-only: it reports the last
// polled balance stored on each sms_gateways row and never calls a
// provider (mock-safe). PHP exposed this unauthenticated; Go requires an
// admin account's API key — a deliberate security deviation, since
// provider balances are operator information.
func GatewayBalances(r *web.Request) *web.Response {
	if resp := requireAdminAPIKey(r); resp != nil {
		return resp
	}
	rows, err := model.Query[models.SmsGateway]().
		WhereEq("status", true).OrderBy("priority").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	gateways := map[string]any{}
	for _, row := range rows {
		gateways[strconv.FormatInt(row.ID, 10)] = gatewayBalanceEntry(row)
	}
	return web.JSON(map[string]any{"success": true, "gateways": gateways})
}

// GatewayBalance: GET /api/v1/gateways/{id}/balance.
func GatewayBalance(r *web.Request) *web.Response {
	if resp := requireAdminAPIKey(r); resp != nil {
		return resp
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return web.JSON(map[string]any{"success": false,
			"message": "invalid gateway id"}).WithStatus(http.StatusBadRequest)
	}
	row, err := model.Find[models.SmsGateway](r, id)
	if err != nil {
		return web.JSON(map[string]any{"success": false,
			"message": "gateway not found"}).WithStatus(http.StatusNotFound)
	}
	return web.JSON(gatewayBalanceEntry(row))
}

func requireAdminAPIKey(r *web.Request) *web.Response {
	user, err := compatAuth(r)
	if err != nil {
		return web.JSON(map[string]any{"success": false,
			"message": "unauthorized"}).WithStatus(http.StatusUnauthorized)
	}
	if !user.IsAdmin() {
		return web.JSON(map[string]any{"success": false,
			"message": "admin API key required"}).WithStatus(http.StatusForbidden)
	}
	return nil
}

func gatewayBalanceEntry(row models.SmsGateway) map[string]any {
	entry := map[string]any{
		"id": row.ID, "name": row.Name, "driver": row.Driver,
		"balance": nil, "balance_paisa": nil,
		"status": "unknown", "checked_at": nil,
	}
	if row.LastBalancePaisa != nil {
		entry["balance_paisa"] = *row.LastBalancePaisa
		entry["balance"] = float64(*row.LastBalancePaisa) / 100
	}
	if row.LastBalanceStatus != nil && *row.LastBalanceStatus != "" {
		entry["status"] = *row.LastBalanceStatus
	}
	if row.LastBalanceAt != nil {
		entry["checked_at"] = row.LastBalanceAt
	}
	return entry
}
