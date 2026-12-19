package services

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"go.laravel.com/model"

	"app/models"
	"app/sms"
)

// Per-gateway DB config selection (PHP smsgateways table), with env
// fallback. Resolution order for a poll/send gateway:
//
//  1. SMS_GATEWAY=mock (or empty): MockGateway, DB is never consulted
//     and no network call can happen. This stays the default.
//  2. An explicit sms_gateways row (sender's gateway_id), else the
//     active row matching SMS_GATEWAY's driver, else the highest
//     priority active row. Its params JSON supplies per-gateway config;
//     each field falls back to the driver's env vars when absent.
//  3. No DB row (or DB unavailable): the boot-time env selection.
//
// Live sending/polling still requires SMS_GATEWAY_LIVE=true and complete
// credentials; anything else resolves to DisabledGateway (fail closed).
//
// Secrets: params secret keys must be "env:VAR_NAME" references resolved
// from the environment. A literal secret value in params is ignored
// (env fallback applies) so credentials are never stored in the DB,
// matching the payment-gateway config_ref convention.

// GatewaySelection is one resolved gateway plus where it came from.
// Name/Source never contain credential values.
type GatewaySelection struct {
	Gateway   sms.Gateway
	Name      string // description, e.g. "mock", "anbernet", "anbernet (live sending disabled)"
	Driver    string // "mock" or a driver name
	Source    string // "mock", "db", "env"
	GatewayID *int64 // sms_gateways row id when Source == "db"
	RowName   string // sms_gateways.name when Source == "db"
}

// DisplayName is what a message row stores as gateway_name: the DB
// row's name when selected from sms_gateways, else the description.
func (sel GatewaySelection) DisplayName() string {
	if sel.RowName != "" {
		return sel.RowName
	}
	return sel.Name
}

// ResolveGateway resolves the default gateway for polling (inbox sync,
// balance, DLR). See the package comment above for the order.
func (s *Services) ResolveGateway(ctx context.Context) GatewaySelection {
	return s.resolveGateway(ctx, nil)
}

// ResolveGatewayForSender resolves the gateway for one sender ID row:
// its gateway_id row when set and active, else the default selection
// (PHP: Smsgateway::where('id', $sender->gateway_id)->where('status',1)).
func (s *Services) ResolveGatewayForSender(ctx context.Context, sender models.SenderID) GatewaySelection {
	return s.resolveGateway(ctx, sender.GatewayID)
}

// ResolveForSenderPtr is ResolveGatewayForSender for an optional sender
// row (nil = non-masking/default send): the send-path entry point for
// the web/API/compat handlers.
func (s *Services) ResolveForSenderPtr(ctx context.Context, sender *models.SenderID) GatewaySelection {
	if sender == nil {
		return s.ResolveGateway(ctx)
	}
	return s.ResolveGatewayForSender(ctx, *sender)
}

func (s *Services) resolveGateway(ctx context.Context, gatewayID *int64) GatewaySelection {
	name := strings.ToLower(strings.TrimSpace(s.gatewayName))
	if name == "" || name == "mock" {
		return GatewaySelection{Gateway: s.Gateway, Name: "mock", Driver: "mock", Source: "mock"}
	}
	if row, ok := s.selectGatewayRow(ctx, name, gatewayID); ok {
		driver := strings.ToLower(strings.TrimSpace(row.Driver))
		cfg, err := ConfigFromParams(driver, deref(row.Params), s.envGet)
		if err != nil {
			// Malformed params: fail closed, never guess credentials.
			return GatewaySelection{
				Gateway:   sms.DisabledGateway{Name: driver},
				Name:      driver + " (invalid gateway params)",
				Driver:    driver,
				Source:    "db",
				GatewayID: &row.ID,
				RowName:   row.Name,
			}
		}
		gateway, description := sms.GatewayFromConfig(driver, s.gatewayLive, cfg)
		return GatewaySelection{
			Gateway: gateway, Name: description, Driver: driver,
			Source: "db", GatewayID: &row.ID, RowName: row.Name,
		}
	}
	// Env fallback: the boot-time selection.
	return GatewaySelection{
		Gateway: s.Gateway, Name: s.GatewayName, Driver: name, Source: "env",
	}
}

