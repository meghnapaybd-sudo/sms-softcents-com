package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// users.currency_code: the viewer's preferred display currency
// (currencies.code). Null/empty = the default currency. Display
// only — balance/ledger amounts stay BDT paisa regardless.
func addCurrencyCodeToUsers(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("currency_code").Nullable()
	})
}
