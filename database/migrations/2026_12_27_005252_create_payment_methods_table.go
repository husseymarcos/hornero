package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPaymentMethodsTable(ctx context.Context) error {
	return schema.Create(ctx, "payment_methods", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("type")
		table.String("usd_mode").Nullable()
		table.Integer("closing_day").Nullable()
		table.Integer("due_day").Nullable()
		table.Timestamp("archived_at").Nullable()
		table.Timestamps()

		table.Index("archived_at")
	})
}
