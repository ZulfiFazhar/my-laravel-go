package blog

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"laravel-go/internal/models"
)

func Show(r *web.Request) *web.Response {
	post, err := model.Query[models.Post]().
		With("user").
		WhereEq("slug", r.PathValue("slug")).
		WhereEq("status", models.PostStatusPublished).
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Blog/Show", inertia.Props{
		"post": post,
	})
}
