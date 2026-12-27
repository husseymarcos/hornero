package invitations

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"net/http"

	"github.com/go-webauthn/webauthn/protocol"
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/access"
)

const invalidInviteMessage = "La invitación no es válida o venció."

func Show(r *web.Request) *web.Response {
	invite, err := access.FindValidInvite(r, r.PathValue("token"))
	if err != nil {
		if errors.Is(err, access.ErrInvalidInvite) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	head.Merge(r, head.Head{Title: "Invitación"})

	return inertia.Render("Invitation", inertia.Props{"token": r.PathValue("token"), "expiresAt": invite.ExpiresAt})
}

func Options(r *web.Request) *web.Response {
	invite, err := access.FindValidInvite(r, r.PathValue("token"))
	if err != nil {
		if errors.Is(err, access.ErrInvalidInvite) {
			return jsonError(http.StatusNotFound, invalidInviteMessage)
		}
		return web.Fail(err)
	}
	owner, err := access.FindOwner(r)
	if err != nil {
		return web.Fail(err)
	}
	if owner == nil {
		return jsonError(http.StatusNotFound, invalidInviteMessage)
	}
	w, err := access.NewWebAuthn(r)
	if err != nil {
		return jsonError(http.StatusInternalServerError, "El acceso no está configurado.")
	}
	account, err := access.LoadOwner(r, owner)
	if err != nil {
		return web.Fail(err)
	}
	creation, session, err := access.BeginRegistration(w, account)
	if err != nil {
		return web.Fail(err)
	}
	inviteID := invite.ID
	token, err := access.StartChallenge(r, access.PurposeInvite, &owner.ID, &inviteID, *session)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"token": token, "options": creation})
}

type registerForm struct {
	Token      string         `json:"token"`
	Name       string         `json:"name"`
	Credential jsontext.Value `json:"credential"`
}

func Store(r *web.Request) *web.Response {
	rawInvite := r.PathValue("token")
	invite, err := access.FindValidInvite(r, rawInvite)
	if err != nil {
		if errors.Is(err, access.ErrInvalidInvite) {
			return jsonError(http.StatusNotFound, invalidInviteMessage)
		}
		return web.Fail(err)
	}
	form, err := r.JSON[registerForm]()
	if err != nil {
		return jsonError(http.StatusUnprocessableEntity, invalidInviteMessage)
	}
	owner, err := access.FindOwner(r)
	if err != nil {
		return web.Fail(err)
	}
	if owner == nil {
		return jsonError(http.StatusNotFound, invalidInviteMessage)
	}
	challenge, session, err := access.ConsumeChallenge(r, access.PurposeInvite, form.Token)
	if err != nil || challenge.UserID == nil || *challenge.UserID != owner.ID ||
		challenge.InviteID == nil || *challenge.InviteID != invite.ID {
		return jsonError(http.StatusUnprocessableEntity, invalidInviteMessage)
	}
	parsed, err := protocol.ParseCredentialCreationResponseBytes([]byte(form.Credential))
	if err != nil {
		return jsonError(http.StatusUnprocessableEntity, invalidInviteMessage)
	}
	w, err := access.NewWebAuthn(r)
	if err != nil {
		return jsonError(http.StatusInternalServerError, "El acceso no está configurado.")
	}
	account, err := access.LoadOwner(r, owner)
	if err != nil {
		return web.Fail(err)
	}
	credential, err := w.CreateCredential(account, *session, parsed)
	if err != nil {
		return jsonError(http.StatusUnprocessableEntity, invalidInviteMessage)
	}
	name, err := access.CleanPasskeyName(form.Name)
	if err != nil {
		return jsonError(http.StatusUnprocessableEntity, "El nombre puede tener hasta 60 caracteres.")
	}

	var recoveryCode string
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := access.UseInvite(ctx, invite); err != nil {
			return err
		}
		count, err := access.CountPasskeys(ctx, owner.ID)
		if err != nil {
			return err
		}
		if _, err := access.AddPasskey(ctx, owner.ID, name, credential); err != nil {
			return err
		}
		if count == 0 {
			code, err := access.InitializeRecoveryCode(ctx, owner.ID)
			if err != nil {
				return err
			}
			recoveryCode = code
		}

		return nil
	})
	if err != nil {
		switch {
		case errors.Is(err, access.ErrInvalidInvite):
			return jsonError(http.StatusNotFound, invalidInviteMessage)
		case errors.Is(err, access.ErrPasskeyExists):
			return jsonError(http.StatusUnprocessableEntity, "Ya existe una passkey con este dispositivo.")
		default:
			return web.Fail(err)
		}
	}
	if recoveryCode != "" {
		r.Session().Flash("recovery_code", recoveryCode)
	}
	if err := auth.Login(r, owner, true); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{"redirect": "/ajustes"})
}

func jsonError(status int, message string) *web.Response {
	return web.JSON(map[string]string{"message": message}).WithStatus(status)
}
