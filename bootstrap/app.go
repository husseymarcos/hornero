package bootstrap

import (
	"net/http"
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

	"app/access"
	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/logging"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Configure: configure,
		Routes: laravel.Routes{
			Web:    routes.Web,
			Health: "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			// En producción kamal-proxy termina TLS y manda X-Forwarded-*.
			// Confiar solo en proxies de las redes privadas de Docker.
			m.TrustedProxies = []string{"127.0.0.0/8", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16"}

			m.Web.Append(auth.Session[models.User]{RememberFor: access.SessionLifetime})

			m.Web.Append(inertia.Middleware{
				Share:          share,
				ErrorPage:      "Error",
				EncryptHistory: true,
			})
		},
		Views: resources.Views,

		LogHandler: logging.Redact,

		HTTP: func(client *httpclient.Client) *httpclient.Client {
			return client.Timeout(10 * time.Second).TotalTimeout(10 * time.Second)
		},

		Errors: web.Errors{
			DontFlash: []string{"apodo"},
		},

		Head: head.Config{
			Defaults: head.Head{
				Description: "Calendario personal de pagos fijos, con el precio final en pesos y los impuestos argentinos.",
				ThemeColors: []head.ThemeColor{{Color: "#FEE504"}},
				Manifest:    "/manifest.webmanifest",
				Icons: []head.Icon{
					{Href: "/favicon.svg", Type: "image/svg+xml"},
					{Href: "/favicon-32x32.png", Type: "image/png", Sizes: "32x32"},
					head.AppleTouchIcon("/apple-touch-icon.png", "180x180"),
				},
				Meta: map[string]string{
					"apple-mobile-web-app-capable": "yes",
					"apple-mobile-web-app-title":   "Hornero",
					"mobile-web-app-capable":       "yes",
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

func configure(cfg *config.Config, env *config.Env) {
	for name, disk := range cfg.Filesystems.Disks {
		if local, ok := disk.(config.LocalDisk); ok {
			local.Mount = ""
			cfg.Filesystems.Disks[name] = local
		}
	}
	cfg.Session.Lifetime = access.SessionLifetime
	cfg.Session.ExpireOnClose = false
	cfg.Session.HTTPOnly = true
	cfg.Session.SameSite = http.SameSiteLaxMode
	if cfg.App.Env == config.Production {
		cfg.Session.Secure = config.SecureAlways
		// Sin APP_KEY las sesiones y cookies cifradas no funcionan. Fallar al
		// arrancar con el nombre de la variable, sin mostrar valores.
		env.Require("APP_KEY")
	}
}

func share(r *web.Request) (inertia.Props, error) {
	return inertia.Props{
		"name":      config.From(r).App.Name,
		"status":    r.Session().Get("status"),
		"auth.user": models.CurrentUser(r),
	}, nil
}
