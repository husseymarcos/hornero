package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/add"
	"app/handlers/home"
	"app/handlers/invitations"
	"app/handlers/passkeys"
	"app/handlers/paymentmethodarchives"
	"app/handlers/paymentmethods"
	"app/handlers/recovery"
	"app/handlers/sessions"
	"app/handlers/settings"
	"app/handlers/taxresets"
	"app/handlers/taxsettings"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/entrar", sessions.Show).Name("login").Middleware(auth.RedirectIfAuthenticated{})
	route.Post("/entrar/opciones", sessions.Options)
	route.Post("/entrar/verificar", sessions.Verify)

	route.Get("/invitacion/{token}", invitations.Show)
	route.Post("/invitacion/{token}/opciones", invitations.Options)
	route.Post("/invitacion/{token}", invitations.Store)

	route.Get("/recuperar", recovery.Show)
	route.Post("/recuperar", recovery.Store)
	route.Get("/recuperar/passkey", recovery.PasskeyShow)
	route.Post("/recuperar/passkey/opciones", recovery.PasskeyOptions)
	route.Post("/recuperar/passkey", recovery.PasskeyStore)

	app := route.Middleware(auth.Authenticate{})
	app.Get("/", home.Show).Name("home")
	app.Get("/agregar", add.Show)
	app.Get("/ajustes", settings.Show)
	app.Post("/salir", sessions.Destroy)
	app.Post("/ajustes/passkeys/opciones", passkeys.Options)
	app.Post("/ajustes/passkeys", passkeys.Store)
	app.Delete("/ajustes/passkeys/{passkey}", passkeys.Destroy)
	app.Post("/ajustes/recuperacion", passkeys.RotateRecovery)
	app.Put("/ajustes/impuestos", taxsettings.Update)
	app.Post("/ajustes/impuestos/restablecer", taxresets.Store)
	app.Post("/ajustes/medios", paymentmethods.Store)
	app.Post("/ajustes/medios/{medio}/archivo", paymentmethodarchives.Store)
	app.Delete("/ajustes/medios/{medio}/archivo", paymentmethodarchives.Destroy)
	app.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
