package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createWebAuthnChallengesTable(ctx context.Context) error {
	return schema.Create(ctx, "webauthn_challenges", func(table *schema.Blueprint) {
		table.ID()
		table.String("token_hash").Unique()
		table.String("purpose")
		table.ForeignID("user_id").Nullable()
		table.BigInteger("invite_id").Nullable()
		table.Text("data")
		table.Timestamp("expires_at").Index()
		table.Timestamp("used_at").Nullable()
		table.Timestamps()
	})
}
