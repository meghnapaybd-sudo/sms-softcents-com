package services

import (
	"context"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/sms"
)

type Services struct {
	// Gateway is the SMS provider boundary. Mock unless SMS_GATEWAY names
	// a real driver AND SMS_GATEWAY_LIVE=true AND that driver's
	// credentials are configured; anything else fails closed.
	Gateway sms.Gateway
	// GatewayName describes the selection ("mock", "anbernet",
	// "anbernet (live sending disabled)", …) for status pages/logs.
	// Never contains credential values.
	GatewayName string
	// Rates are the default per-segment prices in paisa (placeholder values
	// until live-schema/pricing parity with the PHP app).
	Rates sms.Rates
	// DLRSecret is the shared secret a provider presents to the DLR webhook.
	// Empty rejects every webhook call.
	DLRSecret string
	// PaymentsMock enables mock online-payment checkout (test/dev only).
	PaymentsMock bool
	// PaymentsWebhookSecret verifies payment webhooks; empty = fail closed.
	PaymentsWebhookSecret string
	// PipraPay live checkout (SoftCents E-Pay in the old panel).
	// Credential values come from the server .env only and must never
	// be logged or serialized. Empty API key = live checkout refused.
	PipraPayAPIKey  string
	PipraPayBaseURL string
	// AppURL is the public base URL for payment return/webhook URLs.
	AppURL string
	// CBSSOToken is the HMAC key for the signed /cb-admin-sso login link
	// from cb.softcents.com. Env CB_SSO_TOKEN, falling back to
	// CB_TICKETS_API_TOKEN (the name the live PHP app uses for the same
	// shared secret). Empty disables SSO entirely (fail closed).
	CBSSOToken string

	// gatewayName/gatewayLive/envGet retain the boot-time selection so
	// ResolveGateway can re-resolve per-gateway DB config at poll/send
	// time with env fallback. envGet returns "" for unset variables;
	// values are credentials and must never be logged or serialized.
	gatewayName string
	gatewayLive bool
	envGet      func(string) string
}

func New(env *config.Env, app *laravel.App) Services {
	gatewayName := env.String("SMS_GATEWAY", "mock")
	gateway, description := sms.GatewayFromConfig(
		gatewayName,
		env.Bool("SMS_GATEWAY_LIVE", false),
		sms.ConfigFromEnv(gatewayName, func(key string) string { return env.String(key) }),
	)

	ssoToken := strings.TrimSpace(env.String("CB_SSO_TOKEN"))
	if ssoToken == "" {
		ssoToken = strings.TrimSpace(env.String("CB_TICKETS_API_TOKEN"))
	}

	return Services{
		Gateway:     gateway,
		GatewayName: description,
		gatewayName: gatewayName,
		gatewayLive: env.Bool("SMS_GATEWAY_LIVE", false),
		envGet:      func(key string) string { return env.String(key) },
		Rates: sms.Rates{
			MaskingPaisa:    int64(env.Int("SMS_MASKING_RATE_PAISA", 45)),
			NonMaskingPaisa: int64(env.Int("SMS_NONMASKING_RATE_PAISA", 35)),
		},
		DLRSecret:             env.String("SMS_DLR_SECRET"),
		PaymentsMock:          env.Bool("PAYMENTS_MOCK", false),
		PaymentsWebhookSecret: env.String("PAYMENTS_WEBHOOK_SECRET"),
		PipraPayAPIKey:        strings.TrimSpace(env.String("PIPRAPAY_API_KEY")),
		PipraPayBaseURL:       strings.TrimRight(strings.TrimSpace(env.String("PIPRAPAY_BASE_URL")), "/"),
		AppURL:                strings.TrimRight(strings.TrimSpace(env.String("APP_URL")), "/"),
		CBSSOToken:            ssoToken,
	}
}

// IsMock reports whether sending is in mock mode (no real SMS can go
// out). The send handlers use it to allow the display-only
// "Non-Masking" label in dev/test while live sending always requires
// a real approved Sender ID (PHP required senderid_id).
func (s *Services) IsMock() bool {
	name := strings.ToLower(strings.TrimSpace(s.gatewayName))
	return name == "" || name == "mock"
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
