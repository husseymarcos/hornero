package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
)

type PushDelivery struct {
	model.Model

	ID             int64     `json:"id"`
	SubscriptionID int64     `json:"subscription_id" db:"subscription_id"`
	SentOn         date.Date `json:"sent_on" db:"sent_on"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (PushDelivery) TableName() string { return "push_deliveries" }
