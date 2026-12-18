package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// support_tickets + replies mirror the live PHP tables.
func createSupportTicketsTable(ctx context.Context) error {
	if err := schema.Create(ctx, "support_tickets", func(table *schema.Blueprint) {
		table.ID()
		table.String("ticket_no").Unique()
		table.String("cb_ticket_no").Nullable()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("department")
		table.String("subject")
		table.Text("message")
		table.String("priority").Default("medium")
		table.String("status").Default("open")
		table.Timestamp("last_reply_at").Nullable()
		table.Timestamps()
		table.Index("user_id", "status")
		table.Index("cb_ticket_no")
	}); err != nil {
		return err
	}
	return schema.Create(ctx, "support_ticket_replies", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("ticket_id").References("support_tickets").CascadeOnDelete()
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		table.String("sender_type")
		table.String("sender_name").Nullable()
		table.Text("message")
		table.Timestamps()
		table.Index("ticket_id", "created_at")
	})
}
