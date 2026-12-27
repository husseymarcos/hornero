package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/add"
	"app/handlers/home"
	"app/handlers/settings"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", home.Show)
	route.Get("/agregar", add.Show)
	route.Get("/ajustes", settings.Show)

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
