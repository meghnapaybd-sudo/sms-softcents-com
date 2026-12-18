package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPackagesTable(ctx context.Context) error {
	return schema.Create(ctx, "packages", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.BigInteger("price_paisa")
		table.BigInteger("balance_credit_paisa")
		table.BigInteger("masking_rate_paisa")
		table.BigInteger("non_masking_rate_paisa")
		table.Integer("validity_days").Default(0)
		table.Boolean("active").Default(true)
		table.Timestamps()
		table.Index("active", "price_paisa")
	})
}
