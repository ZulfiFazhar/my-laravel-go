package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/model"

	"laravel-go/database/factories"
	"laravel-go/database/seeders"
	"laravel-go/internal/models"
	"laravel-go/tests"
)

func TestRBACPolicies(t *testing.T) {
	admin := models.User{ID: 1, Role: models.RoleAdmin}
	editor := models.User{ID: 2, Role: models.RoleEditor}
	otherEditor := models.User{ID: 3, Role: models.RoleEditor}
	regularUser := models.User{ID: 4, Role: models.RoleUser}

	editorPost := models.Post{
		ID:      10,
		UserID:  editor.ID,
		Title:   "Editor Post",
		Slug:    "editor-post",
		Content: "Content",
		Status:  models.PostStatusDraft,
	}
	userOwnedPost := models.Post{
		ID:      11,
		UserID:  regularUser.ID,
		Title:   "User Post",
		Slug:    "user-post",
		Content: "Content",
		Status:  models.PostStatusPublished,
	}

	t.Run("AccessDashboard", func(t *testing.T) {
		if err := models.AccessDashboard()(&admin); err != nil {
			t.Fatalf("expected admin to access dashboard, got %v", err)
		}
		if err := models.AccessDashboard()(&editor); err != nil {
			t.Fatalf("expected editor to access dashboard, got %v", err)
		}
		if err := models.AccessDashboard()(&regularUser); err == nil {
			t.Fatal("expected regular user to be denied dashboard access")
		}
	})

	t.Run("ManageUsers", func(t *testing.T) {
		if err := models.ManageUsers()(&admin); err != nil {
			t.Fatalf("expected admin to manage users, got %v", err)
		}
		if err := models.ManageUsers()(&editor); err == nil {
			t.Fatal("expected editor to be denied managing users")
		}
		if err := models.ManageUsers()(&regularUser); err == nil {
			t.Fatal("expected regular user to be denied managing users")
		}
	})

	t.Run("ManagePost", func(t *testing.T) {
		if err := models.ManagePost(&editorPost)(&admin); err != nil {
			t.Fatalf("expected admin to manage any post, got %v", err)
		}
		if err := models.ManagePost(&editorPost)(&editor); err != nil {
			t.Fatalf("expected editor to manage own post, got %v", err)
		}
		if err := models.ManagePost(&editorPost)(&otherEditor); err == nil {
			t.Fatal("expected editor to be denied managing another user's post")
		}
		if err := models.ManagePost(&editorPost)(&regularUser); err == nil {
			t.Fatal("expected regular user to be denied managing editor's post")
		}
		if err := models.ManagePost(&userOwnedPost)(&regularUser); err == nil {
			t.Fatal("expected regular user to be denied managing posts")
		}
		if err := models.ManagePost(nil)(&editor); err == nil {
			t.Fatal("expected editor to be denied managing nil post")
		}
	})
}

func TestModelsAndMigrations(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	defaultUser := models.User{
		Name:     "Default Role User",
		Email:    "default-role@example.com",
		Password: "hashed-password",
	}
	if err := model.Create(ctx, &defaultUser); err != nil {
		t.Fatalf("create default user: %v", err)
	}
	if defaultUser.Role != models.RoleUser {
		t.Fatalf("expected default role %q, got %q", models.RoleUser, defaultUser.Role)
	}

	admin := client.Create(factories.User.State(factories.Admin))
	if admin.Role != models.RoleAdmin {
		t.Fatalf("expected admin role %q, got %q", models.RoleAdmin, admin.Role)
	}

	editor := client.Create(factories.User.State(factories.Editor))
	if editor.Role != models.RoleEditor {
		t.Fatalf("expected editor role %q, got %q", models.RoleEditor, editor.Role)
	}

	summary := models.UserSummary{
		ID:    admin.ID,
		Name:  admin.Name,
		Email: admin.Email,
		Role:  admin.Role,
	}
	if summary.Role != models.RoleAdmin || summary.Email != admin.Email {
		t.Fatalf("unexpected user summary: %+v", summary)
	}

	draftPost := models.Post{
		UserID:  editor.ID,
		Title:   "Draft Post",
		Slug:    "draft-post",
		Content: "Draft content",
	}
	if err := model.Create(ctx, &draftPost); err != nil {
		t.Fatalf("create draft post: %v", err)
	}
	if draftPost.Status != models.PostStatusDraft {
		t.Fatalf("expected default post status %q, got %q", models.PostStatusDraft, draftPost.Status)
	}

	publishedPost := client.Create(factories.Post.For("user", editor).State(factories.Published))
	if publishedPost.Status != models.PostStatusPublished {
		t.Fatalf("expected published post status %q, got %q", models.PostStatusPublished, publishedPost.Status)
	}
	if publishedPost.PublishedAt == nil {
		t.Fatal("expected published post to have published_at set")
	}

	resetCode := models.PasswordResetCode{
		Email:     defaultUser.Email,
		CodeHash:  "some-hash",
		ExpiresAt: time.Now().Add(15 * time.Minute),
	}
	if err := model.Create(ctx, &resetCode); err != nil {
		t.Fatalf("create password reset code: %v", err)
	}
	if resetCode.ID == 0 || resetCode.Attempts != 0 {
		t.Fatalf("unexpected password reset code: %+v", resetCode)
	}
}

func TestDatabaseSeeder(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	if err := seeders.All[0].Run(ctx); err != nil {
		t.Fatalf("run database seeder: %v", err)
	}

	userCount, err := model.Query[models.User]().Count(ctx)
	if err != nil {
		t.Fatalf("count users: %v", err)
	}
	if userCount != 3 {
		t.Fatalf("expected 3 seeded users, got %d", userCount)
	}

	postCount, err := model.Query[models.Post]().WhereEq("status", models.PostStatusPublished).Count(ctx)
	if err != nil {
		t.Fatalf("count published posts: %v", err)
	}
	if postCount != 2 {
		t.Fatalf("expected 2 seeded published posts, got %d", postCount)
	}
}
