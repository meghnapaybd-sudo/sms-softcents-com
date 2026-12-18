package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/sms"
)

type Services struct {
	// Gateway is the SMS provider boundary. It is a mock unless a real
	// provider is implemented and approved; any other SMS_GATEWAY value
	// fails closed instead of sending.
	Gateway sms.Gateway
	// Rates are the default per-segment prices in paisa (placeholder values
	// until live-schema/pricing parity with the PHP app).
	Rates sms.Rates
	// DLRSecret is the shared secret a provider presents to the DLR webhook.
	// Empty rejects every webhook call.
	DLRSecret string
	// PaymentsMock enables mock online-payment checkout (test/dev only).
	// Live gateway wiring stays off until credentials + approval.
	PaymentsMock bool
	// PaymentsWebhookSecret verifies payment webhooks; empty = fail closed.
	PaymentsWebhookSecret string
}

func New(env *config.Env, app *laravel.App) Services {
	gatewayName := env.String("SMS_GATEWAY", "mock")
	var gateway sms.Gateway = &sms.MockGateway{}
	if gatewayName != "mock" {
		gateway = sms.DisabledGateway{Name: gatewayName}
	}

	return Services{
		Gateway: gateway,
		Rates: sms.Rates{
			MaskingPaisa:    int64(env.Int("SMS_MASKING_RATE_PAISA", 45)),
			NonMaskingPaisa: int64(env.Int("SMS_NONMASKING_RATE_PAISA", 35)),
		},
		DLRSecret:             env.String("SMS_DLR_SECRET"),
		PaymentsMock:          env.Bool("PAYMENTS_MOCK", false),
		PaymentsWebhookSecret: env.String("PAYMENTS_WEBHOOK_SECRET"),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
