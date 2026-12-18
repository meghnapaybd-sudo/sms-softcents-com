package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTemplatesTable(ctx context.Context) error {
	return schema.Create(ctx, "templates", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.Text("text")
		table.Boolean("status").Default(true)
		table.Timestamps()
		table.Index("user_id", "created_at")
	})
}
