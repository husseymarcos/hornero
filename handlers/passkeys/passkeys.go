package passkeys

import (
	"encoding/json/jsontext"
	"errors"
	"net/http"

	"github.com/go-webauthn/webauthn/protocol"
	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/access"
	"app/models"
)

func Options(r *web.Request) *web.Response {
	owner := models.CurrentUser(r)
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
	token, err := access.StartChallenge(r, access.PurposeSettings, &owner.ID, nil, *session)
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

func Store(r *web.Request) *web.Response {
	owner := models.CurrentUser(r)
	form, err := r.JSON[passkeyForm]()
	if err != nil {
		return jsonError(http.StatusUnprocessableEntity, "No se pudo agregar la passkey.")
	}
	challenge, session, err := access.ConsumeChallenge(r, access.PurposeSettings, form.Token)
	if err != nil || challenge.UserID == nil || *challenge.UserID != owner.ID {
		return jsonError(http.StatusUnprocessableEntity, "No se pudo agregar la passkey.")
	}
	parsed, err := protocol.ParseCredentialCreationResponseBytes([]byte(form.Credential))
	if err != nil {
		return jsonError(http.StatusUnprocessableEntity, "No se pudo agregar la passkey.")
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
		return jsonError(http.StatusUnprocessableEntity, "No se pudo agregar la passkey.")
	}
	name, err := access.CleanPasskeyName(form.Name)
	if err != nil {
		return jsonError(http.StatusUnprocessableEntity, "El nombre puede tener hasta 60 caracteres.")
	}
	passkey, err := access.AddPasskey(r, owner.ID, name, credential)
	if err != nil {
		if errors.Is(err, access.ErrPasskeyExists) {
			return jsonError(http.StatusUnprocessableEntity, "Ya existe una passkey con este dispositivo.")
		}
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"passkey": passkey})
}

func Destroy(r *web.Request) *web.Response {
	owner := models.CurrentUser(r)
	passkeyID, err := r.PathInt("passkey")
	if err != nil {
		return jsonError(http.StatusNotFound, "No se encontró la passkey.")
	}
	if err := access.DeletePasskey(r, owner.ID, passkeyID); err != nil {
		switch {
		case errors.Is(err, access.ErrLastPasskey):
			return jsonError(http.StatusUnprocessableEntity, "No podés borrar la última passkey.")
		case db.IsNotFound(err):
			return jsonError(http.StatusNotFound, "No se encontró la passkey.")
		default:
			return web.Fail(err)
		}
	}

	return web.JSON(map[string]bool{"ok": true})
}

func RotateRecovery(r *web.Request) *web.Response {
	owner := models.CurrentUser(r)
	code, err := access.RotateRecoveryCode(r, owner.ID)
	if err != nil {
		return web.Fail(err)
	}
	r.Session().Flash("recovery_code", code)

	return web.Redirect("/ajustes")
}

func jsonError(status int, message string) *web.Response {
	return web.JSON(map[string]string{"message": message}).WithStatus(status)
}
