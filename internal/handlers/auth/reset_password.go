package auth

import (
	"context"
	"errors"
	"time"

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

const maxPasswordResetAttempts = 5

type ResetPasswordForm struct {
	Email    string `json:"email" transform:"lowercase"`
	Code     string `json:"code"`
	Password string `json:"password"`
}

func (f *ResetPasswordForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Code, rule.Required),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

func ShowResetPassword(r *web.Request) *web.Response {
	return inertia.Render("Auth/ResetPassword", inertia.Props{
		"email": r.URL.Query().Get("email"),
	})
}

func ResetPassword(r *web.Request) *web.Response {
	form, err := r.Validate[ResetPasswordForm]()
	if err != nil {
		return web.Fail(err)
	}

	locale := i18n.FromRequest(r)
	invalidMsg := i18n.T(locale, "auth.reset_invalid")

	record, err := model.Query[models.PasswordResetCode]().
		WhereEq("email", form.Email).
		OrderByDesc("id").
		First(r)
	if err != nil {
		if _, notFound := errors.AsType[*db.NotFoundError](err); notFound {
			return web.Invalid("code", invalidMsg)
		}
		return web.Fail(err)
	}

	if time.Now().After(record.ExpiresAt) || record.Attempts >= maxPasswordResetAttempts {
		return web.Invalid("code", invalidMsg)
	}

	if !hash.Check(form.Code, record.CodeHash) {
		if err := model.Update(r, &record, db.Values{
			"attempts": record.Attempts + 1,
		}); err != nil {
			return web.Fail(err)
		}
		return web.Invalid("code", invalidMsg)
	}

	user, err := model.Query[models.User]().WhereEq("email", form.Email).First(r)
	if err != nil {
		if _, notFound := errors.AsType[*db.NotFoundError](err); notFound {
			return web.Invalid("code", invalidMsg)
		}
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Update(ctx, &user, db.Values{"password": hashed}); err != nil {
			return err
		}
		if _, err := model.Query[models.PasswordResetCode]().WhereEq("email", form.Email).Delete(ctx); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", i18n.T(locale, "auth.password_updated"))
	return web.RedirectRoute("login")
}
