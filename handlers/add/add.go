package add

import (
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/paymentmethods"
)

func Show(r *web.Request) *web.Response {
	methods, err := paymentmethods.Available(r)
	if err != nil {
		return web.Fail(err)
	}
	head.Merge(r, head.Head{Title: "Agregar"})

	return inertia.Render("Add", inertia.Props{"paymentMethods": methods})
}
