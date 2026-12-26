package models

import (
	"time"
)

type Settings struct {
	ID           int64   `json:"-"`
	Name         *string `json:"name"`
	LogoPath     *string `json:"-"`
	Language     string  `json:"language" db:",default"`
	InviteOnly   bool    `json:"invite_only"`
	MaxFileMB    int     `json:"max_file_mb" db:"max_file_mb"`
	InviteDays   int     `json:"invite_days"`
	CodeDays     int     `json:"code_days"`
	StorageGB    *int    `json:"storage_gb" db:"storage_gb"`
	MailHost     *string `json:"-"`
	MailPort     int     `json:"-"`
	MailUsername *string `json:"-"`
	// MailPassword is encrypted. Only sending reads it, so a changed APP_KEY stops the e-mails and not every page.
	MailPassword *string    `json:"-"`
	MailFrom     *string    `json:"-"`
	SetUpAt      *time.Time `json:"-"`
	CreatedAt    *time.Time `json:"-"`
	UpdatedAt    *time.Time `json:"-"`
}

func (Settings) TableName() string {
	return "settings"
}
