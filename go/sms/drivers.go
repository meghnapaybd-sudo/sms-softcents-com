package sms

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Real SMS gateway drivers, structured after the live PHP classes in
// app/SmsGateways (AnbernetSms, WhiteInfoBDSms, SysSms, PanelSms) plus
// Twilio. Safety contract, same as the rest of the app:
//
//   - The default gateway is always MockGateway; nothing here runs unless
//     a driver is explicitly selected AND fully configured AND live
//     sending is explicitly enabled (see GatewayFromConfig).
//   - A driver with missing credentials fails closed at construction:
//     NewDriver returns an error and the caller substitutes
//     DisabledGateway, so a half-configured provider can never send.
//   - Credentials come from environment variables only (see
//     ConfigFromEnv; per-gateway DB params may only reference them via
//     "env:VAR_NAME", see services.ConfigFromParams); they are never
//     stored in the database, logged, or included in error messages.
//   - Tests exercise drivers against httptest servers only. No test may
//     point a driver at a real provider endpoint.

// Driver is a named Gateway implementation.
type Driver interface {
	Gateway
	Name() string
}

// DriverConfig carries one provider's settings. Which fields a driver
// needs is documented on NewDriver; unused fields are ignored.
type DriverConfig struct {
	// BaseURL is the provider API root (driver-specific default applies
	// when empty, except Sys/Panel which have no safe default).
	BaseURL string
	// Account is the Anbernet account / username.
	Account string
	// Password is the Anbernet password (alternative to Token/APIKey).
	Password string
	// Token is the Anbernet token (alternative to Password/APIKey).
	Token string
	// APIKey is the WhiteInfoBD bearer key, Sys apikey, Panel ApiKey, or
	// Anbernet api_key.
	APIKey string
	// SecretKey is the Sys secretkey.
	SecretKey string
	// ClientID is the Panel ClientId.
	ClientID string
	// TransType is the Anbernet transtype (default "T", transactional).
	TransType string
	// AccountSID and AuthToken are the Twilio credentials.
	AccountSID string
	AuthToken  string
	// From overrides the sender for Twilio (a Twilio number); when empty
	// the message's From (sender ID) is used. MessagingServiceSID, when
	// set, is sent instead of From.
	From                string
	MessagingServiceSID string
	// IncomingURL, IncomingMSISDN and IncomingPassword configure the
	// Anbernet incoming-message poll (PHP InboxService::syncAnbernet).
	// IncomingURL defaults to the provider's inmsg endpoint.
	IncomingURL      string
	IncomingMSISDN   string
	IncomingPassword string
	// Timeout bounds one provider HTTP call (default 30s, matching PHP).
	Timeout time.Duration
	// HTTPClient lets tests inject an httptest-backed client. Nil uses a
	// client with Timeout.
	HTTPClient *http.Client
}

func (c DriverConfig) client() *http.Client {
	if c.HTTPClient != nil {
		return c.HTTPClient
	}
	timeout := c.Timeout
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	return &http.Client{Timeout: timeout}
}

// ErrDriverNotConfigured marks a driver selected without the credentials
// it needs. Callers must fail closed (DisabledGateway), never fall back
// to sending through something else.
var ErrDriverNotConfigured = errors.New("sms: gateway driver is not configured")

// DriverNames lists the selectable SMS_GATEWAY values besides "mock".
func DriverNames() []string {
	return []string{"anbernet", "whiteinfobd", "sys", "panel", "twilio"}
}

