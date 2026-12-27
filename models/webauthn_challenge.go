package models

import "time"

func (WebAuthnChallenge) TableName() string { return "webauthn_challenges" }

type WebAuthnChallenge struct {
	ID        int64      `json:"id"`
	TokenHash string     `json:"-"`
	Purpose   string     `json:"purpose"`
	UserID    *int64     `json:"-"`
	InviteID  *int64     `json:"-"`
	Data      string     `json:"-"`
	ExpiresAt time.Time  `json:"expires_at"`
	UsedAt    *time.Time `json:"-"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}
