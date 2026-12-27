package bootstrap

import (
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/head"
	"go.laravel.com/httpclient"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
		Views: resources.Views,

		HTTP: func(client *httpclient.Client) *httpclient.Client {
			return client.Timeout(10 * time.Second).TotalTimeout(10 * time.Second)
		},

		Head: head.Config{
			Defaults: head.Head{
				Description: "Calendario personal de pagos fijos, con el precio final en pesos y los impuestos argentinos.",
				ThemeColors: []head.ThemeColor{{Color: "#FEE504"}},
				Icons: []head.Icon{
					{Href: "/favicon.svg", Type: "image/svg+xml"},
					{Href: "/favicon-32x32.png", Type: "image/png", Sizes: "32x32"},
					head.AppleTouchIcon("/apple-touch-icon.png", "180x180"),
				},
			},
		},

		Drivers:    []db.Driver{sqlite.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

func share(r *web.Request) (inertia.Props, error) {
	return inertia.Props{
		"name":   config.From(r).App.Name,
		"status": r.Session().Get("status"),
	}, nil
}