// NewDriver builds the named driver, failing closed when its required
// credentials are missing:
//
//   - anbernet: Account + one of Password/Token/APIKey
//   - whiteinfobd: APIKey
//   - sys: BaseURL + APIKey + SecretKey
//   - panel (alias panelsms): BaseURL + APIKey + ClientID
//   - twilio: AccountSID + AuthToken
func NewDriver(name string, cfg DriverConfig) (Driver, error) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "anbernet":
		if cfg.Account == "" || (cfg.Password == "" && cfg.Token == "" && cfg.APIKey == "") {
			return nil, fmt.Errorf("%w: anbernet needs account and password/token/api_key", ErrDriverNotConfigured)
		}
		if cfg.BaseURL == "" {
			cfg.BaseURL = "https://rapi.anbernet.com:9978"
		}
		if cfg.TransType == "" {
			cfg.TransType = "T"
		}
		return &anbernetDriver{cfg: cfg}, nil
	case "whiteinfobd":
		if cfg.APIKey == "" {
			return nil, fmt.Errorf("%w: whiteinfobd needs api_key", ErrDriverNotConfigured)
		}
		if cfg.BaseURL == "" {
			cfg.BaseURL = "https://sms.whiteinfobd.com/api/v1/messages"
		}
		return &whiteInfoBDDriver{cfg: cfg}, nil
	case "sys":
		if cfg.BaseURL == "" || cfg.APIKey == "" || cfg.SecretKey == "" {
			return nil, fmt.Errorf("%w: sys needs api_url, apikey and secretkey", ErrDriverNotConfigured)
		}
		return &sysDriver{cfg: cfg}, nil
	case "panel", "panelsms":
		if cfg.BaseURL == "" || cfg.APIKey == "" || cfg.ClientID == "" {
			return nil, fmt.Errorf("%w: panel needs api_url, ApiKey and ClientId", ErrDriverNotConfigured)
		}
		return &panelDriver{cfg: cfg}, nil
	case "twilio":
		if cfg.AccountSID == "" || cfg.AuthToken == "" {
			return nil, fmt.Errorf("%w: twilio needs account SID and auth token", ErrDriverNotConfigured)
		}
		if cfg.BaseURL == "" {
			cfg.BaseURL = "https://api.twilio.com"
		}
		return &twilioDriver{cfg: cfg}, nil
	default:
		return nil, fmt.Errorf("%w: unknown driver %q", ErrDriverNotConfigured, name)
	}
}

// GatewayFromConfig resolves the SMS_GATEWAY selection to a Gateway:
//
//   - "" or "mock" → MockGateway (the default; never touches network)
//   - a known driver → that driver, but only when live sending is
//     explicitly enabled (SMS_GATEWAY_LIVE) and credentials are complete
//   - anything else, live disabled, or missing credentials →
//     DisabledGateway (fail closed)
//
// The returned string describes the selection for logging; it never
// contains credential values.
func GatewayFromConfig(name string, live bool, cfg DriverConfig) (Gateway, string) {
	name = strings.ToLower(strings.TrimSpace(name))
	if name == "" || name == "mock" {
		return &MockGateway{}, "mock"
	}
	if !live {
		return DisabledGateway{Name: name}, name + " (live sending disabled)"
	}
	driver, err := NewDriver(name, cfg)
	if err != nil {
		return DisabledGateway{Name: name}, name + " (not configured)"
	}
	return driver, name
}

