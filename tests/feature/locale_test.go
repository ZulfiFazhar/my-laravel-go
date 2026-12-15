package feature_test

import (
	"testing"

	"laravel-go/database/factories"
	"laravel-go/internal/models"
	"laravel-go/tests"
)

func TestLocaleSwitching(t *testing.T) {
	t.Run("default locale is en and guest auth user is nil", func(t *testing.T) {
		client := tests.New(t)

		client.Get("/").
			AssertOK().
			AssertInertia("Welcome").
			AssertProp("locale", "en").
			AssertProp("auth.user", nil)
	})

	t.Run("posting supported locale persists in session", func(t *testing.T) {
		client := tests.New(t)

		client.From("/").
			PostJSON("/locale", map[string]string{"locale": "id"}).
			AssertRedirectBack()

		client.Get("/").
			AssertOK().
			AssertInertia("Welcome").
			AssertProp("locale", "id")
	})

	t.Run("posting invalid locale falls back to en", func(t *testing.T) {
		client := tests.New(t)

		client.From("/").
			PostJSON("/locale", map[string]string{"locale": "id"}).
			AssertRedirectBack()

		client.From("/").
			PostJSON("/locale", map[string]string{"locale": "fr"}).
			AssertRedirectBack()

		client.Get("/").
			AssertOK().
			AssertInertia("Welcome").
			AssertProp("locale", "en")
	})

	t.Run("authenticated user shares user summary without password", func(t *testing.T) {
		client := tests.New(t)
		user := client.Create(factories.User.State(factories.Admin))

		client.ActingAs(&user).
			Get("/").
			AssertOK().
			AssertInertia("Welcome").
			AssertProp("auth.user", models.UserSummary{
				ID:    user.ID,
				Name:  user.Name,
				Email: user.Email,
				Role:  user.Role,
			}).
			AssertPropMissing("auth.user.password")
	})
}
