package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSenderIDsTable(ctx context.Context) error {
	return schema.Create(ctx, "sender_ids", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.Boolean("masking").Default(false)
		table.String("status").Default("pending")
		table.Timestamps()
		table.Index("user_id", "status")
		table.Unique("user_id", "name")
	})
}
