package models

import (
	"time"

	"go.laravel.com/model"
)

type Settings struct {
	model.Model

	ID           int64     `json:"id"`
	IVABps       int64     `json:"iva_bps" db:"iva_bps"`
	IIBBBps      int64     `json:"iibb_bps" db:"iibb_bps"`
	GananciasBps int64     `json:"ganancias_bps" db:"ganancias_bps"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (Settings) TableName() string { return "settings" }
