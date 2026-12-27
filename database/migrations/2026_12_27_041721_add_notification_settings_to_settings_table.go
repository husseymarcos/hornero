package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addNotificationSettingsToSettingsTable(ctx context.Context) error {
	return schema.Alter(ctx, "settings", func(table *schema.Blueprint) {
		table.Integer("notify_days").Default(3)
		table.Integer("notify_hour").Default(9)
		table.Integer("notify_minute").Default(0)
	})
}
