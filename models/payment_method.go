package models

import (
	"time"

	"go.laravel.com/model"
)

const (
	PaymentTypeLocal  = "local"
	PaymentTypeGlobal = "global"
	PaymentTypeOther  = "other"

	USDModeARS     = "ars"
	USDModeUSD     = "usd"
	USDModeUnknown = "unknown"
)

type PaymentMethod struct {
	model.Model

	ID         int64      `json:"id"`
	Name       string     `json:"name"`
	Type       string     `json:"type"`
	USDMode    *string    `json:"usd_mode" db:"usd_mode"`
	ClosingDay *int       `json:"closing_day" db:"closing_day"`
	DueDay     *int       `json:"due_day" db:"due_day"`
	ArchivedAt *time.Time `json:"archived_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

func (PaymentMethod) TableName() string { return "payment_methods" }

func (m PaymentMethod) Archived() bool {
	return m.ArchivedAt != nil
}
