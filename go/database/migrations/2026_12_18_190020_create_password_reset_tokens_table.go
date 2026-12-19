package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// PHP password_reset_tokens (Laravel default): email is the primary key,
// token holds a bcrypt hash of the emailed token (never the plain token),
// created_at drives the 60-minute expiry. Legacy password_resets (5 rows)
// is not replicated; decide drop vs migrate at cutover.
func createPasswordResetTokensTable(ctx context.Context) error {
	return schema.Create(ctx, "password_reset_tokens", func(table *schema.Blueprint) {
		table.String("email").Primary()
		table.String("token")
		table.Timestamp("created_at").Nullable()
	})
}
