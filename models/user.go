package models

import (
	"context"
	"path"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/mail"
)

type User struct {
	ID              int64                 `json:"id"`
	Name            string                `json:"name"`
	Email           string                `json:"email"`
	EmailVerifiedAt *time.Time            `json:"email_verified_at"`
	Password        *string               `json:"-"`
	RememberToken   *string               `json:"-"`
	Provider        *social.Provider      `json:"-"`
	ProviderID      *string               `json:"-"`
	SessionEpoch    int64                 `json:"-" db:",default"`
	AvatarPath      *string               `json:"-"`
	Preferences     *db.JSON[Preferences] `json:"-"`
	// Superadmin creates workspaces and belongs to none; only commands.Superadmin grants it.
	Superadmin bool `json:"superadmin"`
	// DigestedMessageID is the newest mention an e-mail digest already carried.
	DigestedMessageID *int64 `json:"-"`
	// ReadMentionID is the newest message "Marcar como lidas" covered in the mentions inbox.
	ReadMentionID *int64 `json:"-"`
	// The second step of a login; identity.Methods lists the ones that are on.
	TwoFactorEmail bool                     `json:"-" db:",default"`
	TotpSecret     *crypt.Encrypted[string] `json:"-"`
	// TotpLastStep is the 30 s step of the last authenticator code accepted, so none works twice.
	TotpLastStep *int64    `json:"-"`
	LoginKeyHash *string   `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	if u.Password == nil {
		return ""
	}

	return *u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

func (u User) MailAddress() mail.Address {
	return mail.Address{Name: u.Name, Email: u.Email}
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

// AvatarVersion names the photo at avatarPath, so the URL of a new photo
// changes and no browser shows the old one from its cache: empty without one.
func AvatarVersion(avatarPath *string) string {
	if avatarPath == nil {
		return ""
	}

	return strings.TrimSuffix(path.Base(*avatarPath), path.Ext(*avatarPath))
}
