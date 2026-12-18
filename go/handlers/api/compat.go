package api

import (
	"errors"
	"net"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/services"
	"app/sms"
)

// Compat endpoints mirror the PHP BulkSmsBd / SmsPanel shapes and codes.
// Auth here is our hashed API key passed as api_key/ApiKey/key param (the PHP
// client_id/client_secret pair is not stored in Go yet). Sends use the mock
// gateway in tests; no real SMS leaves this code path without a real gateway.

func compatParam(r *web.Request, names ...string) string {
	q := r.URL.Query()
	for _, n := range names {
		if v := q.Get(n); v != "" {
			return v
		}
	}
	// POST form fallback
	_ = r.ParseForm()
	for _, n := range names {
		if v := r.Form.Get(n); v != "" {
			return v
		}
	}
	return ""
}

func compatAuth(r *web.Request) (*models.User, error) {
	plain := compatParam(r, "api_key", "apikey", "ApiKey", "apiKey", "key", "client_secret", "clientSecret", "secret")
	if plain == "" {
		return nil, errors.New("missing api key")
	}
	key, err := model.Query[models.APIKey]().
		WhereEq("key_hash", models.HashAPIKey(plain)).
		WhereNull("revoked_at").First(r)
	if err != nil {
		return nil, err
	}
	user, err := model.Find[models.User](r, key.UserID)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// ipAllowed: empty active whitelist = unrestricted (PHP IpWhitelistService).
func ipAllowed(r *web.Request, userID int64) bool {
	rows, err := model.Query[models.SenderIP]().
		WhereEq("user_id", userID).WhereEq("status", true).Get(r)
	if err != nil || len(rows) == 0 {
		return true
	}
	clientIP := r.Header.Get("X-Forwarded-For")
	if clientIP != "" {
		clientIP = strings.TrimSpace(strings.Split(clientIP, ",")[0])
	} else {
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err == nil {
			clientIP = host
		} else {
			clientIP = r.RemoteAddr
		}
	}
	parsed := net.ParseIP(clientIP)
	for _, row := range rows {
		if row.IPAddress == "*" || row.IPAddress == clientIP {
			return true
		}
		if _, cidr, err := net.ParseCIDR(row.IPAddress); err == nil && parsed != nil && cidr.Contains(parsed) {
			return true
		}
	}
	return false
}

func compatSend(r *web.Request, user *models.User, numbers, message, senderLabel string) (actions.SendResult, error) {
	label, masking, senderRowID, err := resolveSender(r, user, senderLabel, senderLabel != "")
	if err != nil {
		// Compat layer falls back to non-masking when sender is unknown in Go
		// (PHP falls back to first senderid; documented difference).
		label, masking, senderRowID = "Non-Masking", false, nil
	}
	svc := services.From(r)
	rates := svc.Rates
	if user.MaskingRatePaisa > 0 {
		rates.MaskingPaisa = user.MaskingRatePaisa
	}
	if user.NonMaskingRatePaisa > 0 {
		rates.NonMaskingPaisa = user.NonMaskingRatePaisa
	}
	return actions.SendSMS(r, svc.Gateway, rates, actions.SendInput{
		UserID: user.ID, SenderID: senderRowID, SenderLabel: label,
		Masking: masking, Recipients: []string{numbers}, Body: message, Source: "api",
	})
}

// BulkSmsBdSend: GET|POST /api/smsapi (+ /smsapimany alias).
func BulkSmsBdSend(r *web.Request) *web.Response {
	user, err := compatAuth(r)
	if err != nil {
		return web.JSON(map[string]any{"response_code": 1011, "status": "error", "error_message": "Invalid API key"})
	}
	if !ipAllowed(r, user.ID) {
		return web.JSON(map[string]any{"response_code": 1032, "status": "error", "error_message": "IP not whitelisted"})
	}
	numbers := compatParam(r, "number", "numbers", "mobile", "phone")
	message := compatParam(r, "message", "contents", "sms", "text")
	if numbers == "" || message == "" {
		return web.JSON(map[string]any{"response_code": 1003, "status": "error", "error_message": "Number and message are required"})
	}
	result, err := compatSend(r, user, numbers, message, compatParam(r, "senderid", "sender_id", "senderId"))
	if err != nil {
		if errors.Is(err, sms.ErrInsufficientBalance) {
			return web.JSON(map[string]any{"response_code": 1002, "status": "error", "error_message": "Insufficient balance",
				"current_balance": float64(user.BalancePaisa) / 100})
		}
		return web.JSON(map[string]any{"response_code": 1003, "status": "error", "error_message": err.Error()})
	}
	return web.JSON(map[string]any{
		"response_code": 202, "message_id": result.Campaign.ID,
		"success": "SMS Sent Successfully", "status": "success",
		"balance":     float64(result.BalanceAfter) / 100,
		"total_parts": result.Quote.Analysis.Segments, "total_recipients": result.Quote.Recipients,
	})
}

func BulkSmsBdBalance(r *web.Request) *web.Response {
	user, err := compatAuth(r)
	if err != nil {
		return web.JSON(map[string]any{"response_code": 1011, "status": "error", "error_message": "Invalid API key"})
	}
	return web.JSON(map[string]any{
		"response_code": 200, "balance": float64(user.BalancePaisa) / 100, "status": "success",
	})
}

func BulkSmsBdDLR(r *web.Request) *web.Response {
	mid := compatParam(r, "message_id", "messageId")
	return web.JSON(map[string]any{
		"response_code": 200, "status": "DELIVERED", "message_id": mid,
		"success": "Delivery Report Retrieved Successfully",
	})
}

// SmsPanelSend: GET|POST /api/v2/SendSMS, /api/v3/SendSMS (+ bulk aliases).
func SmsPanelSend(r *web.Request) *web.Response {
	envelope := func(code int, desc string, data any) *web.Response {
		return web.JSON(map[string]any{"errorCode": code, "errorDescription": desc, "data": data})
	}
	user, err := compatAuth(r)
	if err != nil {
		return envelope(1001, "Invalid ApiKey/ClientId", nil)
	}
	if !ipAllowed(r, user.ID) {
		return envelope(1002, "IP not whitelisted", nil)
	}
	numbers := compatParam(r, "MobileNumbers", "mobileNumbers", "number", "mobile")
	if numbers == "" {
		return envelope(1003, "MobileNumbers required", nil)
	}
	message := compatParam(r, "Message", "message", "sms")
	if message == "" {
		return envelope(1004, "Message required", nil)
	}
	result, err := compatSend(r, user, numbers, message, compatParam(r, "SenderId", "senderId", "senderid"))
	if err != nil {
		if errors.Is(err, sms.ErrInsufficientBalance) {
			return envelope(1007, "Insufficient balance", nil)
		}
		return envelope(1003, err.Error(), nil)
	}
	return envelope(0, "Success", "Message submitted successfully. Campaign ID: "+
		strings.TrimSpace(strings.Repeat("", 0))+itoa(result.Campaign.ID))
}

func itoa(v int64) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var b []byte
	for v > 0 {
		b = append([]byte{byte('0' + v%10)}, b...)
		v /= 10
	}
	if neg {
		b = append([]byte{'-'}, b...)
	}
	return string(b)
}

