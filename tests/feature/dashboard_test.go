package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/model"

	"laravel-go/database/factories"
	"laravel-go/internal/models"
	"laravel-go/tests"
)

func TestDashboardAccessControl(t *testing.T) {
	t.Run("guests are redirected to login", func(t *testing.T) {
		client := tests.New(t)

		client.Get("/dashboard").AssertRedirect("/login")
		client.Get("/dashboard/posts").AssertRedirect("/login")
		client.Get("/dashboard/users").AssertRedirect("/login")
	})

	t.Run("regular users receive 403 on dashboard routes", func(t *testing.T) {
		client := tests.New(t)
		user := client.Create(factories.User)

		client.ActingAs(&user).Get("/dashboard").AssertForbidden()
		client.ActingAs(&user).Get("/dashboard/posts").AssertForbidden()
		client.ActingAs(&user).Get("/dashboard/users").AssertForbidden()
	})

	t.Run("admin and editor can access dashboard overview with appropriate stats", func(t *testing.T) {
		client := tests.New(t)
		admin := client.Create(factories.User.State(factories.Admin))
		editor := client.Create(factories.User.State(factories.Editor))

		client.Create(factories.Post.For("user", editor).State(factories.Published))
		client.Create(factories.Post.For("user", editor))
		client.Create(factories.Post.For("user", admin).State(factories.Published))

		client.ActingAs(&admin).Get("/dashboard").
			AssertOK().
			AssertSee(`"component":"Dashboard/Index"`).
			AssertSee(`"published_posts":2`).
			AssertSee(`"draft_posts":1`).
			AssertSee(`"users_count":2`)

		client.ActingAs(&editor).Get("/dashboard").
			AssertOK().
			AssertSee(`"component":"Dashboard/Index"`).
			AssertSee(`"published_posts":1`).
			AssertSee(`"draft_posts":1`).
			AssertDontSee(`"users_count"`)
	})
}

