package welcome

import (
	laravel "go.laravel.com"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"laravel-go/internal/models"
)

func Show(r *web.Request) *web.Response {
	posts, err := model.Query[models.Post]().
		With("user").
		WhereEq("status", models.PostStatusPublished).
		Latest("published_at").
		Limit(12).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Welcome", inertia.Props{
		"laravelVersion": laravel.Version,
		"posts":          posts,
	})
}
