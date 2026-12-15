package profile

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"laravel-go/internal/i18n"
	"laravel-go/internal/models"
)

type UpdateProfileForm struct {
	Name            string `json:"name"`
	Email           string `json:"email" transform:"lowercase"`
	CurrentPassword string `json:"current_password"`
	Password        string `json:"password"`
}

func (f *UpdateProfileForm) Rules(r *web.Request) (validation.Rules, error) {
	user := r.User[models.User]()

	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, model.Unique[models.User]().Ignore(user)),
		rule.Field(&f.CurrentPassword, rule.When(f.Password != "", rule.Required, auth.CurrentPassword)),
		rule.Field(&f.Password, rule.Min(8), hash.Password, rule.Confirmed),
	), nil
}

func Edit(r *web.Request) *web.Response {
	return inertia.Render("Profile/Edit", nil)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateProfileForm]()
	if err != nil {
		return web.Fail(err)
	}

	user := r.User[models.User]()
	if err := model.Update(r, user, db.Values{
		"name":  form.Name,
		"email": form.Email,
	}); err != nil {
		return web.Fail(err)
	}

	if form.Password != "" {
		if err := auth.UpdatePassword(r, form.Password); err != nil {
			return web.Fail(err)
		}
		inertia.Flash(r, "status", i18n.T(i18n.FromRequest(r), "auth.password_updated"))
	}

	return web.Back()
}
