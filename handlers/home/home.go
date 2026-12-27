package home

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/payments"
)

func Show(r *web.Request) *web.Response {
	if _, err := payments.PersistDue(r); err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Home", inertia.Props{})
}
