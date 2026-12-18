package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createContactGroupMembersTable(ctx context.Context) error {
	return schema.Create(ctx, "contact_group_members", func(table *schema.Blueprint) {
		table.ForeignID("contact_id").Constrained().CascadeOnDelete()
		table.ForeignID("contact_group_id").Constrained().CascadeOnDelete()
		table.Unique("contact_id", "contact_group_id")
		table.Index("contact_group_id", "contact_id")
	})
}
