package sms

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Polling side of the gateway boundary: incoming-message sync (PHP
// InboxService::syncAnbernet), provider balance checks (PHP
// *Sms::check_balance) and delivery-status polling (PHP
// AnbernetSms::check_dlr / Sys getstatus / CronSmsStatusController).
//
// Same safety contract as sending: the default is MockGateway (no
// network), DisabledGateway fails closed, and real drivers only poll
// when the caller resolved them as live-enabled and configured (see
// services.ResolveGateway). Tests use httptest servers only.

// ErrPollUnsupported marks a driver with no such provider API (e.g.
// WhiteInfoBD has no incoming/DLR poll endpoint in the PHP app; those
// arrive by webhook). Callers must treat it as "nothing to poll", never
// as success.
var ErrPollUnsupported = errors.New("sms: gateway driver does not support this poll")

// IncomingMessage is one inbound SMS fetched from a provider inbox.
type IncomingMessage struct {
	ProviderID string
	Sender     string
	Receiver   string
	Body       string
	ReceivedAt time.Time // zero = unknown, caller stamps now
	// Raw is the provider's JSON object for this message, kept for audit.
	Raw json.RawMessage
}

// InboxPoller fetches incoming messages from a provider (Anbernet only
// in the PHP app).
type InboxPoller interface {
	PollIncoming(ctx context.Context) ([]IncomingMessage, error)
}

// BalanceResult mirrors the PHP check_balance array shape. BalanceTaka
// is nil when the provider only confirms connectivity (Anbernet API-key
// auth, Sys handshake) without a numeric balance.
type BalanceResult struct {
	Success     bool
	BalanceTaka *float64
	Currency    string
	Formatted   string
	Message     string
}

// BalanceChecker reads the provider account balance (read-only; never
// sends, never deducts).
type BalanceChecker interface {
	CheckBalance(ctx context.Context) (BalanceResult, error)
}

// DLRPoller fetches delivery reports for provider message IDs.
type DLRPoller interface {
	PollDLR(ctx context.Context, providerIDs []string) ([]DLR, error)
}

// Poller is a gateway that supports every poll operation. MockGateway
// and DisabledGateway implement it; real drivers implement the subset
// their provider API supports.
type Poller interface {
	InboxPoller
	BalanceChecker
	DLRPoller
}

var (
	_ Poller = (*MockGateway)(nil)
	_ Poller = DisabledGateway{}
)

// --- Mock / disabled ---

// PollIncoming returns the messages seeded on the mock (none by
// default). It never touches the network.
func (g *MockGateway) PollIncoming(_ context.Context) ([]IncomingMessage, error) {
	if g.PollErr != nil {
		return nil, g.PollErr
	}
	return append([]IncomingMessage(nil), g.Incoming...), nil
}

func (g *MockGateway) CheckBalance(_ context.Context) (BalanceResult, error) {
	if g.PollErr != nil {
		return BalanceResult{}, g.PollErr
	}
	if g.Balance != nil {
		return *g.Balance, nil
	}
	return BalanceResult{
		Success: true, Currency: "BDT", Formatted: "Mock",
		Message: "Mock gateway: no provider balance.",
	}, nil
}

func (g *MockGateway) PollDLR(_ context.Context, providerIDs []string) ([]DLR, error) {
	if g.PollErr != nil {
		return nil, g.PollErr
	}
	if g.DLRs != nil {
		return append([]DLR(nil), g.DLRs...), nil
	}
	// Default mock behaviour: everything accepted is still just "sent";
	// the mock never claims delivery.
	dlrs := make([]DLR, 0, len(providerIDs))
	for _, id := range providerIDs {
		dlrs = append(dlrs, DLR{Driver: "mock", ProviderID: id, Status: "sent", RawStatus: "sent"})
	}
	return dlrs, nil
}

func (g DisabledGateway) pollErr() error {
	return fmt.Errorf("sms: gateway %q is not live-enabled/configured; polling is disabled", g.Name)
}

func (g DisabledGateway) PollIncoming(_ context.Context) ([]IncomingMessage, error) {
	return nil, g.pollErr()
}

func (g DisabledGateway) CheckBalance(_ context.Context) (BalanceResult, error) {
	return BalanceResult{}, g.pollErr()
}

func (g DisabledGateway) PollDLR(_ context.Context, _ []string) ([]DLR, error) {
	return nil, g.pollErr()
}

// --- shared HTTP helpers ---

func getJSON(ctx context.Context, cfg DriverConfig, endpoint string, headers map[string]string, query url.Values) (any, error) {
	if len(query) > 0 {
		sep := "?"
		if strings.Contains(endpoint, "?") {
			sep = "&"
		}
		endpoint += sep + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	return doJSON(cfg, req)
}

// numField reads a numeric field that providers send as either a JSON
// number or a numeric string.
func numField(obj map[string]any, keys ...string) (float64, bool) {
	for _, key := range keys {
		switch value := obj[key].(type) {
		case float64:
			return value, true
		case string:
			if n, err := strconv.ParseFloat(strings.TrimSpace(value), 64); err == nil {
				return n, true
			}
		}
	}
	return 0, false
}

func balanceOK(amount float64, currency, message string) BalanceResult {
	if currency == "" {
		currency = "BDT"
	}
	return BalanceResult{
		Success: true, BalanceTaka: &amount, Currency: currency,
		Formatted: fmt.Sprintf("৳%.2f", amount), Message: message,
	}
}

func balanceConnected(formatted, message string) BalanceResult {
	return BalanceResult{
		Success: true, Currency: "BDT", Formatted: formatted, Message: message,
	}
}

func balanceErr(formatted, message string) BalanceResult {
	return BalanceResult{Success: false, Formatted: formatted, Message: message}
}

// --- Anbernet: incoming sync, balance, DLR (PHP parity) ---

var _ Poller = (*anbernetDriver)(nil)

// PollIncoming mirrors PHP InboxService::syncAnbernet: GET (POST on
// failure) {incoming_url} with account/portal_password/msisdn/
// incoming_password, then map messages[] senderid/destaddr/message/
// messageid/arrivaldate. Fail-closed without account or incoming
// password — the PHP 'secret' fallback default is deliberately not
// reproduced.
func (d *anbernetDriver) PollIncoming(ctx context.Context) ([]IncomingMessage, error) {
	if d.cfg.Account == "" {
		return nil, fmt.Errorf("%w: anbernet account is not configured", ErrDriverNotConfigured)
	}
	if d.cfg.IncomingPassword == "" {
		return nil, fmt.Errorf("%w: anbernet incoming_password is not configured", ErrDriverNotConfigured)
	}
	endpoint := d.cfg.IncomingURL
	if endpoint == "" {
		endpoint = "https://inmsg.anbernet.com/api/incoming/messages"
	}
	payload := map[string]any{
		"account":           d.cfg.Account,
		"portal_password":   d.cfg.Password,
		"msisdn":            d.cfg.IncomingMSISDN,
		"incoming_password": d.cfg.IncomingPassword,
	}
	query := url.Values{}
	for k, v := range payload {
		query.Set(k, fmt.Sprint(v))
	}
	decoded, err := getJSON(ctx, d.cfg, endpoint, nil, query)
	if err != nil {
		// PHP retries as POST when GET fails.
		decoded, err = postJSON(ctx, d.cfg, endpoint, nil, payload)
		if err != nil {
			return nil, err
		}
	}
	obj := asObject(decoded)
	if obj == nil {
		return nil, errors.New("sms: anbernet incoming returned an unexpected response")
	}
	rawList, _ := obj["messages"].([]any)
	messages := make([]IncomingMessage, 0, len(rawList))
	for _, item := range rawList {
		msg, ok := item.(map[string]any)
		if !ok {
			continue
		}
		from := strField(msg, "senderid", "from", "sender")
		body := strField(msg, "message", "text", "body")
		if from == "" || body == "" {
			continue
		}
		raw, _ := json.Marshal(msg)
		incoming := IncomingMessage{
			ProviderID: strField(msg, "messageid", "id"),
			Sender:     from,
			Receiver:   firstNonEmpty(strField(msg, "destaddr", "msisdn", "receiver", "to"), d.cfg.IncomingMSISDN),
			Body:       body,
			Raw:        raw,
		}
		if arrival := strField(msg, "arrivaldate", "received_at", "date"); arrival != "" {
			incoming.ReceivedAt = parseProviderTime(arrival)
		}
		messages = append(messages, incoming)
	}
	return messages, nil
}

// CheckBalance mirrors PHP AnbernetSms::check_balance. The balance
// endpoint strictly needs portal password + token; API-key-only auth
// reports "Active (API Key)" without a network call, exactly like PHP.
func (d *anbernetDriver) CheckBalance(ctx context.Context) (BalanceResult, error) {
	if d.cfg.Account == "" {
		return balanceErr("Config Error", "Account username is required."), nil
	}
	if d.cfg.APIKey == "" && (d.cfg.Password == "" || d.cfg.Token == "") {
		return balanceErr("Config Error", "Provide either API Key OR Password + Token."), nil
	}
	if d.cfg.APIKey != "" && (d.cfg.Password == "" || d.cfg.Token == "") {
		return balanceConnected("Active (API Key)",
			"Connected via API Key. (Numeric balance check requires Portal Password & Token)"), nil
	}
	payload := map[string]any{"account": d.cfg.Account}
	if d.cfg.Password != "" {
		payload["password"] = d.cfg.Password
	}
	if d.cfg.Token != "" {
		payload["token"] = d.cfg.Token
	}
	if d.cfg.APIKey != "" {
		payload["api_key"] = d.cfg.APIKey
	}
	endpoint := strings.TrimRight(d.cfg.BaseURL, "/") + "/api/v1/balance"
	decoded, err := postJSON(ctx, d.cfg, endpoint, nil, payload)
	if err != nil {
		return BalanceResult{}, err
	}
	obj := asObject(decoded)
	if obj == nil {
		return balanceErr("Error", "Anbernet returned an unexpected balance response."), nil
	}
	// { "Balance Status": "demo:1250.50000000" }
	if status := strField(obj, "Balance Status"); status != "" {
		parts := strings.Split(status, ":")
		if amount, err := strconv.ParseFloat(strings.TrimSpace(parts[len(parts)-1]), 64); err == nil {
			return balanceOK(amount, "BDT", "Balance retrieved successfully from Anbernet."), nil
		}
	}
	if amount, ok := numField(obj, "balance"); ok {
		return balanceOK(amount, "BDT", "Balance retrieved successfully."), nil
	}
	if message := strField(obj, "message", "detail"); message != "" {
		lower := strings.ToLower(message)
		switch {
		case strings.Contains(lower, "too many failed attempts"), strings.Contains(lower, "banned"):
			return balanceErr("IP Banned", message), nil
		case strings.Contains(lower, "wrong credentials"), strings.Contains(lower, "unauthorized"):
			return balanceErr("Auth Error", message), nil
		default:
			return balanceErr("Error", message), nil
		}
	}
	return balanceConnected("Connected", "Gateway authenticated successfully."), nil
}

// PollDLR mirrors PHP AnbernetSms::check_dlr (POST /api/v1/dlrcheck),
// one call per message ID. Unknown statuses normalize to "queued" so a
// poll can never falsely claim delivery.
func (d *anbernetDriver) PollDLR(ctx context.Context, providerIDs []string) ([]DLR, error) {
	endpoint := strings.TrimRight(d.cfg.BaseURL, "/") + "/api/v1/dlrcheck"
	dlrs := make([]DLR, 0, len(providerIDs))
	for _, id := range providerIDs {
		payload := map[string]any{"account": d.cfg.Account, "messageid": id}
		if d.cfg.Password != "" {
			payload["password"] = d.cfg.Password
		}
		if d.cfg.Token != "" {
			payload["token"] = d.cfg.Token
		}
		if d.cfg.APIKey != "" {
			payload["api_key"] = d.cfg.APIKey
		}
		decoded, err := postJSON(ctx, d.cfg, endpoint, nil, payload)
		if err != nil {
			return dlrs, err
		}
		obj := dlrObject(decoded, id)
		if obj == nil {
			continue
		}
		raw := strField(obj, "dlr_status", "status", "Status", "delivery_status", "status_value")
		dlrs = append(dlrs, DLR{
			Driver: "anbernet", ProviderID: id,
			Status: normalizeDLRStatus("anbernet", raw), RawStatus: raw,
			Recipient: strField(obj, "msisdn", "number", "destaddr"),
		})
	}
	return dlrs, nil
}

// dlrObject unwraps a DLR response that may be one object, a list of
// objects (pick the one naming id), or a {data: ...} envelope.
func dlrObject(decoded any, id string) map[string]any {
	if obj := asObject(decoded); obj != nil {
		if inner, ok := obj["data"]; ok {
			if unwrapped := dlrObject(inner, id); unwrapped != nil {
				return unwrapped
			}
		}
		return obj
	}
	if list, ok := decoded.([]any); ok {
		var first map[string]any
		for _, item := range list {
			obj, ok := item.(map[string]any)
			if !ok {
				continue
			}
			if first == nil {
				first = obj
			}
			if strField(obj, "messageid", "message_id", "MessageId", "id") == id {
				return obj
			}
		}
		return first
	}
	return nil
}

// --- WhiteInfoBD: balance only (incoming/DLR arrive by webhook) ---

var _ BalanceChecker = (*whiteInfoBDDriver)(nil)

// CheckBalance mirrors PHP WhiteInfoBDSms::check_balance:
// GET {base}/api/v1/balance with bearer key.
func (d *whiteInfoBDDriver) CheckBalance(ctx context.Context) (BalanceResult, error) {
	if d.cfg.APIKey == "" {
		return balanceErr("Config Error", "WhiteInfoBD API Key is missing."), nil
	}
	base := d.cfg.BaseURL
	if i := strings.Index(strings.ToLower(base), "/api/v1"); i >= 0 {
		base = base[:i]
	}
	endpoint := strings.TrimRight(base, "/") + "/api/v1/balance"
	headers := map[string]string{"Authorization": "Bearer " + d.cfg.APIKey}
	decoded, err := getJSON(ctx, d.cfg, endpoint, headers, url.Values{"api_key": {d.cfg.APIKey}})
	if err != nil {
		return BalanceResult{}, err
	}
	obj := asObject(decoded)
	if obj == nil {
		return balanceErr("Error", "WhiteInfoBD returned an unexpected balance response."), nil
	}
	amount, ok := numField(obj, "balance")
	if !ok {
		if message := strField(obj, "message"); message != "" {
			return balanceErr("Error", message), nil
		}
		return balanceErr("Error", "WhiteInfoBD balance response had no balance."), nil
	}
	return balanceOK(amount, strField(obj, "currency"),
		firstNonEmpty(strField(obj, "message"), "Balance retrieved successfully.")), nil
}

// --- Sys / REVE: balance handshake + DLR via getstatus ---

var (
	_ BalanceChecker = (*sysDriver)(nil)
	_ DLRPoller      = (*sysDriver)(nil)
)

func (d *sysDriver) getStatus(ctx context.Context, messageID string) (map[string]any, error) {
	base := strings.TrimSuffix(strings.TrimRight(d.cfg.BaseURL, "/"), "/sendtext")
	query := url.Values{
		"apikey":    {d.cfg.APIKey},
		"secretkey": {d.cfg.SecretKey},
		"messageid": {messageID},
	}
	decoded, err := getJSON(ctx, d.cfg, base+"/getstatus", nil, query)
	if err != nil {
		return nil, err
	}
	obj := asObject(decoded)
	if obj == nil {
		return nil, errors.New("sms: sys returned an unexpected status response")
	}
	return obj, nil
}

// CheckBalance mirrors the PHP SysSms::check_balance getstatus
// handshake (the REVE portal JSP numeric balance needs a client ID the
// Go config does not carry yet, so this reports connectivity only).
func (d *sysDriver) CheckBalance(ctx context.Context) (BalanceResult, error) {
	if d.cfg.APIKey == "" || d.cfg.SecretKey == "" {
		return balanceErr("Config Error", "ApiKey or SecretKey is missing."), nil
	}
	obj, err := d.getStatus(ctx, "0")
	if err != nil {
		return BalanceResult{}, err
	}
	switch strField(obj, "Status", "status") {
	case "0", "4", "114", "REJECTD":
		// "114"/REJECTD with a dummy messageid means authenticated.
		return balanceConnected("Connected",
			"Gateway API online & authenticated successfully."), nil
	case "109":
		return balanceErr("Auth Error", "Invalid API key or Secret key."), nil
	default:
		return balanceErr("Offline", firstNonEmpty(
			strField(obj, "Message", "message"), "Gateway status check failed.")), nil
	}
}

// PollDLR reads each message's status from getstatus. Only the codes
// the app already understands map to a state ("4" delivered, "0"
// accepted); anything else stays "queued" rather than guessing.
func (d *sysDriver) PollDLR(ctx context.Context, providerIDs []string) ([]DLR, error) {
	dlrs := make([]DLR, 0, len(providerIDs))
	for _, id := range providerIDs {
		obj, err := d.getStatus(ctx, id)
		if err != nil {
			return dlrs, err
		}
		raw := strField(obj, "Status", "status")
		if raw == "109" {
			return dlrs, errors.New("sms: sys rejected the credentials during DLR poll")
		}
		dlrs = append(dlrs, DLR{
			Driver: "sys", ProviderID: id,
			Status: normalizeDLRStatus("sys", raw), RawStatus: raw,
		})
	}
	return dlrs, nil
}

// --- Panel: balance only ---

var _ BalanceChecker = (*panelDriver)(nil)

var numericPattern = regexp.MustCompile(`[0-9]+(?:\.[0-9]+)?`)

// CheckBalance mirrors PHP PanelSms::check_balance:
// GET {base}/api/v2/Balance?ApiKey&ClientId, Data[0].Credits.
func (d *panelDriver) CheckBalance(ctx context.Context) (BalanceResult, error) {
	if d.cfg.APIKey == "" || d.cfg.ClientID == "" {
		return balanceErr("Config Error", "ApiKey or ClientId is missing."), nil
	}
	base := d.cfg.BaseURL
	if i := strings.Index(strings.ToLower(base), "/api/v2"); i >= 0 {
		base = base[:i]
	}
	endpoint := strings.TrimRight(base, "/") + "/api/v2/Balance"
	query := url.Values{"ApiKey": {d.cfg.APIKey}, "ClientId": {d.cfg.ClientID}}
	decoded, err := getJSON(ctx, d.cfg, endpoint, nil, query)
	if err != nil {
		return BalanceResult{}, err
	}
	obj := asObject(decoded)
	if obj == nil {
		return balanceErr("Error", "Panel returned an unexpected balance response."), nil
	}
	if code := strField(obj, "ErrorCode", "errorCode"); code != "" && code != "0" {
		return balanceErr("Error", firstNonEmpty(
			strField(obj, "ErrorDescription", "errorDescription"),
			"Failed to retrieve balance.")), nil
	}
	if data, ok := obj["Data"].([]any); ok && len(data) > 0 {
		if first, ok := data[0].(map[string]any); ok {
			if amount, ok := numField(first, "Credits", "credits", "Balance"); ok {
				return balanceOK(amount, "BDT", "Balance retrieved successfully."), nil
			}
			// Credits may arrive as "৳13643.505380".
			if match := numericPattern.FindString(strField(first, "Credits", "credits")); match != "" {
				if amount, err := strconv.ParseFloat(match, 64); err == nil {
					return balanceOK(amount, "BDT", "Balance retrieved successfully."), nil
				}
			}
		}
	}
	return balanceErr("Error", "Panel balance response had no credits."), nil
}

// --- Twilio: no PHP parity poll endpoints; fail closed as unsupported
// rather than inventing API calls. (Twilio DLR/incoming are webhooks.) ---

func (d *twilioDriver) CheckBalance(_ context.Context) (BalanceResult, error) {
	return BalanceResult{}, fmt.Errorf("%w: twilio balance", ErrPollUnsupported)
}

func (d *twilioDriver) PollDLR(_ context.Context, _ []string) ([]DLR, error) {
	return nil, fmt.Errorf("%w: twilio dlr poll (use webhook)", ErrPollUnsupported)
}

func (d *twilioDriver) PollIncoming(_ context.Context) ([]IncomingMessage, error) {
	return nil, fmt.Errorf("%w: twilio incoming poll (use webhook)", ErrPollUnsupported)
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

// parseProviderTime accepts the timestamp shapes providers send; an
// unparseable value yields zero (caller stamps now) instead of failing
// the whole sync.
func parseProviderTime(raw string) time.Time {
	raw = strings.TrimSpace(raw)
	for _, layout := range []string{
		time.RFC3339, "2006-01-02 15:04:05", "2006-01-02T15:04:05",
		"2006/01/02 15:04:05", "02-01-2006 15:04:05",
	} {
		if parsed, err := time.ParseInLocation(layout, raw, time.Local); err == nil {
			return parsed
		}
	}
	return time.Time{}
}
