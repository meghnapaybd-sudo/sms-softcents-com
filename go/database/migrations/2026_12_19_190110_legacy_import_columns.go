package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Legacy import columns: fields that exist in the live PHP database and
// must survive the A-to-Z data migration (users.country, contact-form
// messages, SMS history detail, transaction detail, subscription
// attachment/plan snapshot, payment-gateway currency/namespace/manual
// data, CMS author/meta). Added so no live column is dropped on import.
func addLegacyImportColumns(ctx context.Context) error {
	if err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("country").Nullable()
	}); err != nil {
		return err
	}
	if err := schema.Create(ctx, "contact_messages", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Nullable()
		table.String("phone").Nullable()
		table.String("email").Nullable()
		table.String("company_name").Nullable()
		table.Text("message").Nullable()
		table.Timestamps()
	}); err != nil {
		return err
	}
	if err := schema.Alter(ctx, "messages", func(table *schema.Blueprint) {
		table.BigInteger("legacy_sender_id").Nullable()
		table.BigInteger("legacy_group_id").Nullable()
		table.String("ip_address").Nullable()
		table.Text("notes").Nullable()
		table.String("source").Nullable()
		table.String("operator").Nullable()
		table.String("request_id").Nullable()
		table.String("gateway_response_code").Nullable()
		table.Text("gateway_response").Nullable()
	}); err != nil {
		return err
	}
	if err := schema.Alter(ctx, "transactions", func(table *schema.Blueprint) {
		table.String("invoice_no").Nullable()
		table.BigInteger("gateway_id").Nullable()
		table.BigInteger("rate_paisa").Nullable()
		table.BigInteger("charge_paisa").Nullable()
		table.String("reason").Nullable()
	}); err != nil {
		return err
	}
	if err := schema.Alter(ctx, "plan_subscribes", func(table *schema.Blueprint) {
		table.String("attachment").Nullable()
		table.Text("plan_data").Nullable()
	}); err != nil {
		return err
	}
	if err := schema.Alter(ctx, "payment_gateways", func(table *schema.Blueprint) {
		table.BigInteger("currency_id").Nullable()
		table.String("namespace").Nullable()
		table.Text("manual_data").Nullable()
	}); err != nil {
		return err
	}
	return schema.Alter(ctx, "cms_items", func(table *schema.Blueprint) {
		table.BigInteger("legacy_user_id").Nullable()
		table.Text("meta").Nullable()
	})
}
