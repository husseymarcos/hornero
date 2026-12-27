package access

import (
	"context"
	"encoding/base64"

	"github.com/go-webauthn/webauthn/webauthn"
	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func encodeBase64URL(value []byte) string {
	return base64.RawURLEncoding.EncodeToString(value)
}

func decodeBase64URL(value string) ([]byte, error) {
	return base64.RawURLEncoding.DecodeString(value)
}

func PasskeysFor(ctx context.Context, userID int64) ([]models.Passkey, error) {
	return model.Query[models.Passkey]().
		WhereEq("user_id", userID).
		OrderBy("id").
		Get(ctx)
}

func CountPasskeys(ctx context.Context, userID int64) (int, error) {
	return model.Query[models.Passkey]().WhereEq("user_id", userID).Count(ctx)
}

func AddPasskey(ctx context.Context, userID int64, rawName string, credential *webauthn.Credential) (*models.Passkey, error) {
	name, err := CleanPasskeyName(rawName)
	if err != nil {
		return nil, err
	}
	encrypted := crypt.NewEncrypted(*credential)
	passkey := models.Passkey{
		UserID:       userID,
		Name:         name,
		CredentialID: encodeBase64URL(credential.ID),
		Credential:   &encrypted,
	}
	if err := model.Create(ctx, &passkey); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, ErrPasskeyExists
		}
		return nil, err
	}

	return &passkey, nil
}

func SavePasskeyUsage(ctx context.Context, passkey *models.Passkey, credential *webauthn.Credential) error {
	now := date.Now(ctx)
	if err := model.Update(ctx, passkey, db.Values{
		"credential":   *credential,
		"last_used_at": now,
	}); err != nil {
		return err
	}
	passkey.LastUsedAt = &now
	encrypted := crypt.NewEncrypted(*credential)
	passkey.Credential = &encrypted

	return nil
}

func DeletePasskey(ctx context.Context, userID, passkeyID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		count, err := CountPasskeys(ctx, userID)
		if err != nil {
			return err
		}
		if count <= 1 {
			return ErrLastPasskey
		}
		passkey, err := model.Query[models.Passkey]().
			WhereEq("id", passkeyID).
			WhereEq("user_id", userID).
			First(ctx)
		if err != nil {
			return err
		}

		return model.Delete(ctx, &passkey)
	})
}
