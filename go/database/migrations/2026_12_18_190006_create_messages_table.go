package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMessagesTable(ctx context.Context) error {
	return schema.Create(ctx, "messages", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("campaign_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("recipient")
		table.Text("body")
		table.String("encoding")
		table.Integer("segments").Default(0)
		table.BigInteger("cost_paisa").Default(0)
		table.String("status").Default("queued")
		table.String("provider_id").Nullable()
		table.String("dlr_status").Nullable()
		table.Timestamp("dlr_at").Nullable()
		table.String("error").Nullable()
		table.Timestamps()
		table.Index("user_id", "created_at")
		table.Index("campaign_id", "status")
		table.Index("provider_id")
		table.Index("recipient", "created_at")
	})
}
