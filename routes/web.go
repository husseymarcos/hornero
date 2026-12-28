package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/dataexports"
	"app/handlers/home"
	"app/handlers/invitations"
	"app/handlers/notifications"
	"app/handlers/passkeys"
	"app/handlers/paymentcharges"
	"app/handlers/paymentends"
	"app/handlers/paymentmethodarchives"
	"app/handlers/paymentmethods"
	"app/handlers/paymentpauses"
	"app/handlers/paymentpreviews"
	"app/handlers/payments"
	"app/handlers/pwa"
	"app/handlers/recovery"
	"app/handlers/sessions"
	"app/handlers/settings"
	"app/handlers/taxresets"
	"app/handlers/taxsettings"
)

func Web(route *routing.Router, cfg *config.Config) {
	if cfg.App.Env == config.Local || cfg.App.Env == config.Testing {
		route.Get("/design-system", func(*web.Request) *web.Response { return inertia.Render("DesignSystem") })
	}

	route.Get("/landing", func(*web.Request) *web.Response {
		return inertia.Render("Landing")
	}).Name("landing")

	route.Get("/manifest.webmanifest", pwa.Manifest)
	route.Get("/sw.js", pwa.ServiceWorker)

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
	app.Get("/agregar", payments.Create).Name("payments.create")
	app.Get("/pagos", payments.Index).Name("payments.index")
	app.Post("/pagos", payments.Store).Name("payments.store")
	app.Post("/pagos/vista-previa", paymentpreviews.Store).Name("payments.preview")
	app.Get("/pagos/{pago}", payments.Show).Name("payments.show")
	app.Get("/pagos/{pago}/editar", payments.Edit).Name("payments.edit")
	app.Put("/pagos/{pago}", payments.Update).Name("payments.update")
	app.Delete("/pagos/{pago}", payments.Destroy).Name("payments.destroy")
	app.Post("/pagos/{pago}/pausa", paymentpauses.Store)
	app.Delete("/pagos/{pago}/pausa", paymentpauses.Destroy)
	app.Post("/pagos/{pago}/fin", paymentends.Store)
	app.Post("/pagos/{pago}/cobros/adelantado", paymentcharges.Advance)
	app.Post("/pagos/{pago}/cobros/{cobro}/pagado", paymentcharges.Pay)
	app.Post("/pagos/{pago}/cobros/{cobro}/omitido", paymentcharges.Omit)
	app.Delete("/pagos/{pago}/cobros/{cobro}/estado", paymentcharges.Undo)
	app.Get("/ajustes", settings.Show).Name("settings")
	app.Get("/ajustes/datos", dataexports.Show).Name("settings.data")
	app.Post("/salir", sessions.Destroy)
	app.Post("/ajustes/passkeys/opciones", passkeys.Options)
	app.Post("/ajustes/passkeys", passkeys.Store)
	app.Delete("/ajustes/passkeys/{passkey}", passkeys.Destroy)
	app.Post("/ajustes/recuperacion", passkeys.RotateRecovery)
	app.Put("/ajustes/impuestos", taxsettings.Update)
	app.Post("/ajustes/impuestos/restablecer", taxresets.Store)
	app.Put("/ajustes/avisos", notifications.UpdateSettings)
	app.Post("/ajustes/avisos", notifications.Subscribe)
	app.Post("/ajustes/avisos/prueba", notifications.Test)
	app.Delete("/ajustes/avisos/{aviso}", notifications.Destroy)
	app.Post("/ajustes/medios", paymentmethods.Store)
	app.Post("/ajustes/medios/{medio}/archivo", paymentmethodarchives.Store)
	app.Delete("/ajustes/medios/{medio}/archivo", paymentmethodarchives.Destroy)
	app.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
