package models

import (
	"time"

	"go.laravel.com/model"
)

const (
	DefaultNotifyDays   int64 = 3
	DefaultNotifyHour   int64 = 9
	DefaultNotifyMinute int64 = 0
	MaxNotifyDays       int64 = 14
	MaxNotifyTimeMinute int64 = 21 * 60
)

type Settings struct {
	model.Model

	ID           int64     `json:"id"`
	IVABps       int64     `json:"iva_bps" db:"iva_bps"`
	IIBBBps      int64     `json:"iibb_bps" db:"iibb_bps"`
	GananciasBps int64     `json:"ganancias_bps" db:"ganancias_bps"`
	NotifyDays   int64     `json:"notify_days" db:"notify_days"`
	NotifyHour   int64     `json:"notify_hour" db:"notify_hour"`
	NotifyMinute int64     `json:"notify_minute" db:"notify_minute"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (Settings) TableName() string { return "settings" }
