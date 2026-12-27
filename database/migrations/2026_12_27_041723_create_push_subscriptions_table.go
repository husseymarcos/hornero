package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPushSubscriptionsTable(ctx context.Context) error {
	return schema.Create(ctx, "push_subscriptions", func(table *schema.Blueprint) {
		table.ID()
		table.Text("endpoint")
		table.String("endpoint_hash").Length(64).Unique()
		table.String("p256dh").Length(512)
		table.String("auth").Length(512)
		table.String("name").Length(60)
		table.Timestamps()
	})
}
