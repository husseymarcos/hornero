package commands

import (
	"context"

	"go.laravel.com/schedule"

	"app/notifications"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("inspire").Hourly()
	s.Command("rates:refresh").Hourly()
	s.Command("charges:persist").Hourly()
	s.Call("notifications:dispatch", notifications.Dispatch).EveryMinute()
}
