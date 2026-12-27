package notifications

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/taxes"
)

var (
	ErrInvalidNotifyDays = errors.New("días de anticipación inválidos")
	ErrInvalidNotifyTime = errors.New("hora de aviso inválida")
)

type Preferences struct {
	Days   int64
	Hour   int64
	Minute int64
}

func DefaultPreferences() Preferences {
	return Preferences{
		Days:   models.DefaultNotifyDays,
		Hour:   models.DefaultNotifyHour,
		Minute: models.DefaultNotifyMinute,
	}
}

func LoadPreferences(ctx context.Context) (Preferences, error) {
	if _, err := taxes.Load(ctx); err != nil {
		return Preferences{}, err
	}
	settings, err := model.Query[models.Settings]().OrderBy("id").First(ctx)
	if err != nil {
		return Preferences{}, err
	}
	return Preferences{
		Days:   settings.NotifyDays,
		Hour:   settings.NotifyHour,
		Minute: settings.NotifyMinute,
	}, nil
}

func SavePreferences(ctx context.Context, days, hour, minute int64) error {
	if days < 0 || days > models.MaxNotifyDays {
		return ErrInvalidNotifyDays
	}
	if hour < 0 || hour > 23 || minute < 0 || minute > 59 || hour*60+minute > models.MaxNotifyTimeMinute {
		return ErrInvalidNotifyTime
	}
	if _, err := taxes.Load(ctx); err != nil {
		return err
	}
	settings, err := model.Query[models.Settings]().OrderBy("id").First(ctx)
	if err != nil {
		return err
	}
	err = model.Update(ctx, &settings, db.Values{
		"notify_days":   days,
		"notify_hour":   hour,
		"notify_minute": minute,
	})
	if err != nil {
		return err
	}
	return nil
}

func (p Preferences) TimeString() string {
	return fmt.Sprintf("%02d:%02d", p.Hour, p.Minute)
}

// ParseTime reads a 24-hour time such as 09:00 or 9:00.
func ParseTime(raw string) (hour, minute int64, err error) {
	text := strings.TrimSpace(raw)
	parts := strings.Split(text, ":")
	if len(parts) != 2 || len(parts[0]) < 1 || len(parts[0]) > 2 || len(parts[1]) != 2 {
		return 0, 0, ErrInvalidNotifyTime
	}
	hour, err = strconv.ParseInt(parts[0], 10, 64)
	if err != nil || hour < 0 || hour > 23 {
		return 0, 0, ErrInvalidNotifyTime
	}
	minute, err = strconv.ParseInt(parts[1], 10, 64)
	if err != nil || minute < 0 || minute > 59 || hour*60+minute > models.MaxNotifyTimeMinute {
		return 0, 0, ErrInvalidNotifyTime
	}
	return hour, minute, nil
}
