package sessions

import (
	"encoding/json/jsontext"
	"net/http"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"go.laravel.com/auth"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/access"
	"app/models"
)

const loginFailedMessage = "No se pudo entrar. Probá de nuevo."

func Show(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "Entrar"})

	return inertia.Render("Login", inertia.Props{})
}

func Options(r *web.Request) *web.Response {
	w, err := access.NewWebAuthn(r)
	if err != nil {
		return jsonError(http.StatusInternalServerError, "El acceso no está configurado.")
	}
	assertion, session, err := access.BeginLogin(w)
	if err != nil {
		return jsonError(http.StatusInternalServerError, "No se pudo iniciar el acceso.")
	}
	token, err := access.StartChallenge(r, access.PurposeLogin, nil, nil, *session)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"token": token, "options": assertion})
}

type verifyForm struct {
	Token      string         `json:"token"`
	Credential jsontext.Value `json:"credential"`
}

func Verify(r *web.Request) *web.Response {
	key := access.LoginAttemptKey(r)
	if err := access.CheckAttempts(r, key); err != nil {
		return web.Fail(err)
	}
	form, err := r.JSON[verifyForm]()
	if err != nil {
		return failedLogin(r, key)
	}
	_, session, err := access.ConsumeChallenge(r, access.PurposeLogin, form.Token)
	if err != nil {
		return failedLogin(r, key)
	}
	parsed, err := protocol.ParseCredentialRequestResponseBytes([]byte(form.Credential))
	if err != nil {
		return failedLogin(r, key)
	}
	w, err := access.NewWebAuthn(r)
	if err != nil {
		return jsonError(http.StatusInternalServerError, "El acceso no está configurado.")
	}

	var (
		resolved *access.Owner
		passkey  *models.Passkey
	)
	handler := func(rawID, _ []byte) (webauthn.User, error) {
		owner, found, err := access.DiscoverOwner(r, rawID)
		if err != nil {
			return nil, err
		}
		resolved, passkey = owner, found

		return owner, nil
	}

	validatedUser, validatedCredential, err := w.ValidatePasskeyLogin(handler, *session, parsed)
	if err != nil || resolved == nil || passkey == nil {
		return failedLogin(r, key)
	}
	owner, ok := validatedUser.(*access.Owner)
	if !ok {
		return failedLogin(r, key)
	}
	if err := access.SavePasskeyUsage(r, passkey, validatedCredential); err != nil {
		return web.Fail(err)
	}
	if err := access.ClearAttempts(r, key); err != nil {
		return web.Fail(err)
	}
	if err := auth.Login(r, owner.Account, true); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{"redirect": "/"})
}

func failedLogin(r *web.Request, key string) *web.Response {
	if err := access.HitAttempt(r, key); err != nil {
		return web.Fail(err)
	}

	return jsonError(http.StatusUnprocessableEntity, loginFailedMessage)
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}
	inertia.ClearHistory(r)

	return web.Redirect("/entrar")
}

func jsonError(status int, message string) *web.Response {
	return web.JSON(map[string]string{"message": message}).WithStatus(status)
}
