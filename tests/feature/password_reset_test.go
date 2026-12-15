package feature_test

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"laravel-go/database/factories"
	appmail "laravel-go/internal/mail"
	"laravel-go/internal/models"
	"laravel-go/tests"
)

func TestPasswordResetPagesRenderForGuestsAndRedirectAuthenticated(t *testing.T) {
	t.Run("guests can view forgot and reset password pages", func(t *testing.T) {
		client := tests.New(t)

		client.Get("/forgot-password").AssertOK().AssertSee(`"component":"Auth/ForgotPassword"`)
		client.Get("/reset-password?email=user@example.com").AssertOK().AssertSee(`"component":"Auth/ResetPassword"`)
	})

	t.Run("authenticated users are redirected away from guest password reset routes", func(t *testing.T) {
		client := tests.New(t)
		admin := client.Create(factories.User.State(factories.Admin))
		user := client.Create(factories.User)

		client.ActingAs(&admin).Get("/forgot-password").AssertRedirect("/dashboard")
		client.ActingAs(&admin).Get("/reset-password").AssertRedirect("/dashboard")
		client.ActingAs(&user).Get("/forgot-password").AssertRedirect("/")
		client.ActingAs(&user).Get("/reset-password").AssertRedirect("/")
	})
}

func TestPasswordResetRequestOTP(t *testing.T) {
	t.Run("existing email creates hashed 6-digit OTP with 15m expiry and queues mail", func(t *testing.T) {
		client := tests.New(t)
		emails := mailtest.New(client)
		user := client.Create(factories.User)

		before := time.Now()
		client.From("/forgot-password").Post("/forgot-password", url.Values{
			"email": {user.Email},
		}).
			AssertRedirect("/reset-password?email="+url.QueryEscape(user.Email)).
			AssertFlash("status", "If an account exists for that email, we have sent a reset code.")

		queued := emails.Queued[appmail.PasswordResetCode]()
		if len(queued) != 1 {
			t.Fatalf("expected 1 queued email, got %d", len(queued))
		}

		sent := queued[0]
		if !sent.Email.HasTo(user.Email) {
			t.Fatalf("expected email to %q", user.Email)
		}
		if len(sent.Mailable.Code) != 6 {
			t.Fatalf("expected 6-digit OTP, got %q", sent.Mailable.Code)
		}
		if !strings.Contains(sent.Email.HTML, sent.Mailable.Code) || !strings.Contains(sent.Email.Text, sent.Mailable.Code) {
			t.Fatalf("expected email HTML and Text to contain OTP %q", sent.Mailable.Code)
		}

		record, err := model.Query[models.PasswordResetCode]().WhereEq("email", user.Email).First(client.Context())
		if err != nil {
			t.Fatalf("expected password reset code record: %v", err)
		}
		if !hash.Check(sent.Mailable.Code, record.CodeHash) {
			t.Fatal("expected stored code hash to match sent OTP")
		}
		if record.Attempts != 0 {
			t.Fatalf("expected attempts 0, got %d", record.Attempts)
		}
		if record.ExpiresAt.Before(before.Add(14*time.Minute)) || record.ExpiresAt.After(before.Add(16*time.Minute)) {
			t.Fatalf("expected expires_at ~15m from now, got %v", record.ExpiresAt)
		}

		// Requesting a second code replaces the previous one.
		client.From("/forgot-password").Post("/forgot-password", url.Values{
			"email": {user.Email},
		}).AssertRedirect("/reset-password?email=" + url.QueryEscape(user.Email))

		count, err := model.Query[models.PasswordResetCode]().WhereEq("email", user.Email).Count(client.Context())
		if err != nil {
			t.Fatalf("count codes: %v", err)
		}
		if count != 1 {
			t.Fatalf("expected 1 active code after re-request, got %d", count)
		}
	})

	t.Run("unknown email returns generic success flash without sending mail", func(t *testing.T) {
		client := tests.New(t)
		emails := mailtest.New(client)

		client.From("/forgot-password").Post("/forgot-password", url.Values{
			"email": {"nobody@example.com"},
		}).
			AssertRedirect("/reset-password?email="+url.QueryEscape("nobody@example.com")).
			AssertFlash("status", "If an account exists for that email, we have sent a reset code.")

		emails.AssertNothingSent()

		count, err := model.Query[models.PasswordResetCode]().WhereEq("email", "nobody@example.com").Count(client.Context())
		if err != nil {
			t.Fatalf("count codes: %v", err)
		}
		if count != 0 {
			t.Fatalf("expected 0 codes for unknown email, got %d", count)
		}
	})

	t.Run("uses Indonesian locale for flash and OTP email when session locale is id", func(t *testing.T) {
		client := tests.New(t)
		emails := mailtest.New(client)
		user := client.Create(factories.User)

		client.From("/").PostJSON("/locale", map[string]string{"locale": "id"}).AssertRedirectBack()

		client.From("/forgot-password").Post("/forgot-password", url.Values{
			"email": {user.Email},
		}).
			AssertRedirect("/reset-password?email="+url.QueryEscape(user.Email)).
			AssertFlash("status", "Jika akun dengan email tersebut terdaftar, kami telah mengirimkan kode reset.")

		emails.AssertQueued(func(m appmail.PasswordResetCode, email mail.QueuedEmail) bool {
			return m.Locale == "id" && strings.Contains(email.Subject, "Reset")
		})
	})
}

