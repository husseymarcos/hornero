package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addNotificationPreferencesToPaymentsTable(ctx context.Context) error {
	return schema.Alter(ctx, "payments", func(table *schema.Blueprint) {
		table.String("notify_mode").Default("default")
		table.Integer("notify_days").Nullable()
	})
}
