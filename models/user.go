package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

const (
	RoleAdmin  = "admin"
	RoleEditor = "editor"
	RoleUser   = "user"
)

type User struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	Role            string     `json:"role" db:",default"`
	RememberToken   *string    `json:"-"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type UserSummary struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

func AccessDashboard() auth.Ability[User] {
	return func(user *User) error {
		return auth.Allow(user.Role == RoleAdmin || user.Role == RoleEditor)
	}
}

func ManageUsers() auth.Ability[User] {
	return func(user *User) error {
		return auth.Allow(user.Role == RoleAdmin)
	}
}
