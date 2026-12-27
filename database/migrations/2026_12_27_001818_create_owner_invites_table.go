package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createOwnerInvitesTable(ctx context.Context) error {
	return schema.Create(ctx, "owner_invites", func(table *schema.Blueprint) {
		table.ID()
		table.String("token_hash").Unique()
		table.Timestamp("expires_at").Index()
		table.Timestamp("used_at").Nullable()
		table.Timestamps()
	})
}
