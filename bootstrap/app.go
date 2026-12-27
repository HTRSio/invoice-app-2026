package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/session"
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
	"app/visitors"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:    routes.Web,
			Health: "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			// Laravel Cloud's proxy is trusted already. Anywhere else, a proxy such as nginx runs on the same server. It
			// sets these two headers itself, but passes on others, like X-Forwarded-Host, as the visitor sent them.
			if !cfg.App.Cloud {
				m.TrustedProxies = []string{"127.0.0.1", "::1"}
				m.TrustedHeaders = []string{"X-Forwarded-For", "X-Forwarded-Proto"}
			}

			m.Global.Prepend(web.MiddlewareFunc(hideFromSearch))
			m.Replace(middleware.EncryptCookies{Except: []string{"theme"}})
			keepSessionsAnonymous(m)

			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})

			m.Web.Append(web.MiddlewareFunc(applyTheme))
		},
		Views: resources.Views,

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

func keepSessionsAnonymous(m *laravel.Middleware) {
	for _, mw := range m.Web {
		if start, ok := mw.(middleware.StartSession); ok {
			if store, ok := start.Store.(*session.DatabaseStore); ok {
				m.Replace(middleware.StartSession{Store: visitors.AnonymousSessions{DatabaseStore: store}})
			}
		}
	}
}

// hideFromSearch keeps the demo out of search results.
func hideFromSearch(r *web.Request, next web.Next) *web.Response {
	res := next(r)
	res.Header.Set("X-Robots-Tag", "noindex")

	return res
}

// applyTheme renders the page in the color theme that the visitor picked. Without one, their system decides.
func applyTheme(r *web.Request, next web.Next) *web.Response {
	theme, err := r.Cookie("theme")
	if err == nil && (theme.Value == "light" || theme.Value == "dark") {
		inertia.ViewData(r, "theme", theme.Value)
	}

	return next(r)
}
