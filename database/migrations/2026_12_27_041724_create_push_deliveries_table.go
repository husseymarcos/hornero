package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPushDeliveriesTable(ctx context.Context) error {
	return schema.Create(ctx, "push_deliveries", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("subscription_id").References("push_subscriptions").CascadeOnDelete()
		table.Date("sent_on")
		table.Timestamps()

		table.Unique("subscription_id", "sent_on")
	})
}
