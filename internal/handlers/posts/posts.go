package posts

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"laravel-go/internal/i18n"
	"laravel-go/internal/models"
)

var slugPattern = rule.Regex(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

type StoreForm struct {
	Title           string  `json:"title"`
	Slug            string  `json:"slug" transform:"lowercase"`
	Excerpt         *string `json:"excerpt"`
	Content         string  `json:"content"`
	Status          string  `json:"status"`
	MetaTitle       *string `json:"meta_title"`
	MetaDescription *string `json:"meta_description"`
}

func (f *StoreForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Slug, rule.Bail, rule.Max(255), slugPattern, model.Unique[models.Post]()),
		rule.Field(&f.Excerpt, rule.Max(500)),
		rule.Field(&f.Content, rule.Required),
		rule.Field(&f.Status, rule.In(models.PostStatusDraft, models.PostStatusPublished)),
		rule.Field(&f.MetaTitle, rule.Max(255)),
		rule.Field(&f.MetaDescription, rule.Max(500)),
	)
}

type UpdateForm struct {
	Title           string  `json:"title"`
	Slug            string  `json:"slug" transform:"lowercase"`
	Excerpt         *string `json:"excerpt"`
	Content         string  `json:"content"`
	Status          string  `json:"status"`
	MetaTitle       *string `json:"meta_title"`
	MetaDescription *string `json:"meta_description"`

	post models.Post
}

func (f *UpdateForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Slug, rule.Bail, rule.Max(255), slugPattern, model.Unique[models.Post]().Ignore(f.post)),
		rule.Field(&f.Excerpt, rule.Max(500)),
		rule.Field(&f.Content, rule.Required),
		rule.Field(&f.Status, rule.In(models.PostStatusDraft, models.PostStatusPublished)),
		rule.Field(&f.MetaTitle, rule.Max(255)),
		rule.Field(&f.MetaDescription, rule.Max(500)),
	)
}

func Index(r *web.Request) *web.Response {
	user := r.User[models.User]()

	q := model.Query[models.Post]().With("user").Latest("created_at")
	if user.Role != models.RoleAdmin {
		q = q.WhereEq("user_id", user.ID)
	}

	posts, err := q.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Dashboard/Posts/Index", inertia.Props{
		"posts": posts,
	})
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Dashboard/Posts/Create", nil)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreForm]()
	if err != nil {
		return web.Fail(err)
	}

	user := r.User[models.User]()
	status := normalizeStatus(form.Status)

	slug := form.Slug
	if slug == "" {
		slug, err = uniqueSlug(r, form.Title, 0)
		if err != nil {
			return web.Fail(err)
		}
	}

	var publishedAt *time.Time
	if status == models.PostStatusPublished {
		now := time.Now().UTC()
		publishedAt = &now
	}

	post := models.Post{
		UserID:          user.ID,
		Title:           form.Title,
		Slug:            slug,
		Excerpt:         form.Excerpt,
		Content:         form.Content,
		Status:          status,
		MetaTitle:       form.MetaTitle,
		MetaDescription: form.MetaDescription,
		PublishedAt:     publishedAt,
	}

	if err := model.Create(r, &post); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", i18n.T(i18n.FromRequest(r), "posts.created"))
	return web.RedirectRoute("dashboard.posts.index")
}

func Edit(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r, "id")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManagePost(&post)); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Dashboard/Posts/Edit", inertia.Props{
		"post": post,
	})
}

func Update(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r, "id")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManagePost(&post)); err != nil {
		return web.Fail(err)
	}

	form := UpdateForm{post: post}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	status := normalizeStatus(form.Status)

	slug := form.Slug
	if slug == "" {
		slug, err = uniqueSlug(r, form.Title, post.ID)
		if err != nil {
			return web.Fail(err)
		}
	}

	var publishedAt *time.Time
	if status == models.PostStatusPublished {
		if post.PublishedAt != nil {
			publishedAt = post.PublishedAt
		} else {
			now := time.Now().UTC()
			publishedAt = &now
		}
	}

	if err := model.Update(r, &post, db.Values{
		"title":            form.Title,
		"slug":             slug,
		"excerpt":          form.Excerpt,
		"content":          form.Content,
		"status":           status,
		"meta_title":       form.MetaTitle,
		"meta_description": form.MetaDescription,
		"published_at":     publishedAt,
	}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", i18n.T(i18n.FromRequest(r), "posts.updated"))
	return web.RedirectRoute("dashboard.posts.index")
}

func Destroy(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r, "id")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManagePost(&post)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &post); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", i18n.T(i18n.FromRequest(r), "posts.deleted"))
	return web.RedirectRoute("dashboard.posts.index")
}

func normalizeStatus(status string) string {
	if status == models.PostStatusPublished {
		return models.PostStatusPublished
	}
	return models.PostStatusDraft
}

func slugify(s string) string {
	var b strings.Builder
	prevDash := false

	for _, r := range strings.ToLower(strings.TrimSpace(s)) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			prevDash = false
		} else if !prevDash && b.Len() > 0 {
			b.WriteByte('-')
			prevDash = true
		}
	}

	return strings.TrimRight(b.String(), "-")
}

func uniqueSlug(ctx context.Context, title string, ignoreID int64) (string, error) {
	base := slugify(title)
	if base == "" {
		base = "post"
	}

	candidate := base
	for i := 2; ; i++ {
		q := model.Query[models.Post]().WhereEq("slug", candidate)
		if ignoreID > 0 {
			q = q.WhereNe("id", ignoreID)
		}
		exists, err := q.Exists(ctx)
		if err != nil {
			return "", err
		}
		if !exists {
			return candidate, nil
		}
		candidate = fmt.Sprintf("%s-%d", base, i)
	}
}
