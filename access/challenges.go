package access

import (
	"context"
	"encoding/json/v2"

	"github.com/go-webauthn/webauthn/webauthn"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func StartChallenge(ctx context.Context, purpose string, userID, inviteID *int64, sessionData webauthn.SessionData) (string, error) {
	token, err := randomToken(32)
	if err != nil {
		return "", err
	}
	data, err := json.Marshal(sessionData)
	if err != nil {
		return "", err
	}
	challenge := models.WebAuthnChallenge{
		TokenHash: hashSecret(token),
		Purpose:   purpose,
		UserID:    userID,
		InviteID:  inviteID,
		Data:      string(data),
		ExpiresAt: date.Now(ctx).Add(ChallengeLifetime),
	}
	if err := model.Create(ctx, &challenge); err != nil {
		return "", err
	}

	return token, nil
}

func ConsumeChallenge(ctx context.Context, purpose, token string) (*models.WebAuthnChallenge, *webauthn.SessionData, error) {
	if token == "" {
		return nil, nil, ErrInvalidChallenge
	}
	now := date.Now(ctx)
	updated, err := model.Query[models.WebAuthnChallenge]().
		WhereEq("token_hash", hashSecret(token)).
		WhereEq("purpose", purpose).
		WhereNull("used_at").
		Where("expires_at", ">", now).
		Update(ctx, db.Values{"used_at": now})
	if err != nil {
		return nil, nil, err
	}
	if updated != 1 {
		return nil, nil, ErrInvalidChallenge
	}
	challenge, err := model.Query[models.WebAuthnChallenge]().
		WhereEq("token_hash", hashSecret(token)).
		WhereEq("purpose", purpose).
		First(ctx)
	if err != nil {
		return nil, nil, err
	}
	var sessionData webauthn.SessionData
	if err := json.Unmarshal([]byte(challenge.Data), &sessionData); err != nil {
		return nil, nil, err
	}

	return &challenge, &sessionData, nil
}
