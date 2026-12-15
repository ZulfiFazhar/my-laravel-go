package seo

import (
	"encoding/xml"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"laravel-go/internal/models"
)

type sitemapURLSet struct {
	XMLName xml.Name     `xml:"urlset"`
	Xmlns   string       `xml:"xmlns,attr"`
	URLs    []sitemapURL `xml:"url"`
}

type sitemapURL struct {
	Loc     string `xml:"loc"`
	LastMod string `xml:"lastmod,omitempty"`
}

func Sitemap(r *web.Request) *web.Response {
	posts, err := model.Query[models.Post]().
		WhereEq("status", models.PostStatusPublished).
		Latest("published_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	baseURL := strings.TrimRight(config.From(r).App.URL, "/")

	urls := make([]sitemapURL, 0, len(posts)+1)
	urls = append(urls, sitemapURL{
		Loc: baseURL + "/",
	})

	for _, post := range posts {
		urls = append(urls, sitemapURL{
			Loc:     baseURL + "/blog/" + post.Slug,
			LastMod: post.UpdatedAt.UTC().Format(time.RFC3339),
		})
	}

	payload, err := xml.MarshalIndent(sitemapURLSet{
		Xmlns: "http://www.sitemaps.org/schemas/sitemap/0.9",
		URLs:  urls,
	}, "", "  ")
	if err != nil {
		return web.Fail(err)
	}

	return web.Text(xml.Header+string(payload)+"\n").
		WithHeader("Content-Type", "application/xml; charset=utf-8")
}

func Robots(r *web.Request) *web.Response {
	baseURL := strings.TrimRight(config.From(r).App.URL, "/")

	lines := []string{
		"User-agent: *",
		"Disallow: /dashboard",
		"Disallow: /login",
		"Disallow: /register",
		"Disallow: /forgot-password",
		"Disallow: /reset-password",
		"Disallow: /profile",
		"",
		"Sitemap: " + baseURL + "/sitemap.xml",
		"",
	}

	return web.Text(strings.Join(lines, "\n"))
}
