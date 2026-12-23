package models

import "time"

// APIToken is one device's login. It stops working when the user's session
// epoch moves on, as their browser sessions do.
type APIToken struct {
	ID           int64     `json:"id"`
	UserID       int64     `json:"user_id"`
	Name         string    `json:"name"`
	TokenHash    string    `json:"-"`
	SessionEpoch int64     `json:"-"`
	LastUsedAt   time.Time `json:"last_used_at"`
	CreatedAt    time.Time `json:"created_at"`
}