// ConfigFromEnv reads driver credentials from environment variables via
// get (config.Env.String in the app, os.Getenv-shaped in tests). Only the
// selected driver's variables matter; reading the rest is harmless.
//
//	anbernet:    ANBERNET_API_URL, ANBERNET_ACCOUNT, ANBERNET_PASSWORD,
//	             ANBERNET_TOKEN, ANBERNET_API_KEY, ANBERNET_TRANSTYPE,
//	             ANBERNET_INCOMING_URL, ANBERNET_INCOMING_MSISDN,
//	             ANBERNET_INCOMING_PASSWORD
//	whiteinfobd: WHITEINFOBD_API_URL, WHITEINFOBD_API_KEY
//	sys:         SYS_API_URL, SYS_API_KEY, SYS_SECRET_KEY
//	panel:       PANEL_API_URL, PANEL_API_KEY, PANEL_CLIENT_ID
//	twilio:      TWILIO_API_URL, TWILIO_ACCOUNT_SID, TWILIO_AUTH_TOKEN,
//	             TWILIO_FROM, TWILIO_MESSAGING_SERVICE_SID
func ConfigFromEnv(name string, get func(string) string) DriverConfig {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "anbernet":
		return DriverConfig{
			BaseURL:          get("ANBERNET_API_URL"),
			Account:          get("ANBERNET_ACCOUNT"),
			Password:         get("ANBERNET_PASSWORD"),
			Token:            get("ANBERNET_TOKEN"),
			APIKey:           get("ANBERNET_API_KEY"),
			TransType:        get("ANBERNET_TRANSTYPE"),
			IncomingURL:      get("ANBERNET_INCOMING_URL"),
			IncomingMSISDN:   get("ANBERNET_INCOMING_MSISDN"),
			IncomingPassword: get("ANBERNET_INCOMING_PASSWORD"),
		}
	case "whiteinfobd":
		return DriverConfig{BaseURL: get("WHITEINFOBD_API_URL"), APIKey: get("WHITEINFOBD_API_KEY")}
	case "sys":
		return DriverConfig{
			BaseURL:   get("SYS_API_URL"),
			APIKey:    get("SYS_API_KEY"),
			SecretKey: get("SYS_SECRET_KEY"),
		}
	case "panel", "panelsms":
		return DriverConfig{
			BaseURL:  get("PANEL_API_URL"),
			APIKey:   get("PANEL_API_KEY"),
			ClientID: get("PANEL_CLIENT_ID"),
		}
	case "twilio":
		return DriverConfig{
			BaseURL:             get("TWILIO_API_URL"),
			AccountSID:          get("TWILIO_ACCOUNT_SID"),
			AuthToken:           get("TWILIO_AUTH_TOKEN"),
			From:                get("TWILIO_FROM"),
			MessagingServiceSID: get("TWILIO_MESSAGING_SERVICE_SID"),
		}
	default:
		return DriverConfig{}
	}
}

// postJSON sends payload as JSON and decodes the JSON response body into
// a generic value. Non-2xx is an error carrying only the status code and
// a truncated body (provider error text, never our credentials).
func postJSON(ctx context.Context, cfg DriverConfig, endpoint string, headers map[string]string, payload any) (any, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	return doJSON(cfg, req)
}

func doJSON(cfg DriverConfig, req *http.Request) (any, error) {
	resp, err := cfg.client().Do(req)
	if err != nil {
		return nil, fmt.Errorf("sms: gateway request failed: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("sms: gateway HTTP %d: %s", resp.StatusCode, truncate(string(body), 200))
	}
	var decoded any
	if len(bytes.TrimSpace(body)) > 0 {
		if err := json.Unmarshal(body, &decoded); err != nil {
			return nil, fmt.Errorf("sms: gateway returned non-JSON body: %s", truncate(string(body), 200))
		}
	}
	return decoded, nil
}

func truncate(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) > n {
		return s[:n] + "…"
	}
	return s
}

// asObject unwraps the tuple shape some providers return
// ([{...}, 200]) and returns the object, or nil.
func asObject(v any) map[string]any {
	if list, ok := v.([]any); ok && len(list) > 0 {
		v = list[0]
	}
	obj, _ := v.(map[string]any)
	return obj
}

func strField(obj map[string]any, keys ...string) string {
	for _, key := range keys {
		switch value := obj[key].(type) {
		case string:
			if value != "" {
				return value
			}
		case float64:
			return strings.TrimSuffix(strings.TrimRight(fmt.Sprintf("%f", value), "0"), ".")
		}
	}
	return ""
}

// --- Anbernet (PHP AnbernetSms::send) ---

type anbernetDriver struct{ cfg DriverConfig }

func (d *anbernetDriver) Name() string { return "anbernet" }

