package locale

import (
	"go.laravel.com/web"

	"laravel-go/internal/i18n"
)

type updateInput struct {
	Locale string `json:"locale"`
}

func Update(r *web.Request) *web.Response {
	input, err := r.Bind[updateInput]()
	if err != nil {
		return web.Fail(err)
	}

	r.Session().Put("locale", i18n.Normalize(input.Locale))

	return web.Back()
}
