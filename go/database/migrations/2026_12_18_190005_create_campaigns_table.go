package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCampaignsTable(ctx context.Context) error {
	return schema.Create(ctx, "campaigns", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("sender_id").Nullable().References("sender_ids").NullOnDelete()
		table.String("sender_label")
		table.Boolean("masking").Default(false)
		table.Text("body")
		table.String("encoding")
		table.Integer("segments").Default(0)
		table.Integer("recipient_count").Default(0)
		table.BigInteger("total_cost_paisa").Default(0)
		table.String("status").Default("queued")
		table.String("source").Default("web")
		table.Timestamp("scheduled_at").Nullable()
		table.Timestamps()
		table.Index("user_id", "created_at")
		table.Index("status", "scheduled_at")
	})
}