func TestPasswordResetComplete(t *testing.T) {
	t.Run("valid OTP updates password, deletes code record, and redirects to /login", func(t *testing.T) {
		client := tests.New(t)
		emails := mailtest.New(client)
		user := client.Create(factories.User)

		client.From("/forgot-password").Post("/forgot-password", url.Values{
			"email": {user.Email},
		})
		code := emails.Queued[appmail.PasswordResetCode]()[0].Mailable.Code

		client.From("/reset-password").Post("/reset-password", url.Values{
			"email":                 {user.Email},
			"code":                  {code},
			"password":              {"new-secret-password"},
			"password_confirmation": {"new-secret-password"},
		}).
			AssertRedirect("/login").
			AssertFlash("status", "Your password has been updated.")

		reloaded, err := model.Find[models.User](client.Context(), user.ID)
		if err != nil {
			t.Fatalf("reload user: %v", err)
		}
		if !hash.Check("new-secret-password", reloaded.Password) {
			t.Fatal("expected user password to be updated")
		}

		count, err := model.Query[models.PasswordResetCode]().WhereEq("email", user.Email).Count(client.Context())
		if err != nil {
			t.Fatalf("count codes: %v", err)
		}
		if count != 0 {
			t.Fatalf("expected OTP record to be deleted, got %d", count)
		}

		client.From("/login").Post("/login", url.Values{
			"email":    {user.Email},
			"password": {"new-secret-password"},
		}).AssertAuthenticatedAs(&user)
	})

	t.Run("wrong code increments attempts and rejects after 5 failed attempts", func(t *testing.T) {
		client := tests.New(t)
		emails := mailtest.New(client)
		user := client.Create(factories.User)

		client.From("/forgot-password").Post("/forgot-password", url.Values{
			"email": {user.Email},
		})
		validCode := emails.Queued[appmail.PasswordResetCode]()[0].Mailable.Code
		wrongCode := "000000"
		if validCode == wrongCode {
			wrongCode = "999999"
		}

		for i := range 5 {
			client.From("/reset-password").Post("/reset-password", url.Values{
				"email":                 {user.Email},
				"code":                  {wrongCode},
				"password":              {"new-secret-password"},
				"password_confirmation": {"new-secret-password"},
			}).
				AssertRedirect("/reset-password").
				AssertInvalid("code")

			record, err := model.Query[models.PasswordResetCode]().WhereEq("email", user.Email).First(client.Context())
			if err != nil {
				t.Fatalf("find code: %v", err)
			}
			if record.Attempts != int64(i+1) {
				t.Fatalf("expected attempts %d, got %d", i+1, record.Attempts)
			}
		}

		// Even the valid code is now rejected after 5 failed attempts.
		client.From("/reset-password").Post("/reset-password", url.Values{
			"email":                 {user.Email},
			"code":                  {validCode},
			"password":              {"new-secret-password"},
			"password_confirmation": {"new-secret-password"},
		}).
			AssertRedirect("/reset-password").
			AssertInvalid("code")
	})

	t.Run("rejects expired OTP after 15 minutes", func(t *testing.T) {
		client := tests.New(t)
		emails := mailtest.New(client)
		user := client.Create(factories.User)

		client.From("/forgot-password").Post("/forgot-password", url.Values{
			"email": {user.Email},
		})
		validCode := emails.Queued[appmail.PasswordResetCode]()[0].Mailable.Code

		record, err := model.Query[models.PasswordResetCode]().WhereEq("email", user.Email).First(client.Context())
		if err != nil {
			t.Fatalf("find code: %v", err)
		}
		if err := model.Update(client.Context(), &record, db.Values{
			"expires_at": time.Now().Add(-1 * time.Minute),
		}); err != nil {
			t.Fatalf("expire code: %v", err)
		}

		client.From("/reset-password").Post("/reset-password", url.Values{
			"email":                 {user.Email},
			"code":                  {validCode},
			"password":              {"new-secret-password"},
			"password_confirmation": {"new-secret-password"},
		}).
			AssertRedirect("/reset-password").
			AssertInvalid("code")
	})
}
