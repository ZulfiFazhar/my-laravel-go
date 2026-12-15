package auth

import (
	"errors"
	"math"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"laravel-go/internal/i18n"
	"laravel-go/internal/models"
)

type LoginForm struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *LoginForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

func RedirectPathForUser(user *models.User) string {
	if user != nil && (user.Role == models.RoleAdmin || user.Role == models.RoleEditor) {
		return "/dashboard"
	}
	return "/"
}

type RedirectIfAuthenticated struct{}

func (RedirectIfAuthenticated) Handle(r *web.Request, next web.Next) *web.Response {
	if user := models.CurrentUser(r); user != nil {
		return web.Redirect(RedirectPathForUser(user))
	}
	return next(r)
}

func ShowLogin(r *web.Request) *web.Response {
	return inertia.Render("Auth/Login", nil)
}

func Login(r *web.Request) *web.Response {
	form, err := r.Validate[LoginForm]()
	if err != nil {
		return web.Fail(err)
	}

	limit := rate.PerMinute(5)
	key := "login:" + strings.ToLower(form.Email) + "|" + r.IP()

	if _, err := rate.Check(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			seconds := max(int(math.Ceil(tooMany.RetryAfter.Seconds())), 1)
			msg := i18n.T(i18n.FromRequest(r), "auth.throttle", seconds)
			return web.Fail(tooMany.On("email", msg))
		}
		return web.Fail(err)
	}

	user, err := auth.Validate[models.User](r, form.Email, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		_ = rate.Hit(r, key, limit)
		return web.Invalid("email", i18n.T(i18n.FromRequest(r), "auth.failed"))
	}

	if err := auth.Login(r, user, form.Remember); err != nil {
		return web.Fail(err)
	}

	_ = rate.Clear(r, key)

	return auth.RedirectIntended(RedirectPathForUser(user))
}