// selectGatewayRow picks the sms_gateways row: explicit id (active
// only), else active row for the env-selected driver by priority, else
// highest-priority active row. Any DB error (e.g. table not migrated
// yet) reports not-found so the caller falls back to env.
func (s *Services) selectGatewayRow(ctx context.Context, driver string, gatewayID *int64) (models.SmsGateway, bool) {
	if gatewayID != nil {
		row, err := model.Query[models.SmsGateway]().
			WhereEq("id", *gatewayID).WhereEq("status", true).First(ctx)
		if err == nil {
			return row, true
		}
		// Inactive/missing sender gateway: fall through to default,
		// matching PHP's whereStatus(1)->exists() fallback path.
	}
	row, err := model.Query[models.SmsGateway]().
		WhereEq("status", true).WhereEq("driver", driver).
		OrderBy("priority").OrderBy("id").First(ctx)
	if err == nil {
		return row, true
	}
	row, err = model.Query[models.SmsGateway]().
		WhereEq("status", true).
		OrderBy("priority").OrderBy("id").First(ctx)
	if err == nil {
		return row, true
	}
	return models.SmsGateway{}, false
}

// ActiveGateways lists selectable gateway rows in selection order, for
// balance polling across every configured provider.
func ActiveGateways(ctx context.Context) ([]models.SmsGateway, error) {
	return model.Query[models.SmsGateway]().
		WhereEq("status", true).OrderBy("priority").OrderBy("id").Get(ctx)
}

