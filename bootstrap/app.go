package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"laravel-go/database/migrations"
	"laravel-go/database/schema"
	"laravel-go/database/seeders"
	"laravel-go/internal/commands"
	"laravel-go/internal/i18n"
	"laravel-go/internal/jobs"
	"laravel-go/internal/listeners"
	"laravel-go/internal/models"
	"laravel-go/internal/services"
	"laravel-go/resources"
	"laravel-go/routes"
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

		Drivers:    []db.Driver{postgres.Driver},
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
	var userSummary any
	if user := models.CurrentUser(r); user != nil {
		userSummary = models.UserSummary{
			ID:    user.ID,
			Name:  user.Name,
			Email: user.Email,
			Role:  user.Role,
		}
	}

	return inertia.Props{
		"name":   config.From(r).App.Name,
		"appUrl": config.From(r).App.URL,
		"status": r.Session().Get("status"),
		"locale": i18n.FromRequest(r),
		"auth": map[string]any{
			"user": userSummary,
		},
	}, nil
}
