package models

import (
	"time"

	"go.laravel.com/model"
)

type PushSubscription struct {
	model.Model

	ID           int64     `json:"id"`
	Endpoint     string    `json:"-"`
	EndpointHash string    `json:"-"`
	P256DH       string    `json:"-" db:"p256dh"`
	Auth         string    `json:"-"`
	Name         string    `json:"name"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (PushSubscription) TableName() string { return "push_subscriptions" }
