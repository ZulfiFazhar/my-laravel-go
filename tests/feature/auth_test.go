package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/hash"
	"go.laravel.com/model"

	"laravel-go/database/factories"
	"laravel-go/internal/models"
	"laravel-go/tests"
)

func TestAuthPagesRenderForGuestsAndRedirectByRole(t *testing.T) {
	t.Run("guests can view login and register pages", func(t *testing.T) {
		client := tests.New(t)

		client.Get("/login").AssertOK().AssertSee(`"component":"Auth/Login"`)
		client.Get("/register").AssertOK().AssertSee(`"component":"Auth/Register"`)
	})

	t.Run("authenticated admin and editor redirect to /dashboard on guest routes", func(t *testing.T) {
		client := tests.New(t)
		admin := client.Create(factories.User.State(factories.Admin))
		editor := client.Create(factories.User.State(factories.Editor))

		client.ActingAs(&admin).Get("/login").AssertRedirect("/dashboard")
		client.ActingAs(&admin).Get("/register").AssertRedirect("/dashboard")
		client.ActingAs(&editor).Get("/login").AssertRedirect("/dashboard")
		client.ActingAs(&editor).Get("/register").AssertRedirect("/dashboard")
	})

	t.Run("authenticated user redirects to / on guest routes", func(t *testing.T) {
		client := tests.New(t)
		user := client.Create(factories.User)

		client.ActingAs(&user).Get("/login").AssertRedirect("/")
		client.ActingAs(&user).Get("/register").AssertRedirect("/")
	})
}

func TestAuthRegister(t *testing.T) {
	t.Run("registers user with role user, logs in, and redirects to /", func(t *testing.T) {
		client := tests.New(t)

		client.From("/register").Post("/register", url.Values{
			"name":                  {"New User"},
			"email":                 {"NewUser@Example.com"},
			"password":              {"password123"},
			"password_confirmation": {"password123"},
		}).
			AssertRedirect("/").
			AssertAuthenticated()

		user, err := model.Query[models.User]().WhereEq("email", "newuser@example.com").First(client.Context())
		if err != nil {
			t.Fatalf("expected registered user to exist: %v", err)
		}
		if user.Role != models.RoleUser {
			t.Fatalf("expected registered user role %q, got %q", models.RoleUser, user.Role)
		}
		if user.Name != "New User" {
			t.Fatalf("expected name %q, got %q", "New User", user.Name)
		}
	})

	t.Run("rejects duplicate email and mismatched password confirmation", func(t *testing.T) {
		client := tests.New(t)
		existing := client.Create(factories.User)

		client.From("/register").Post("/register", url.Values{
			"name":                  {"Another"},
			"email":                 {existing.Email},
			"password":              {"password123"},
			"password_confirmation": {"different"},
		}).
			AssertRedirect("/register").
			AssertInvalid("email", "password").
			AssertGuest()
	})
}

func TestAuthLogin(t *testing.T) {
	t.Run("redirects admin and editor to /dashboard and user to /", func(t *testing.T) {
		client := tests.New(t)
		admin := client.Create(factories.User.State(factories.Admin))
		editor := client.Create(factories.User.State(factories.Editor))
		regularUser := client.Create(factories.User)

		client.From("/login").Post("/login", url.Values{
			"email":    {admin.Email},
			"password": {"password"},
		}).
			AssertRedirect("/dashboard").
			AssertAuthenticatedAs(&admin)

		client.Post("/logout", nil).AssertRedirect("/").AssertGuest()

		client.From("/login").Post("/login", url.Values{
			"email":    {editor.Email},
			"password": {"password"},
		}).
			AssertRedirect("/dashboard").
			AssertAuthenticatedAs(&editor)

		client.Post("/logout", nil).AssertRedirect("/").AssertGuest()

		client.From("/login").Post("/login", url.Values{
			"email":    {regularUser.Email},
			"password": {"password"},
		}).
			AssertRedirect("/").
			AssertAuthenticatedAs(&regularUser)
	})

	t.Run("invalid credentials return validation error on email", func(t *testing.T) {
		client := tests.New(t)
		user := client.Create(factories.User)

		client.From("/login").Post("/login", url.Values{
			"email":    {user.Email},
			"password": {"wrong-password"},
		}).
			AssertRedirect("/login").
			AssertInvalid("email").
			AssertGuest()

		client.From("/").PostJSON("/locale", map[string]string{"locale": "id"}).AssertRedirectBack()
		client.From("/login").Post("/login", url.Values{
			"email":    {user.Email},
			"password": {"wrong-password"},
		}).
			AssertRedirect("/login").
			AssertInvalidMessage("email", "Email atau kata sandi tidak cocok dengan data kami.").
			AssertGuest()
	})

	t.Run("throttles after 5 failed login attempts", func(t *testing.T) {
		client := tests.New(t)
		user := client.Create(factories.User)

		for range 5 {
			client.From("/login").Post("/login", url.Values{
				"email":    {user.Email},
				"password": {"wrong-password"},
			}).AssertRedirect("/login").AssertInvalid("email")
		}

		client.From("/login").Post("/login", url.Values{
			"email":    {user.Email},
			"password": {"password"},
		}).
			AssertRedirect("/login").
			AssertInvalid("email").
			AssertGuest()
	})
}

