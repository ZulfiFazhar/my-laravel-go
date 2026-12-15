package feature_test

import (
	"testing"

	laravel "go.laravel.com"

	"laravel-go/database/factories"
	"laravel-go/tests"
)

func TestTheWelcomePageRenders(t *testing.T) {
	client := tests.New(t)
	editor := client.Create(factories.User.State(factories.Editor))

	publishedPost := client.Create(factories.Post.For("user", editor).State(factories.Published))
	draftPost := client.Create(factories.Post.For("user", editor))

	client.Get("/").
		AssertOK().
		AssertInertia("Welcome").
		AssertProp("laravelVersion", laravel.Version).
		AssertSee(publishedPost.Title).
		AssertSee(publishedPost.Slug).
		AssertDontSee(draftPost.Title)
}
