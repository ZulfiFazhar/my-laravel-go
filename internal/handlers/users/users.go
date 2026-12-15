package users

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"laravel-go/internal/i18n"
	"laravel-go/internal/models"
)

type UpdateRoleForm struct {
	Role string `json:"role"`
}

func (f *UpdateRoleForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Role, rule.Required, rule.In(models.RoleAdmin, models.RoleEditor, models.RoleUser)),
	)
}

func Index(r *web.Request) *web.Response {
	users, err := model.Query[models.User]().OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Dashboard/Users/Index", inertia.Props{
		"users": users,
	})
}

func Update(r *web.Request) *web.Response {
	target, err := model.FromRoute[models.User](r, "id")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateRoleForm]()
	if err != nil {
		return web.Fail(err)
	}

	current := models.CurrentUser(r)
	if current != nil && current.ID == target.ID && form.Role != models.RoleAdmin {
		return web.Invalid("role", i18n.T(i18n.FromRequest(r), "users.cannot_demote_self"))
	}

	if err := model.Update(r, &target, db.Values{
		"role": form.Role,
	}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", i18n.T(i18n.FromRequest(r), "users.updated"))
	return web.Back()
}
