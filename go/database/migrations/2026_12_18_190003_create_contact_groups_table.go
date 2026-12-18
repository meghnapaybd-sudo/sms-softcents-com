package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createContactGroupsTable(ctx context.Context) error {
	return schema.Create(ctx, "contact_groups", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.Timestamps()
		table.Unique("user_id", "name")
	})
}
