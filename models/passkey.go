package models

import (
	"time"

	"github.com/go-webauthn/webauthn/webauthn"
	"go.laravel.com/crypt"
)

type Passkey struct {
	ID           int64                                 `json:"id"`
	UserID       int64                                 `json:"-"`
	Name         string                                `json:"name"`
	CredentialID string                                `json:"-"`
	Credential   *crypt.Encrypted[webauthn.Credential] `json:"-" db:"credential"`
	LastUsedAt   *time.Time                            `json:"last_used_at"`
	CreatedAt    time.Time                             `json:"created_at"`
	UpdatedAt    time.Time                             `json:"updated_at"`
}
