package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// inbox_messages mirrors the live PHP table for incoming SMS.
func createInboxMessagesTable(ctx context.Context) error {
	return schema.Create(ctx, "inbox_messages", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		table.BigInteger("gateway_id").Nullable()
		table.String("gateway_type").Nullable()
		table.String("sender")
		table.String("receiver")
		table.Text("message")
		table.String("message_id").Nullable()
		table.String("sms_status").Nullable()
		table.Boolean("is_read").Default(false)
		table.Text("raw_data").Nullable()
		table.Timestamp("received_at").Nullable()
		table.Timestamps()
		table.Index("user_id", "is_read")
		table.Index("receiver")
		table.Index("message_id")
	})
}