func TestAuthLogout(t *testing.T) {
	t.Run("guest cannot logout", func(t *testing.T) {
		client := tests.New(t)

		client.Post("/logout", nil).AssertRedirect("/login")
	})

	t.Run("authenticated user can logout and redirects to /", func(t *testing.T) {
		client := tests.New(t)
		user := client.Create(factories.User)

		client.From("/login").Post("/login", url.Values{
			"email":    {user.Email},
			"password": {"password"},
		}).AssertAuthenticatedAs(&user)

		client.Post("/logout", nil).
			AssertRedirect("/").
			AssertGuest()
	})
}

func TestAuthProfile(t *testing.T) {
	t.Run("guests are redirected to login", func(t *testing.T) {
		client := tests.New(t)

		client.Get("/profile").AssertRedirect("/login")
		client.Patch("/profile", url.Values{"name": {"Test"}}).AssertRedirect("/login")
	})

	t.Run("authenticated user can view profile and update name and email", func(t *testing.T) {
		client := tests.New(t)
		user := client.Create(factories.User)

		client.ActingAs(&user).Get("/profile").AssertOK().AssertSee(`"component":"Profile/Edit"`)

		client.ActingAs(&user).From("/profile").Patch("/profile", url.Values{
			"name":  {"Updated Name"},
			"email": {"Updated@Example.com"},
		}).AssertRedirect("/profile").AssertValid()

		reloaded, err := model.Find[models.User](client.Context(), user.ID)
		if err != nil {
			t.Fatalf("reload user: %v", err)
		}
		if reloaded.Name != "Updated Name" || reloaded.Email != "updated@example.com" {
			t.Fatalf("unexpected updated user: %+v", reloaded)
		}
	})

	t.Run("cannot update email to another user's email", func(t *testing.T) {
		client := tests.New(t)
		user := client.Create(factories.User)
		other := client.Create(factories.User)

		client.ActingAs(&user).From("/profile").Patch("/profile", url.Values{
			"name":  {user.Name},
			"email": {other.Email},
		}).AssertRedirect("/profile").AssertInvalid("email")
	})

	t.Run("can update password when current_password matches", func(t *testing.T) {
		client := tests.New(t)
		user := client.Create(factories.User)

		client.ActingAs(&user).From("/profile").Patch("/profile", url.Values{
			"name":                  {user.Name},
			"email":                 {user.Email},
			"current_password":      {"wrong-password"},
			"password":              {"new-password-123"},
			"password_confirmation": {"new-password-123"},
		}).AssertRedirect("/profile").AssertInvalid("current_password")

		client.ActingAs(&user).From("/profile").Patch("/profile", url.Values{
			"name":                  {user.Name},
			"email":                 {user.Email},
			"current_password":      {"password"},
			"password":              {"new-password-123"},
			"password_confirmation": {"new-password-123"},
		}).AssertRedirect("/profile").AssertValid()

		reloaded, err := model.Find[models.User](client.Context(), user.ID)
		if err != nil {
			t.Fatalf("reload user: %v", err)
		}
		if !hash.Check("new-password-123", reloaded.Password) {
			t.Fatal("expected password to be updated")
		}
	})
}
