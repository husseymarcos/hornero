package access

import (
	"context"

	"go.laravel.com/rate"
	"go.laravel.com/web"
)

var AttemptLimit = rate.PerMinute(5)

func LoginAttemptKey(r *web.Request) string {
	return "access:login:" + r.IP()
}

func RecoveryAttemptKey(r *web.Request) string {
	return "access:recovery:" + r.IP()
}

func CheckAttempts(ctx context.Context, key string) error {
	_, err := rate.Check(ctx, key, AttemptLimit)
	return err
}

func HitAttempt(ctx context.Context, key string) error {
	return rate.Hit(ctx, key, AttemptLimit)
}

func ClearAttempts(ctx context.Context, key string) error {
	return rate.Clear(ctx, key)
}
