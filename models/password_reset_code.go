package models

import "time"

type PasswordResetCode struct {
	ID        int64     `json:"id"`
	Email     string    `json:"email"`
	CodeHash  string    `json:"-"`
	ExpiresAt time.Time `json:"expires_at"`
	Attempts  int64     `json:"attempts" db:",default"`
	CreatedAt time.Time `json:"created_at"`
}
