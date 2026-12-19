package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Customer panel parity (PHP users/** fields the Go panel was missing):
// contact email + active status, contact-group status, the campaign
// name typed on Create Campaign, and the payment method / transaction
// id / manual proof captured by the recharge + subscribe + checkout
// forms (PHP subscribers/recharges payment_method, transaction_id).
func addCustomerPanelParityColumns(ctx context.Context) error {
	if err := schema.Alter(ctx, "contacts", func(table *schema.Blueprint) {
		table.String("email").Nullable()
		table.Boolean("status").Default(true)
	}); err != nil {
		return err
	}
	if err := schema.Alter(ctx, "contact_groups", func(table *schema.Blueprint) {
		table.Boolean("status").Default(true)
	}); err != nil {
		return err
	}
	if err := schema.Alter(ctx, "campaigns", func(table *schema.Blueprint) {
		table.String("name").Nullable()
	}); err != nil {
		return err
	}
	if err := schema.Alter(ctx, "plan_subscribes", func(table *schema.Blueprint) {
		table.String("payment_method").Nullable()
		table.String("transaction_id").Nullable()
	}); err != nil {
		return err
	}
	return schema.Alter(ctx, "recharges", func(table *schema.Blueprint) {
		table.String("payment_method").Nullable()
		table.String("transaction_id").Nullable()
		table.String("proof_image").Nullable()
	})
}
