package access

import (
	"context"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func InviteOwner(ctx context.Context) (*models.User, string, error) {
	var (
		owner *models.User
		token string
	)
	err := db.Transaction(ctx, func(ctx context.Context) error {
		var err error
		owner, err = EnsureOwner(ctx)
		if err != nil {
			return err
		}
		if _, err := model.Query[models.OwnerInvite]().Delete(ctx); err != nil {
			return err
		}
		token, err = randomToken(32)
		if err != nil {
			return err
		}
		invite := models.OwnerInvite{
			TokenHash: hashSecret(token),
			ExpiresAt: date.Now(ctx).Add(InviteLifetime),
		}

		return model.Create(ctx, &invite)
	})
	if err != nil {
		return nil, "", err
	}

	return owner, token, nil
}

func InviteLink(ctx context.Context, token string) string {
	return strings.TrimRight(config.From(ctx).App.URL, "/") + "/invitacion/" + token
}

func FindValidInvite(ctx context.Context, token string) (*models.OwnerInvite, error) {
	if token == "" {
		return nil, ErrInvalidInvite
	}
	invite, err := model.Query[models.OwnerInvite]().
		WhereEq("token_hash", hashSecret(token)).
		WhereNull("used_at").
		Where("expires_at", ">", date.Now(ctx)).
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, ErrInvalidInvite
		}
		return nil, err
	}

	return &invite, nil
}

func UseInvite(ctx context.Context, invite *models.OwnerInvite) error {
	now := date.Now(ctx)
	updated, err := model.Query[models.OwnerInvite]().
		WhereEq("id", invite.ID).
		WhereNull("used_at").
		Where("expires_at", ">", now).
		Update(ctx, db.Values{"used_at": now})
	if err != nil {
		return err
	}
	if updated != 1 {
		return ErrInvalidInvite
	}

	return nil
}
