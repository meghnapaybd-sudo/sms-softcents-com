package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTransactionsTable(ctx context.Context) error {
	return schema.Create(ctx, "transactions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("campaign_id").Nullable().Constrained().NullOnDelete()
		table.String("type")
		table.BigInteger("amount_paisa")
		table.BigInteger("balance_after_paisa")
		table.String("reference").Nullable()
		table.String("description").Nullable()
		table.Timestamps()
		table.Index("user_id", "created_at")
		table.Index("type", "created_at")
		table.Index("reference")
	})
}
