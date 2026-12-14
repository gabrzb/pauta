package models

import "time"

// AccessCode is an employee's AT-XXXXX code. Only its HMAC is stored.
type AccessCode struct {
	ID          int64      `json:"id"`
	WorkspaceID int64      `json:"workspace_id"`
	UserID      int64      `json:"user_id"`
	CodeHash    string     `json:"-"`
	SentVia     string     `json:"sent_via"`
	ExpiresAt   time.Time  `json:"expires_at"`
	UsedAt      *time.Time `json:"used_at"`
	CreatedAt   time.Time  `json:"created_at"`
}
