package seeders

import (
	"context"

	laravel "go.laravel.com"

	"laravel-go/database/factories"
	"laravel-go/internal/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database},
}

func database(ctx context.Context) error {
	admin, err := factories.User.Create(ctx, func(user *models.User) {
		user.Name = "Admin User"
		user.Email = "admin@example.com"
		user.Role = models.RoleAdmin
	})
	if err != nil {
		return err
	}

	editor, err := factories.User.Create(ctx, func(user *models.User) {
		user.Name = "Editor User"
		user.Email = "editor@example.com"
		user.Role = models.RoleEditor
	})
	if err != nil {
		return err
	}

	if _, err := factories.User.Create(ctx, func(user *models.User) {
		user.Name = "Test User"
		user.Email = "test@example.com"
		user.Role = models.RoleUser
	}); err != nil {
		return err
	}

	if _, err := factories.Post.State(factories.Published).Create(ctx, func(post *models.Post) {
		post.UserID = admin.ID
		post.Title = "Welcome to the Boilerplate"
		post.Slug = "welcome-to-the-boilerplate"
	}); err != nil {
		return err
	}

	_, err = factories.Post.State(factories.Published).Create(ctx, func(post *models.Post) {
		post.UserID = editor.ID
		post.Title = "Getting Started with CMS & SEO"
		post.Slug = "getting-started-with-cms-and-seo"
	})

	return err
}
