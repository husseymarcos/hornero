package access

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base32"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

const (
	SessionLifetime      = 90 * 24 * time.Hour
	InviteLifetime       = 15 * time.Minute
	ChallengeLifetime    = 5 * time.Minute
	RecoveryAuthLifetime = 15 * time.Minute
	MaxPasskeyNameRunes  = 60
	defaultOwnerName     = "Hornero"
	defaultPasskeyName   = "Passkey"
)

const (
	PurposeLogin    = "login"
	PurposeInvite   = "invite"
	PurposeSettings = "settings"
	PurposeRecovery = "recovery"
)

var (
	ErrInvalidChallenge    = errors.New("invalid challenge")
	ErrInvalidInvite       = errors.New("invalid invite")
	ErrInvalidRecoveryCode = errors.New("invalid recovery code")
	ErrLastPasskey         = errors.New("cannot delete the last passkey")
	ErrPasskeyExists       = errors.New("passkey already exists")
	ErrPasskeyNameTooLong  = errors.New("passkey name is too long")
	ErrUnknownCredential   = errors.New("unknown credential")
)

func FindOwner(ctx context.Context) (*models.User, error) {
	owner, err := model.Query[models.User]().OrderBy("id").First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &owner, nil
}

func EnsureOwner(ctx context.Context) (*models.User, error) {
	owner, err := FindOwner(ctx)
	if err != nil {
		return nil, err
	}
	if owner != nil {
		if owner.WebAuthnHandle == "" {
			handle, err := randomToken(32)
			if err != nil {
				return nil, err
			}
			if err := model.Update(ctx, owner, db.Values{"webauthn_handle": handle}); err != nil {
				return nil, err
			}
		}

		return owner, nil
	}

	handle, err := randomToken(32)
	if err != nil {
		return nil, err
	}
	owner = &models.User{Name: defaultOwnerName, WebAuthnHandle: handle}
	if err := model.Create(ctx, owner); err != nil {
		return nil, err
	}

	return owner, nil
}

func CleanPasskeyName(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	if name == "" {
		return defaultPasskeyName, nil
	}
	if utf8.RuneCountInString(name) > MaxPasskeyNameRunes {
		return "", ErrPasskeyNameTooLong
	}

	return name, nil
}

func randomToken(bytes int) (string, error) {
	buffer := make([]byte, bytes)
	if _, err := rand.Read(buffer); err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(buffer), nil
}

func hashSecret(secret string) string {
	sum := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(sum[:])
}

func newRecoveryCode() (plain, hash string, err error) {
	buffer := make([]byte, 15)
	if _, err = rand.Read(buffer); err != nil {
		return "", "", err
	}
	encoded := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(buffer)
	groups := make([]string, 0, len(encoded)/4)
	for i := 0; i < len(encoded); i += 4 {
		groups = append(groups, encoded[i:i+4])
	}
	plain = strings.Join(groups, "-")

	return plain, hashSecret(normalizeRecoveryCode(plain)), nil
}

func normalizeRecoveryCode(code string) string {
	code = strings.ToUpper(code)

	return strings.Map(func(r rune) rune {
		if r == '-' || r == ' ' || r == '\t' || r == '\n' || r == '\r' {
			return -1
		}
		return r
	}, code)
}

func recoveryCodeHash(code string) string {
	return hashSecret(normalizeRecoveryCode(code))
}

func AuthenticateRecoveryCode(ctx context.Context, code string) (*models.User, string, error) {
	owner, err := FindOwner(ctx)
	if err != nil {
		return nil, "", err
	}
	if owner == nil || owner.RecoveryCodeHash == nil {
		return nil, "", ErrInvalidRecoveryCode
	}
	hash := recoveryCodeHash(code)
	if subtle.ConstantTimeCompare([]byte(hash), []byte(*owner.RecoveryCodeHash)) != 1 {
		return nil, "", ErrInvalidRecoveryCode
	}

	return owner, *owner.RecoveryCodeHash, nil
}

func RotateRecoveryCode(ctx context.Context, userID int64) (string, error) {
	code, hash, err := newRecoveryCode()
	if err != nil {
		return "", err
	}
	updated, err := model.Query[models.User]().WhereEq("id", userID).
		Update(ctx, db.Values{"recovery_code_hash": hash})
	if err != nil {
		return "", err
	}
	if updated != 1 {
		return "", &db.NotFoundError{Table: "users"}
	}

	return code, nil
}

func ReplaceRecoveryCode(ctx context.Context, userID int64, expectedHash string) (string, error) {
	code, hash, err := newRecoveryCode()
	if err != nil {
		return "", err
	}
	updated, err := model.Query[models.User]().
		WhereEq("id", userID).
		WhereEq("recovery_code_hash", expectedHash).
		Update(ctx, db.Values{"recovery_code_hash": hash})
	if err != nil {
		return "", err
	}
	if updated != 1 {
		return "", ErrInvalidRecoveryCode
	}

	return code, nil
}

func InitializeRecoveryCode(ctx context.Context, userID int64) (string, error) {
	code, hash, err := newRecoveryCode()
	if err != nil {
		return "", err
	}
	updated, err := model.Query[models.User]().
		WhereEq("id", userID).
		WhereNull("recovery_code_hash").
		Update(ctx, db.Values{"recovery_code_hash": hash})
	if err != nil {
		return "", err
	}
	if updated != 1 {
		return "", nil
	}

	return code, nil
}
