package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPaymentsTable(ctx context.Context) error {
	return schema.Create(ctx, "payments", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.BigInteger("amount_cents")
		table.String("currency")
		table.Date("next_date")
		table.Integer("every_months").Default(1)
		table.ForeignID("payment_method_id").Nullable().References("payment_methods").NullOnDelete()
		table.String("tax_type")
		table.Boolean("variable_amount").Default(false)
		table.Date("trial_end_date").Nullable()
		table.Date("end_date").Nullable()
		table.Integer("share_numerator").Default(1)
		table.Integer("share_denominator").Default(1)
		table.Boolean("accepts_global_card").Default(false)
		table.Boolean("global_charges_iva").Default(false)
		table.String("status").Default("active")
		table.Timestamp("paused_at").Nullable()
		table.Timestamp("ended_at").Nullable()
		table.Timestamps()

		table.Index("status")
		table.Index("next_date")
	})
}
