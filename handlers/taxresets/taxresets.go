package taxresets

import (
	"go.laravel.com/web"

	"app/taxes"
)

func Store(r *web.Request) *web.Response {
	if err := taxes.Reset(r); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/ajustes").With("status", "Impuestos restablecidos.")
}