func (d *anbernetDriver) Send(ctx context.Context, msg Outbound) (Result, error) {
	number, err := NormalizeNumber(msg.To)
	if err != nil {
		return Result{}, err
	}
	sender := strings.TrimSpace(msg.From)
	if strings.HasPrefix(sender, "0") && isAllDigits(sender) {
		sender = "88" + sender
	}
	payload := map[string]any{
		"account":    d.cfg.Account,
		"senderid":   sender,
		"receivers":  []string{number},
		"msgdata":    msg.Body,
		"flashon":    false,
		"transtype":  d.cfg.TransType,
		"campaignId": "",
	}
	if d.cfg.Password != "" {
		payload["password"] = d.cfg.Password
	}
	if d.cfg.Token != "" {
		payload["token"] = d.cfg.Token
	}
	if d.cfg.APIKey != "" {
		payload["api_key"] = d.cfg.APIKey
	}
	endpoint := strings.TrimRight(d.cfg.BaseURL, "/") + "/api/v1/sendsms"
	decoded, err := postJSON(ctx, d.cfg, endpoint, nil, payload)
	if err != nil {
		return Result{}, err
	}
	obj := asObject(decoded)
	if obj == nil {
		return Result{}, errors.New("sms: anbernet returned an unexpected response")
	}
	if message := strField(obj, "message"); strings.Contains(strings.ToLower(message), "wrong credentials") {
		return Result{}, errors.New("sms: anbernet rejected the credentials")
	}
	providerID := ""
	if ids, ok := obj["messageids"].([]any); ok && len(ids) > 0 {
		if first, ok := ids[0].(map[string]any); ok {
			providerID = strField(first, "messageid")
		}
	}
	if providerID == "" {
		providerID = strField(obj, "messageid", "message_id")
	}
	success := strField(obj, "status") == "success" || providerID != ""
	if count, ok := obj["success_count"].(float64); ok && count > 0 {
		success = true
	}
	if !success {
		return Result{}, fmt.Errorf("sms: anbernet did not accept the message: %s",
			truncate(strField(obj, "message", "detail", "status"), 200))
	}
	return Result{ProviderID: providerID, Status: "sent"}, nil
}

// --- WhiteInfoBD (PHP WhiteInfoBDSms::send_message) ---

type whiteInfoBDDriver struct{ cfg DriverConfig }

func (d *whiteInfoBDDriver) Name() string { return "whiteinfobd" }

func (d *whiteInfoBDDriver) Send(ctx context.Context, msg Outbound) (Result, error) {
	number, err := NormalizeNumber(msg.To)
	if err != nil {
		return Result{}, err
	}
	sender := strings.TrimSpace(msg.From)
	if digits := digitsOnly(sender); digits != "" {
		sender = digits
	}
	if sender == "" {
		return Result{}, errors.New("sms: whiteinfobd needs a sender ID")
	}
	payload := map[string]any{
		"sender_id": sender,
		"numbers":   number,
		"mobile":    number,
		"body":      msg.Body,
		"message":   msg.Body,
		"masking":   sender,
	}
	headers := map[string]string{"Authorization": "Bearer " + d.cfg.APIKey}
	decoded, err := postJSON(ctx, d.cfg, d.cfg.BaseURL, headers, payload)
	if err != nil {
		return Result{}, err
	}
	obj := asObject(decoded)
	if obj == nil {
		return Result{}, errors.New("sms: whiteinfobd returned an unexpected response")
	}
	status := strings.ToLower(strField(obj, "status"))
	code := strField(obj, "code")
	if code != "1000" && status != "processing" && status != "success" && status != "sent" {
		return Result{}, fmt.Errorf("sms: whiteinfobd did not accept the message: %s",
			truncate(strField(obj, "message", "status"), 200))
	}
	return Result{
		ProviderID: strField(obj, "message_id", "messageid", "id", "campaign_id"),
		Status:     "sent",
	}, nil
}

// --- Sys / REVE (PHP SysSms::send_message) ---

type sysDriver struct{ cfg DriverConfig }

func (d *sysDriver) Name() string { return "sys" }

func (d *sysDriver) Send(ctx context.Context, msg Outbound) (Result, error) {
	number, err := NormalizeNumber(msg.To)
	if err != nil {
		return Result{}, err
	}
	callerID := strings.TrimSpace(msg.From)
	if callerID == "" {
		return Result{}, errors.New("sms: sys needs a caller ID (sender ID)")
	}
	base := strings.TrimRight(d.cfg.BaseURL, "/")
	base = strings.TrimSuffix(base, "/sendtext")
	payload := map[string]any{
		"apikey":         d.cfg.APIKey,
		"secretkey":      d.cfg.SecretKey,
		"callerID":       callerID,
		"toUser":         number,
		"messageContent": msg.Body,
	}
	decoded, err := postJSON(ctx, d.cfg, base+"/sendtext", nil, payload)
	if err != nil {
		return Result{}, err
	}
	obj := asObject(decoded)
	if obj == nil {
		return Result{}, errors.New("sms: sys returned an unexpected response")
	}
	// PHP: Status "0" means accepted.
	if strField(obj, "Status", "status") != "0" {
		return Result{}, fmt.Errorf("sms: sys did not accept the message: %s",
			truncate(strField(obj, "Message", "message", "Status", "status"), 200))
	}
	return Result{
		ProviderID: strField(obj, "MessageId", "message_id", "messageid", "id"),
		Status:     "sent",
	}, nil
}