// ResolveGatewayRow builds the gateway for one specific DB row (used by
// the balance poller). Same live/credential fail-closed rules.
func (s *Services) ResolveGatewayRow(row models.SmsGateway) GatewaySelection {
	driver := strings.ToLower(strings.TrimSpace(row.Driver))
	if strings.ToLower(strings.TrimSpace(s.gatewayName)) == "mock" || s.gatewayName == "" {
		return GatewaySelection{Gateway: s.Gateway, Name: "mock", Driver: "mock", Source: "mock"}
	}
	cfg, err := ConfigFromParams(driver, deref(row.Params), s.envGet)
	if err != nil {
		return GatewaySelection{
			Gateway:   sms.DisabledGateway{Name: driver},
			Name:      driver + " (invalid gateway params)",
			Driver:    driver,
			Source:    "db",
			GatewayID: &row.ID,
			RowName:   row.Name,
		}
	}
	gateway, description := sms.GatewayFromConfig(driver, s.gatewayLive, cfg)
	return GatewaySelection{
		Gateway: gateway, Name: description, Driver: driver,
		Source: "db", GatewayID: &row.ID, RowName: row.Name,
	}
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// secretParamKeys are params keys whose values are credentials. Only
// "env:VAR_NAME" references are honoured for these; literals are ignored.
var secretParamKeys = map[string]bool{
	"password": true, "portal_password": true, "incoming_password": true,
	"token": true, "api_key": true, "apikey": true, "key": true,
	"secretkey": true, "secret_key": true, "auth_token": true,
	"clientid": true, "client_id": true,
}

// ValidateGatewayParams checks admin-submitted params JSON: it must be
// a JSON object (or empty) and secret keys may only carry "env:VAR"
// references — a literal credential is rejected so it is never stored
// in the DB, docs or frontend props.
func ValidateGatewayParams(paramsJSON string) error {
	if strings.TrimSpace(paramsJSON) == "" {
		return nil
	}
	var params map[string]any
	if err := json.Unmarshal([]byte(paramsJSON), &params); err != nil {
		return fmt.Errorf("params must be a JSON object: %w", err)
	}
	for key, value := range params {
		if !secretParamKeys[strings.ToLower(key)] {
			continue
		}
		text, _ := value.(string)
		if strings.TrimSpace(text) != "" && !strings.HasPrefix(strings.TrimSpace(text), "env:") {
			return fmt.Errorf("params.%s: credential values are not stored; use an env:VAR_NAME reference", key)
		}
	}
	return nil
}

// SanitizeGatewayParams returns params JSON safe to show an admin:
// env: references and non-secret values stay, any literal secret value
// (e.g. from a raw live import) is blanked. Invalid JSON yields "".
func SanitizeGatewayParams(paramsJSON string) string {
	if strings.TrimSpace(paramsJSON) == "" {
		return ""
	}
	var params map[string]any
	if err := json.Unmarshal([]byte(paramsJSON), &params); err != nil {
		return ""
	}
	for key, value := range params {
		if !secretParamKeys[strings.ToLower(key)] {
			continue
		}
		if text, ok := value.(string); ok && strings.HasPrefix(strings.TrimSpace(text), "env:") {
			continue
		}
		params[key] = ""
	}
	out, err := json.Marshal(params)
	if err != nil {
		return ""
	}
	return string(out)
}

// ConfigFromParams builds a driver config from one gateway row's params
// JSON (PHP param key aliases included), falling back per-field to the
// driver's env vars. Non-secret params may be literals or env: refs;
// secret params must be env: refs. An empty params string is valid and
// means pure env config.
func ConfigFromParams(driver, paramsJSON string, envGet func(string) string) (sms.DriverConfig, error) {
	driver = strings.ToLower(strings.TrimSpace(driver))
	cfg := sms.ConfigFromEnv(driver, envGet)
	trimmed := strings.TrimSpace(paramsJSON)
	if trimmed == "" || strings.HasPrefix(trimmed, "env:") {
		// Legacy import marker (e.g. "env:gateway-27"): credentials
		// live in the server env only, so this is pure env config —
		// not malformed params. Failing closed here disabled every
		// imported gateway row and broke web quick-SMS sending.
		return cfg, nil
	}
	var params map[string]any
	if err := json.Unmarshal([]byte(paramsJSON), &params); err != nil {
		return sms.DriverConfig{}, fmt.Errorf("services: invalid gateway params JSON: %w", err)
	}
	// Case-insensitive key lookup (PHP params mix ApiKey/ClientId/casing).
	byLower := make(map[string]string, len(params))
	for key, value := range params {
		if text, ok := value.(string); ok {
			byLower[strings.ToLower(key)] = text
		}
	}
	get := func(keys ...string) string {
		for _, key := range keys {
			raw, ok := byLower[key]
			if !ok || strings.TrimSpace(raw) == "" {
				continue
			}
			if ref, isRef := strings.CutPrefix(strings.TrimSpace(raw), "env:"); isRef {
				if value := envGet(strings.TrimSpace(ref)); value != "" {
					return value
				}
				continue
			}
			if secretParamKeys[key] {
				// Literal secret in DB params: never use it.
				continue
			}
			return raw
		}
		return ""
	}
	set := func(dst *string, keys ...string) {
		if value := get(keys...); value != "" {
			*dst = value
		}
	}
	set(&cfg.BaseURL, "api_url", "apiurl", "url")
	set(&cfg.Account, "account", "username")
	set(&cfg.Password, "password", "portal_password")
	set(&cfg.Token, "token")
	set(&cfg.APIKey, "api_key", "apikey", "key")
	set(&cfg.SecretKey, "secretkey", "secret_key")
	set(&cfg.ClientID, "clientid", "client_id")
	set(&cfg.TransType, "transtype", "trans_type")
	set(&cfg.AccountSID, "account_sid", "sid")
	set(&cfg.AuthToken, "auth_token")
	set(&cfg.From, "from")
	set(&cfg.MessagingServiceSID, "messaging_service_sid")
	set(&cfg.IncomingURL, "incoming_url")
	set(&cfg.IncomingMSISDN, "incoming_msisdn", "msisdn", "senderid")
	set(&cfg.IncomingPassword, "incoming_password")
	return cfg, nil
}
