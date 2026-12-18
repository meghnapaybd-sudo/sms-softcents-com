package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Reseller hierarchy (live users.parent_id) + per-user rates in paisa.
func addResellerColumnsToUsers(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.ForeignID("parent_id").Nullable().References("users").NullOnDelete()
		table.BigInteger("masking_rate_paisa").Default(0)
		table.BigInteger("non_masking_rate_paisa").Default(0)
		table.Boolean("allow_api").Default(true)
		table.String("status").Default("active")
		table.Index("parent_id", "role")
	})
}
