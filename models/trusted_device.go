package models

import "time"

// TrustedDevice is a browser that confirmed a code sent by e-mail. Only the
// SHA-256 of the device cookie's ID is stored.
type TrustedDevice struct {
	ID         int64     `json:"id"`
	UserID     int64     `json:"user_id"`
	DeviceHash string    `json:"-"`
	LastUsedAt time.Time `json:"last_used_at"`
	CreatedAt  time.Time `json:"created_at"`
}
