package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Reseller SP/SSP parity columns (PHP gateways + recharges forms):
// gateway logo image, percentage charge (x100, integer-exact),
// sender-phone-required and screenshot-allowed flags, and the recharge
// payment receipt attachment. All additive with defaults, so existing
// rows and the live-data rehearsal are unaffected.
func addResellerParityColumns(ctx context.Context) error {
	if err := schema.Alter(ctx, "payment_gateways", func(table *schema.Blueprint) {
		table.String("image").Nullable()
		table.BigInteger("charge_percent_x100").Default(0)
		table.Boolean("phone_required").Default(false)
		table.Boolean("accept_img").Default(false)
	}); err != nil {
		return err
	}
	return schema.Alter(ctx, "recharges", func(table *schema.Blueprint) {
		table.String("attachment").Nullable()
	})
}
