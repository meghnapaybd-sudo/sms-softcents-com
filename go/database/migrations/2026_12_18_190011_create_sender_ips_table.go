package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// sender_ips mirrors the live PHP table: a customer's whitelisted sending IPs.
func createSenderIPsTable(ctx context.Context) error {
	return schema.Create(ctx, "sender_ips", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("ip_address")
		table.String("browser").Nullable()
		table.Boolean("status").Default(true)
		table.String("note").Nullable()
		table.Timestamps()
		table.Index("user_id", "status")
	})
}