func TestDashboardPostsCRUD(t *testing.T) {
	t.Run("editor can create, edit, update, and delete own post with seo fields and published_at", func(t *testing.T) {
		client := tests.New(t)
		editor := client.Create(factories.User.State(factories.Editor))

		client.ActingAs(&editor).Get("/dashboard/posts").
			AssertOK().
			AssertSee(`"component":"Dashboard/Posts/Index"`)

		client.ActingAs(&editor).Get("/dashboard/posts/create").
			AssertOK().
			AssertSee(`"component":"Dashboard/Posts/Create"`)

		client.ActingAs(&editor).From("/dashboard/posts/create").Post("/dashboard/posts", url.Values{
			"title":            {"Editor First Post"},
			"excerpt":          {"Short summary"},
			"content":          {"Full article body"},
			"status":           {models.PostStatusPublished},
			"meta_title":       {"SEO Title"},
			"meta_description": {"SEO Description"},
		}).AssertRedirect("/dashboard/posts").AssertValid()

		post, err := model.Query[models.Post]().WhereEq("slug", "editor-first-post").First(client.Context())
		if err != nil {
			t.Fatalf("expected created post: %v", err)
		}
		if post.UserID != editor.ID {
			t.Fatalf("expected post user_id %d, got %d", editor.ID, post.UserID)
		}
		if post.Status != models.PostStatusPublished || post.PublishedAt == nil {
			t.Fatalf("expected published post with published_at set, got status=%q published_at=%v", post.Status, post.PublishedAt)
		}
		if post.MetaTitle == nil || *post.MetaTitle != "SEO Title" {
			t.Fatalf("expected meta_title %q, got %v", "SEO Title", post.MetaTitle)
		}
		if post.MetaDescription == nil || *post.MetaDescription != "SEO Description" {
			t.Fatalf("expected meta_description %q, got %v", "SEO Description", post.MetaDescription)
		}

		editURL := fmt.Sprintf("/dashboard/posts/%d/edit", post.ID)
		updateURL := fmt.Sprintf("/dashboard/posts/%d", post.ID)

		client.ActingAs(&editor).Get(editURL).
			AssertOK().
			AssertSee(`"component":"Dashboard/Posts/Edit"`).
			AssertSee("Editor First Post")

		client.ActingAs(&editor).From(editURL).Patch(updateURL, url.Values{
			"title":   {"Editor Updated Post"},
			"slug":    {"editor-first-post"},
			"content": {"Updated article body"},
			"status":  {models.PostStatusDraft},
		}).AssertRedirect("/dashboard/posts").AssertValid()

		updated, err := model.Find[models.Post](client.Context(), post.ID)
		if err != nil {
			t.Fatalf("reload post: %v", err)
		}
		if updated.Title != "Editor Updated Post" || updated.Status != models.PostStatusDraft || updated.PublishedAt != nil {
			t.Fatalf("unexpected updated post: %+v", updated)
		}

		client.ActingAs(&editor).Delete(updateURL).AssertRedirect("/dashboard/posts")

		exists, err := model.Query[models.Post]().WhereEq("id", post.ID).Exists(client.Context())
		if err != nil {
			t.Fatalf("check post deleted: %v", err)
		}
		if exists {
			t.Fatal("expected post to be deleted")
		}
	})

	t.Run("editor cannot edit, update, or delete another user's post; admin can manage any post", func(t *testing.T) {
		client := tests.New(t)
		admin := client.Create(factories.User.State(factories.Admin))
		editorA := client.Create(factories.User.State(factories.Editor))
		editorB := client.Create(factories.User.State(factories.Editor))

		postA := client.Create(factories.Post.For("user", editorA))
		editURL := fmt.Sprintf("/dashboard/posts/%d/edit", postA.ID)
		postURL := fmt.Sprintf("/dashboard/posts/%d", postA.ID)

		client.ActingAs(&editorB).Get(editURL).AssertForbidden()
		client.ActingAs(&editorB).Patch(postURL, url.Values{
			"title":   {"Hijacked"},
			"content": {"Hijacked"},
			"status":  {models.PostStatusDraft},
		}).AssertForbidden()
		client.ActingAs(&editorB).Delete(postURL).AssertForbidden()

		client.ActingAs(&admin).Get(editURL).AssertOK().AssertSee(`"component":"Dashboard/Posts/Edit"`)
		client.ActingAs(&admin).From(editURL).Patch(postURL, url.Values{
			"title":   {"Admin Updated"},
			"content": {"Admin Content"},
			"status":  {models.PostStatusPublished},
		}).AssertRedirect("/dashboard/posts").AssertValid()

		reloaded, err := model.Find[models.Post](client.Context(), postA.ID)
		if err != nil {
			t.Fatalf("reload post: %v", err)
		}
		if reloaded.Title != "Admin Updated" {
			t.Fatalf("expected title %q, got %q", "Admin Updated", reloaded.Title)
		}

		client.ActingAs(&admin).Delete(postURL).AssertRedirect("/dashboard/posts")
	})

	t.Run("validates unique slug and auto-generates unique slug when omitted", func(t *testing.T) {
		client := tests.New(t)
		editor := client.Create(factories.User.State(factories.Editor))

		client.ActingAs(&editor).From("/dashboard/posts/create").Post("/dashboard/posts", url.Values{
			"title":   {"Hello World!"},
			"content": {"First body"},
			"status":  {models.PostStatusDraft},
		}).AssertRedirect("/dashboard/posts").AssertValid()

		client.ActingAs(&editor).From("/dashboard/posts/create").Post("/dashboard/posts", url.Values{
			"title":   {"Hello World!"},
			"content": {"Second body"},
			"status":  {models.PostStatusDraft},
		}).AssertRedirect("/dashboard/posts").AssertValid()

		count, err := model.Query[models.Post]().WhereLike("slug", "hello-world%", false).Count(client.Context())
		if err != nil {
			t.Fatalf("count generated slugs: %v", err)
		}
		if count != 2 {
			t.Fatalf("expected 2 posts with auto-generated unique slugs, got %d", count)
		}

		client.ActingAs(&editor).From("/dashboard/posts/create").Post("/dashboard/posts", url.Values{
			"title":   {"Duplicate Slug Post"},
			"slug":    {"hello-world"},
			"content": {"Body"},
			"status":  {models.PostStatusDraft},
		}).AssertRedirect("/dashboard/posts/create").AssertInvalid("slug")

		client.ActingAs(&editor).From("/dashboard/posts/create").Post("/dashboard/posts", url.Values{
			"title":   {"Invalid Slug Post"},
			"slug":    {"Hello World!"},
			"content": {"Body"},
			"status":  {models.PostStatusDraft},
		}).AssertRedirect("/dashboard/posts/create").AssertInvalid("slug")

		client.ActingAs(&editor).From("/dashboard/posts/create").Post("/dashboard/posts", url.Values{
			"title":   {"Dashes Only Slug"},
			"slug":    {"---"},
			"content": {"Body"},
			"status":  {models.PostStatusDraft},
		}).AssertRedirect("/dashboard/posts/create").AssertInvalid("slug")

		client.ActingAs(&editor).From("/dashboard/posts/create").Post("/dashboard/posts", url.Values{
			"title":   {"Whitespace Slug Post"},
			"slug":    {"   "},
			"content": {"Body"},
			"status":  {models.PostStatusDraft},
		}).AssertRedirect("/dashboard/posts").AssertValid()

		wsExists, err := model.Query[models.Post]().WhereEq("slug", "whitespace-slug-post").Exists(client.Context())
		if err != nil {
			t.Fatalf("check whitespace slug post: %v", err)
		}
		if !wsExists {
			t.Fatal("expected whitespace-only slug to auto-generate slug from title")
		}
	})
}

