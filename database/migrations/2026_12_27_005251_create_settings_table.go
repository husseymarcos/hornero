package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSettingsTable(ctx context.Context) error {
	return schema.Create(ctx, "settings", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("iva_bps").Default(2100)
		table.BigInteger("iibb_bps").Default(200)
		table.BigInteger("ganancias_bps").Default(3000)
		table.Timestamps()
	})
}
