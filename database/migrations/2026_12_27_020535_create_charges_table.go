package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createChargesTable(ctx context.Context) error {
	return schema.Create(ctx, "charges", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("payment_id").Constrained().RestrictOnDelete()
		table.Date("due_date")
		table.String("status").Default("pending")
		table.BigInteger("amount_cents")
		table.String("currency")
		table.Timestamps()

		table.Index("payment_id", "due_date")
	})
}