func TestDashboardUsersManagement(t *testing.T) {
	t.Run("editor receives 403 on user management routes", func(t *testing.T) {
		client := tests.New(t)
		editor := client.Create(factories.User.State(factories.Editor))
		target := client.Create(factories.User)

		client.ActingAs(&editor).Get("/dashboard/users").AssertForbidden()
		client.ActingAs(&editor).Patch(fmt.Sprintf("/dashboard/users/%d", target.ID), url.Values{
			"role": {models.RoleEditor},
		}).AssertForbidden()
	})

	t.Run("admin can list users, update another user's role, and cannot demote own role", func(t *testing.T) {
		client := tests.New(t)
		admin := client.Create(factories.User.State(factories.Admin))
		target := client.Create(factories.User)

		client.ActingAs(&admin).Get("/dashboard/users").
			AssertOK().
			AssertSee(`"component":"Dashboard/Users/Index"`).
			AssertSee(target.Email)

		targetURL := fmt.Sprintf("/dashboard/users/%d", target.ID)
		client.ActingAs(&admin).From("/dashboard/users").Patch(targetURL, url.Values{
			"role": {models.RoleEditor},
		}).AssertRedirect("/dashboard/users").AssertValid()

		updated, err := model.Find[models.User](client.Context(), target.ID)
		if err != nil {
			t.Fatalf("reload target user: %v", err)
		}
		if updated.Role != models.RoleEditor {
			t.Fatalf("expected role %q, got %q", models.RoleEditor, updated.Role)
		}

		selfURL := fmt.Sprintf("/dashboard/users/%d", admin.ID)
		client.ActingAs(&admin).From("/dashboard/users").Patch(selfURL, url.Values{
			"role": {models.RoleUser},
		}).AssertRedirect("/dashboard/users").AssertInvalid("role")

		reloadedAdmin, err := model.Find[models.User](client.Context(), admin.ID)
		if err != nil {
			t.Fatalf("reload admin user: %v", err)
		}
		if reloadedAdmin.Role != models.RoleAdmin {
			t.Fatalf("expected admin role to remain %q, got %q", models.RoleAdmin, reloadedAdmin.Role)
		}
	})
}
