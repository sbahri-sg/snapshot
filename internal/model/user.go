package model

import "time"

type User struct {
	ID           string    `json:"id"`
	Email        string    `json:"email"`
	APIKey       string    `json:"api_key"`
	Plan         string    `json:"plan"`
	QuotaLimit   int       `json:"quota_limit"`
	QuotaUsed    int       `json:"quota_used"`
	QuotaResetAt time.Time `json:"quota_reset_at"`
	IsActive     bool      `json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
