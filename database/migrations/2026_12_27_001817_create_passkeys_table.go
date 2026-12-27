package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPasskeysTable(ctx context.Context) error {
	return schema.Create(ctx, "passkeys", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Index()
		table.String("name")
		table.String("credential_id").Unique()
		table.Text("credential")
		table.Timestamp("last_used_at").Nullable()
		table.Timestamps()
	})
}
