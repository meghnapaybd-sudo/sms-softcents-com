package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// currencies mirrors live PHP `currencies` (name/code unique, rate,
// symbol, position, status, is_default). Amounts in Go stay BDT paisa;
// this is catalogue/config parity (gateway currency, display, default).
func createCurrenciesTable(ctx context.Context) error {
	return schema.Create(ctx, "currencies", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Unique()
		table.String("code").Unique()
		table.Double("rate").Default(0)
		table.String("symbol").Nullable()
		table.String("position").Nullable() // left, right
		table.Boolean("status").Default(true)
		table.Boolean("is_default").Default(false)
		table.Timestamps()
		table.Index("status", "is_default")
	})
}
