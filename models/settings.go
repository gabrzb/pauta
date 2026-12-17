package models

import (
	"time"

	"go.laravel.com/crypt"
)

// Settings are the platform's, set by a superadmin. The table has one row,
// which its migration creates.
type Settings struct {
	ID int64 `json:"-"`
	// Name is nil while the platform goes by APP_NAME.
	Name       *string `json:"name"`
	LogoPath   *string `json:"-"`
	InviteOnly bool    `json:"invite_only"`
	MaxFileMB  int     `json:"max_file_mb" db:"max_file_mb"`
	InviteDays int     `json:"invite_days"`
	CodeDays   int     `json:"code_days"`
	// StorageGB is each workspace's share of the disk; nil is no limit.
	StorageGB *int `json:"storage_gb" db:"storage_gb"`
	// MailHost is nil while e-mails go out through the server in .env.
	MailHost     *string                  `json:"-"`
	MailPort     int                      `json:"-"`
	MailUsername *string                  `json:"-"`
	MailPassword *crypt.Encrypted[string] `json:"-"`
	MailFrom     *string                  `json:"-"`
	CreatedAt    *time.Time               `json:"-"`
	UpdatedAt    *time.Time               `json:"-"`
}

func (Settings) TableName() string {
	return "settings"
}
