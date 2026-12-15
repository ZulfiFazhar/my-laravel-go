package factories

import (
	"go.laravel.com/factory"

	"laravel-go/internal/models"
)

var Post = factory.New(func(fake *factory.Faker) models.Post {
	return models.Post{
		Title:   fake.Sentence(),
		Slug:    fake.Unique().Slug(),
		Excerpt: new(fake.Sentence()),
		Content: fake.Paragraphs(3),
		Status:  models.PostStatusDraft,
	}
}).For("user", User)

func Published(fake *factory.Faker, post *models.Post) {
	post.Status = models.PostStatusPublished
	post.PublishedAt = new(fake.Now())
}
