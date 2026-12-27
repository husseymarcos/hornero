package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createUsersTable(ctx context.Context) error {
	return schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.RememberToken()
		table.String("webauthn_handle")
		table.String("recovery_code_hash").Nullable()
		table.Timestamps()
	})
}
