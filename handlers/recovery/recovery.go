package recovery

import (
	"encoding/json/jsontext"
	"errors"
	"net/http"

	"github.com/go-webauthn/webauthn/protocol"
	"go.laravel.com/auth"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/access"
)

const expiredRecoveryMessage = "Tu recuperación venció. Ingresá un código de nuevo."

type codeForm struct {
	Code string `json:"code"`
}

func (f *codeForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code,
			rule.Required.Message("Ingresá tu código de recuperación."),
			rule.Max(64).Message("El código no es válido."),
		),
	)
}

func Show(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "Recuperar acceso"})

	return inertia.Render("Recovery", inertia.Props{})
}

func Store(r *web.Request) *web.Response {
	key := access.RecoveryAttemptKey(r)
	if err := access.CheckAttempts(r, key); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[codeForm]()
	if err != nil {
		return web.Fail(err)
	}
	owner, oldHash, err := access.AuthenticateRecoveryCode(r, form.Code)
	if err != nil {
		if errors.Is(err, access.ErrInvalidRecoveryCode) {
			return failedRecovery(r, key)
		}
		return web.Fail(err)
	}
	newCode, err := access.ReplaceRecoveryCode(r, owner.ID, oldHash)
	if err != nil {
		if errors.Is(err, access.ErrInvalidRecoveryCode) {
			return failedRecovery(r, key)
		}
		return web.Fail(err)
	}
	if err := access.ClearAttempts(r, key); err != nil {
		return web.Fail(err)
	}
	access.AuthorizeRecovery(r, owner.ID)
	access.RememberRecoveryCode(r, newCode)

	return web.Redirect("/recuperar/passkey")
}

func failedRecovery(r *web.Request, key string) *web.Response {
	if err := access.HitAttempt(r, key); err != nil {
		return web.Fail(err)
	}

	return web.Invalid("code", "El código no es válido.")
}

func PasskeyShow(r *web.Request) *web.Response {
	_, ok, err := access.RecoveryOwner(r)
	if err != nil {
		return web.Fail(err)
	}
	if !ok {
		return web.Redirect("/recuperar")
	}
	code := access.PullRecoveryCode(r)
	head.Merge(r, head.Head{Title: "Nueva passkey"})

	return inertia.Render("RecoveryPasskey", inertia.Props{"recoveryCode": code})
}

func PasskeyOptions(r *web.Request) *web.Response {
	owner, ok, err := access.RecoveryOwner(r)
	if err != nil {
		return web.Fail(err)
	}
	if !ok {
		return jsonError(http.StatusUnauthorized, expiredRecoveryMessage)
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
	token, err := access.StartChallenge(r, access.PurposeRecovery, &owner.ID, nil, *session)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"token": token, "options": creation})
}

type passkeyForm struct {
	Token      string         `json:"token"`
	Name       string         `json:"name"`
	Credential jsontext.Value `json:"credential"`
}

func PasskeyStore(r *web.Request) *web.Response {
	owner, ok, err := access.RecoveryOwner(r)
	if err != nil {
		return web.Fail(err)
	}
	if !ok {
		return jsonError(http.StatusUnauthorized, expiredRecoveryMessage)
	}
	form, err := r.JSON[passkeyForm]()
	if err != nil {
		return jsonError(http.StatusUnprocessableEntity, "No se pudo registrar la passkey.")
	}
	challenge, session, err := access.ConsumeChallenge(r, access.PurposeRecovery, form.Token)
	if err != nil || challenge.UserID == nil || *challenge.UserID != owner.ID {
		return jsonError(http.StatusUnprocessableEntity, "No se pudo registrar la passkey.")
	}
	parsed, err := protocol.ParseCredentialCreationResponseBytes([]byte(form.Credential))
	if err != nil {
		return jsonError(http.StatusUnprocessableEntity, "No se pudo registrar la passkey.")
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
		return jsonError(http.StatusUnprocessableEntity, "No se pudo registrar la passkey.")
	}
	name, err := access.CleanPasskeyName(form.Name)
	if err != nil {
		return jsonError(http.StatusUnprocessableEntity, "El nombre puede tener hasta 60 caracteres.")
	}
	if _, err := access.AddPasskey(r, owner.ID, name, credential); err != nil {
		if errors.Is(err, access.ErrPasskeyExists) {
			return jsonError(http.StatusUnprocessableEntity, "Ya existe una passkey con este dispositivo.")
		}
		return web.Fail(err)
	}
	access.ClearRecovery(r)
	access.ClearRecoveryCode(r)
	if err := auth.Login(r, owner, true); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{"redirect": "/ajustes"})
}

func jsonError(status int, message string) *web.Response {
	return web.JSON(map[string]string{"message": message}).WithStatus(status)
}
