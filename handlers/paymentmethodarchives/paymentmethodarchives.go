package paymentmethodarchives

import (
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/paymentmethods"
)

func Store(r *web.Request) *web.Response {
	id, err := r.PathInt("medio")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	if err := paymentmethods.Archive(r, id); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	return web.Redirect("/ajustes").With("status", "Medio de pago archivado.")
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("medio")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	if err := paymentmethods.Unarchive(r, id); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	return web.Redirect("/ajustes").With("status", "Medio de pago reactivado.")
}