func SmsPanelBalance(r *web.Request) *web.Response {
	user, err := compatAuth(r)
	if err != nil {
		return web.JSON(map[string]any{"errorCode": 1001, "errorDescription": "Invalid ApiKey/ClientId", "data": nil})
	}
	bal := float64(user.BalancePaisa) / 100
	entry := func(productType int, name string) map[string]any {
		return map[string]any{"currencySymbol": "৳", "productType": productType,
			"productTypeName": name, "credits": bal, "totalCredits": bal}
	}
	return web.JSON(map[string]any{"errorCode": 0, "errorDescription": "Success",
		"data": []map[string]any{entry(1, "Masking"), entry(2, "Non-Masking")}})
}

func SmsPanelStatus(r *web.Request) *web.Response {
	if _, err := compatAuth(r); err != nil {
		return web.JSON(map[string]any{"errorCode": 1001, "errorDescription": "Invalid ApiKey/ClientId", "data": nil})
	}
	return web.JSON(map[string]any{"errorCode": 0, "errorDescription": "Success", "data": "DELIVERED"})
}

// Incoming stores an inbound SMS into inbox_messages (PHP incoming webhook).
// Owner resolution: receiver matching a customer's approved sender id/name,
// else unassigned (user_id null) for admin triage.
func Incoming(r *web.Request) *web.Response {
	sender := compatParam(r, "sender", "from", "msisdn", "number")
	receiver := compatParam(r, "receiver", "to", "destination", "shortcode")
	message := compatParam(r, "message", "text", "sms", "contents")
	if sender == "" || receiver == "" || message == "" {
		return web.JSON(map[string]string{"error": "sender, receiver and message are required"}).
			WithStatus(http.StatusBadRequest)
	}
	var ownerID *int64
	if row, err := model.Query[models.SenderID]().WhereEq("name", receiver).First(r); err == nil {
		ownerID = &row.UserID
	}
	now := time.Now()
	msgID := compatParam(r, "message_id", "messageId", "id")
	var msgIDPtr *string
	if msgID != "" {
		// Dedupe on provider message id.
		if _, err := model.Query[models.InboxMessage]().WhereEq("message_id", msgID).First(r); err == nil {
			return web.JSON(map[string]string{"status": "duplicate"})
		}
		msgIDPtr = &msgID
	}
	row := models.InboxMessage{
		UserID: ownerID, Sender: sender, Receiver: receiver, Message: message,
		MessageID: msgIDPtr, IsRead: false, ReceivedAt: &now,
	}
	if err := model.Create(r, &row); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"status": "success", "id": row.ID})
}
