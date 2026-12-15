package dashboard

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"laravel-go/internal/models"
)

type Stats struct {
	PublishedPosts int  `json:"published_posts"`
	DraftPosts     int  `json:"draft_posts"`
	TotalPosts     int  `json:"total_posts"`
	UsersCount     *int `json:"users_count,omitempty"`
}

func Show(r *web.Request) *web.Response {
	user := r.User[models.User]()

	postScope := func() *model.Builder[models.Post] {
		q := model.Query[models.Post]()
		if user.Role != models.RoleAdmin {
			q = q.WhereEq("user_id", user.ID)
		}
		return q
	}

	publishedCount, err := postScope().WhereEq("status", models.PostStatusPublished).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	draftCount, err := postScope().WhereEq("status", models.PostStatusDraft).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	var usersCount *int
	canManageUsers, err := auth.Can(r, models.ManageUsers())
	if err != nil {
		return web.Fail(err)
	}
	if canManageUsers {
		count, err := model.Query[models.User]().Count(r)
		if err != nil {
			return web.Fail(err)
		}
		usersCount = &count
	}

	return inertia.Render("Dashboard/Index", inertia.Props{
		"stats": Stats{
			PublishedPosts: publishedCount,
			DraftPosts:     draftCount,
			TotalPosts:     publishedCount + draftCount,
			UsersCount:     usersCount,
		},
	})
}
