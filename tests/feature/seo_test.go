package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/config"

	"laravel-go/database/factories"
	"laravel-go/tests"
)

func TestSEOBlogPostPage(t *testing.T) {
	client := tests.New(t)
	editor := client.Create(factories.User.State(factories.Editor))

	publishedPost := client.Create(factories.Post.For("user", editor).State(factories.Published))
	draftPost := client.Create(factories.Post.For("user", editor))

	client.Get("/blog/" + publishedPost.Slug).
		AssertOK().
		AssertSee(`"component":"Blog/Show"`).
		AssertSee(publishedPost.Title).
		AssertSee(publishedPost.Slug)

	client.Get("/blog/" + draftPost.Slug).AssertNotFound()
	client.Get("/blog/non-existent-post-slug").AssertNotFound()
}

func TestSEOSitemap(t *testing.T) {
	client := tests.New(t)
	editor := client.Create(factories.User.State(factories.Editor))

	publishedPost := client.Create(factories.Post.For("user", editor).State(factories.Published))
	draftPost := client.Create(factories.Post.For("user", editor))

	baseURL := strings.TrimRight(config.From(client.Context()).App.URL, "/")

	client.Get("/sitemap.xml").
		AssertOK().
		AssertHeader("Content-Type", "application/xml; charset=utf-8").
		AssertSee("<urlset").
		AssertSee("<loc>" + baseURL + "/</loc>").
		AssertSee("<loc>" + baseURL + "/blog/" + publishedPost.Slug + "</loc>").
		AssertDontSee(draftPost.Slug)
}

func TestSEORobots(t *testing.T) {
	client := tests.New(t)

	baseURL := strings.TrimRight(config.From(client.Context()).App.URL, "/")

	client.Get("/robots.txt").
		AssertOK().
		AssertHeader("Content-Type", "text/plain; charset=utf-8").
		AssertSee("User-agent: *").
		AssertSee("Disallow: /dashboard").
		AssertSee("Disallow: /login").
		AssertSee("Disallow: /register").
		AssertSee("Disallow: /forgot-password").
		AssertSee("Disallow: /reset-password").
		AssertSee("Disallow: /profile").
		AssertSee("Sitemap: " + baseURL + "/sitemap.xml")
}