// --- Panel (PHP PanelSms::send, SmsPanel v2 shape) ---

type panelDriver struct{ cfg DriverConfig }

func (d *panelDriver) Name() string { return "panel" }

func (d *panelDriver) Send(ctx context.Context, msg Outbound) (Result, error) {
	number, err := NormalizeNumber(msg.To)
	if err != nil {
		return Result{}, err
	}
	payload := map[string]any{
		"SenderId":      strings.TrimSpace(msg.From),
		"Is_Unicode":    Analyze(msg.Body).Encoding == EncodingUCS2,
		"Is_Flash":      false,
		"DataCoding":    "8",
		"SchedTime":     "",
		"GroupId":       "",
		"Message":       msg.Body,
		"MobileNumbers": number,
		"ApiKey":        d.cfg.APIKey,
		"ClientId":      d.cfg.ClientID,
	}
	decoded, err := postJSON(ctx, d.cfg, d.cfg.BaseURL, nil, payload)
	if err != nil {
		return Result{}, err
	}
	obj := asObject(decoded)
	if obj == nil {
		return Result{}, errors.New("sms: panel returned an unexpected response")
	}
	// SmsPanel envelope: errorCode 0 = success.
	if code := strField(obj, "errorCode", "ErrorCode"); code != "" && code != "0" {
		return Result{}, fmt.Errorf("sms: panel did not accept the message (errorCode %s): %s",
			code, truncate(strField(obj, "errorDescription", "ErrorDescription"), 200))
	}
	return Result{
		ProviderID: strField(obj, "message_id", "messageId", "MessageId", "id"),
		Status:     "sent",
	}, nil
}

// --- Twilio (Messages API; form-encoded, basic auth) ---

type twilioDriver struct{ cfg DriverConfig }

func (d *twilioDriver) Name() string { return "twilio" }

func (d *twilioDriver) Send(ctx context.Context, msg Outbound) (Result, error) {
	number, err := NormalizeNumber(msg.To)
	if err != nil {
		return Result{}, err
	}
	form := url.Values{}
	form.Set("To", "+"+number)
	form.Set("Body", msg.Body)
	switch {
	case d.cfg.MessagingServiceSID != "":
		form.Set("MessagingServiceSid", d.cfg.MessagingServiceSID)
	case d.cfg.From != "":
		form.Set("From", d.cfg.From)
	default:
		form.Set("From", strings.TrimSpace(msg.From))
	}
	endpoint := strings.TrimRight(d.cfg.BaseURL, "/") +
		"/2010-04-01/Accounts/" + url.PathEscape(d.cfg.AccountSID) + "/Messages.json"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint,
		strings.NewReader(form.Encode()))
	if err != nil {
		return Result{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	req.SetBasicAuth(d.cfg.AccountSID, d.cfg.AuthToken)
	decoded, err := doJSON(d.cfg, req)
	if err != nil {
		return Result{}, err
	}
	obj := asObject(decoded)
	if obj == nil {
		return Result{}, errors.New("sms: twilio returned an unexpected response")
	}
	sid := strField(obj, "sid")
	if sid == "" {
		return Result{}, fmt.Errorf("sms: twilio did not accept the message: %s",
			truncate(strField(obj, "message", "status"), 200))
	}
	status := strField(obj, "status")
	if status == "" {
		status = "sent"
	}
	return Result{ProviderID: sid, Status: status}, nil
}

func isAllDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func digitsOnly(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}
