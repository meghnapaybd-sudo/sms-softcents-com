package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// plans / plan_subscribes / recharges mirror the live PHP tables, money in paisa.
func createPlansRechargesTables(ctx context.Context) error {
	if err := schema.Create(ctx, "plans", func(table *schema.Blueprint) {
		table.ID()
		table.String("title")
		table.BigInteger("price_paisa")
		table.Boolean("allow_api").Default(true)
		table.BigInteger("masking_rate_paisa")
		table.BigInteger("non_masking_rate_paisa")
		table.BigInteger("total_sms").Default(0)
		table.String("duration").Default("30 days")
		table.Text("features").Nullable()
		table.Boolean("status").Default(true)
		table.Timestamps()
		table.Index("status", "price_paisa")
	}); err != nil {
		return err
	}
	if err := schema.Create(ctx, "plan_subscribes", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("plan_id").References("plans").CascadeOnDelete()
		table.BigInteger("gateway_id").Nullable()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("invoice_no").Nullable()
		table.BigInteger("price_paisa")
		table.BigInteger("masking_rate_paisa")
		table.BigInteger("non_masking_rate_paisa")
		table.BigInteger("total_sms").Default(0)
		table.String("status").Default("pending")
		table.Text("manual_data").Nullable()
		table.Timestamp("will_expire").Nullable()
		table.Timestamps()
		table.Index("user_id", "status")
	}); err != nil {
		return err
	}
	return schema.Create(ctx, "recharges", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.BigInteger("gateway_id").Nullable()
		table.BigInteger("amount_paisa")
		table.String("invoice_no")
		table.Text("manual_data").Nullable()
		table.String("status").Default("pending")
		table.Text("notes").Nullable()
		table.BigInteger("reseller_id").Nullable()
		table.String("whmcs_reference").Nullable().Unique()
		table.Timestamps()
		table.Index("user_id", "status")
		table.Index("reseller_id", "status")
	})
}
