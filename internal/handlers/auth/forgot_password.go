package auth

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math"
	"math/big"
	"net/url"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"laravel-go/internal/i18n"
	appmail "laravel-go/internal/mail"
	"laravel-go/internal/models"
)

const passwordResetCodeTTL = 15 * time.Minute

type ForgotPasswordForm struct {
	Email string `json:"email" transform:"lowercase"`
}

func (f *ForgotPasswordForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
	)
}

func ShowForgotPassword(r *web.Request) *web.Response {
	return inertia.Render("Auth/ForgotPassword", nil)
}

func SendResetCode(r *web.Request) *web.Response {
	form, err := r.Validate[ForgotPasswordForm]()
	if err != nil {
		return web.Fail(err)
	}

	locale := i18n.FromRequest(r)
	limit := rate.PerMinute(5)
	key := "forgot-password:" + strings.ToLower(form.Email) + "|" + r.IP()

	if _, err := rate.Check(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			seconds := max(int(math.Ceil(tooMany.RetryAfter.Seconds())), 1)
			return web.Fail(tooMany.On("email", i18n.T(locale, "auth.throttle", seconds)))
		}
		return web.Fail(err)
	}
	_ = rate.Hit(r, key, limit)

	user, err := model.Query[models.User]().WhereEq("email", form.Email).First(r)
	if err != nil {
		if _, notFound := errors.AsType[*db.NotFoundError](err); notFound {
			inertia.Flash(r, "status", i18n.T(locale, "auth.reset_sent"))
			return web.Redirect("/reset-password?email=" + url.QueryEscape(form.Email))
		}
		return web.Fail(err)
	}

	code, err := generateOTPCode()
	if err != nil {
		return web.Fail(err)
	}

	codeHash, err := hash.Make(r, code)
	if err != nil {
		return web.Fail(err)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if _, err := model.Query[models.PasswordResetCode]().WhereEq("email", user.Email).Delete(ctx); err != nil {
			return err
		}

		record := models.PasswordResetCode{
			Email:     user.Email,
			CodeHash:  codeHash,
			ExpiresAt: time.Now().Add(passwordResetCodeTTL),
			Attempts:  0,
		}
		if err := model.Create(ctx, &record); err != nil {
			return err
		}

		return mail.To(mail.Addr(user.Email, user.Name)).Queue(ctx, appmail.PasswordResetCode{
			Name:   user.Name,
			Code:   code,
			Locale: locale,
		})
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", i18n.T(locale, "auth.reset_sent"))
	return web.Redirect("/reset-password?email=" + url.QueryEscape(form.Email))
}

func generateOTPCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}
