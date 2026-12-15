package models

import (
	"time"

	"go.laravel.com/auth"
)

const (
	PostStatusDraft     = "draft"
	PostStatusPublished = "published"
)

type Post struct {
	ID              int64      `json:"id"`
	UserID          int64      `json:"user_id"`
	Title           string     `json:"title"`
	Slug            string     `json:"slug"`
	Excerpt         *string    `json:"excerpt"`
	Content         string     `json:"content"`
	Status          string     `json:"status" db:",default"`
	MetaTitle       *string    `json:"meta_title"`
	MetaDescription *string    `json:"meta_description"`
	PublishedAt     *time.Time `json:"published_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

func ManagePost(post *Post) auth.Ability[User] {
	return func(user *User) error {
		if user.Role == RoleAdmin {
			return nil
		}

		if user.Role == RoleEditor && post != nil && post.UserID == user.ID {
			return nil
		}

		return auth.Deny("You do not have permission to manage this post.")
	}
}
