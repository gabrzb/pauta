package models

import "time"

// AuthCode is a 6-digit code sent by e-mail. Only its HMAC is stored.
type AuthCode struct {
	ID         int64      `json:"id"`
	UserID     int64      `json:"user_id"`
	Purpose    string     `json:"purpose"`
	CodeHash   string     `json:"-"`
	DeviceHash *string    `json:"-"`
	Attempts   int64      `json:"attempts" db:",default"`
	ExpiresAt  time.Time  `json:"expires_at"`
	UsedAt     *time.Time `json:"used_at"`
	CreatedAt  time.Time  `json:"created_at"`
}
