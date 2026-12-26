package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createRatesTable(ctx context.Context) error {
	return schema.Create(ctx, "rates", func(table *schema.Blueprint) {
		table.ID()
		table.String("house")
		table.BigInteger("cents")
		table.Timestamp("source_updated_at")
		table.Timestamps()

		table.Index("house", "source_updated_at")
	})
}
