package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addChargeHistoryToChargesTable(ctx context.Context) error {
	return schema.Alter(ctx, "charges", func(table *schema.Blueprint) {
		table.Integer("share_numerator").Default(1)
		table.Integer("share_denominator").Default(1)
		table.String("tax_type").Default("local")
		table.Boolean("global_charges_iva").Default(false)
		table.Boolean("variable_amount").Default(false)
		table.BigInteger("payment_method_id").Nullable()
		table.String("payment_method_name").Default("")
		table.String("payment_method_type").Nullable()
		table.String("payment_method_usd_mode").Nullable()
		table.BigInteger("estimated_total_cents").Default(0)
		table.BigInteger("paid_total_cents").Nullable()
		table.BigInteger("paid_usd_cents").Nullable()
		table.BigInteger("paid_taxes_cents").Nullable()
		table.Date("paid_on").Nullable()
		table.Date("omitted_on").Nullable()
		table.JSON("breakdown").Nullable()
		table.JSON("quotes").Nullable()
		table.JSON("rates").Nullable()

		table.Unique("payment_id", "due_date")
	})
}
