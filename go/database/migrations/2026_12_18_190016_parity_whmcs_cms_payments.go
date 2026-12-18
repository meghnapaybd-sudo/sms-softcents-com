package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Parity round 2: WHMCS provisioning fields, white-label, payment gateway
// structure (mock only), CMS content and newsletter subscribers. No gateway
// secret values are stored: gateways.config_ref names an env var / vault key.
func parityWhmcsCmsPayments(ctx context.Context) error {
	if err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("username").Nullable().Unique()
		table.String("company_name").Nullable()
		table.String("client_id").Nullable().Unique()
		// Only the SHA-256 hash of the client secret is stored; the plain
		// secret is shown once at provisioning time.
		table.String("client_secret_hash").Nullable()
		table.BigInteger("plan_id").Nullable()
		table.Timestamp("will_expire").Nullable()
		table.Text("notes").Nullable()
		table.String("white_label_title").Nullable()
		table.String("white_label_logo").Nullable()
		table.String("white_label_phone").Nullable()
		table.String("white_label_email").Nullable()
		table.String("white_label_footer").Nullable()
		table.String("custom_domain").Nullable()
		table.Index("parent_id", "status")
	}); err != nil {
		return err
	}
	if err := schema.Create(ctx, "payment_gateways", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("user_id").Nullable() // null = system gateway, set = reseller-owned
		table.String("name")
		table.String("driver") // piprapay, sslcommerz, bkash, manual, mock
		table.String("mode").Default("sandbox")
		table.Boolean("status").Default(true)
		table.Boolean("is_manual").Default(false)
		table.BigInteger("charge_paisa").Default(0)
		table.String("currency").Default("BDT")
		// Name of the env var / vault entry holding credentials. The secret
		// value itself never lives in the database or the repo.
		table.String("config_ref").Nullable()
		table.Text("instructions").Nullable()
		table.Timestamps()
		table.Index("user_id", "status")
	}); err != nil {
		return err
	}
	if err := schema.Create(ctx, "online_payments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.BigInteger("gateway_id").Nullable()
		table.String("driver")
		table.String("payment_type") // recharge_payment, plan_payment
		table.BigInteger("plan_id").Nullable()
		table.BigInteger("amount_paisa")
		table.BigInteger("charge_paisa").Default(0)
		table.String("status").Default("pending") // pending, completed, failed
		table.String("provider_ref").Nullable().Unique()
		table.String("transaction_id").Nullable()
		table.Timestamps()
		table.Index("user_id", "status")
	}); err != nil {
		return err
	}
	if err := schema.Create(ctx, "cms_items", func(table *schema.Blueprint) {
		table.ID()
		table.String("type") // page, blog, faq, service, testimonial
		table.String("slug")
		table.String("title")
		table.Text("body").Nullable()
		table.Text("excerpt").Nullable()
		table.String("image").Nullable()
		table.BigInteger("sort_order").Default(0)
		table.Boolean("status").Default(true)
		table.Timestamps()
		table.Index("type", "status", "sort_order")
		table.Unique("type", "slug")
	}); err != nil {
		return err
	}
	return schema.Create(ctx, "newsletter_subscribers", func(table *schema.Blueprint) {
		table.ID()
		table.String("email").Unique()
		table.String("status").Default("subscribed")
		table.Timestamps()
	})
}
