package models

import (
	"time"

	"go.laravel.com/model"
)

type Rate struct {
	model.Model

	ID              int64     `json:"id"`
	House           string    `json:"house"`
	Cents           int64     `json:"cents"`
	SourceUpdatedAt time.Time `json:"source_updated_at"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}
