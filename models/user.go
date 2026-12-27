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
	ID                int64                                       `json:"id"`
	Name              string                                      `json:"name"`
	Email             string                                      `json:"email"`
	EmailVerifiedAt   *time.Time                                  `json:"email_verified_at"`
	Password          *string                                     `json:"-"`
	RememberToken     *string                                     `json:"-"`
	Provider          *social.Provider                            `json:"-"`
	ProviderID        *string                                     `json:"-"`
	SessionEpoch      int64                                       `json:"-" db:",default"`
	AvatarPath        *string                                     `json:"-"`
	Preferences       *db.JSON[Preferences]                       `json:"-"`
	Language          *string                                     `json:"-"`
	Superadmin        bool                                        `json:"superadmin"`
	DigestedMessageID *int64                                      `json:"-"`
	ReadMentionID     *int64                                      `json:"-"`
	TwoFactorEmail    bool                                        `json:"-" db:",default"`
	TwoFactor         *crypt.Encrypted[auth.TwoFactorCredentials] `json:"-"`
	LoginKeyHash      *string                                     `json:"-"`
	CreatedAt         time.Time                                   `json:"created_at"`
	UpdatedAt         time.Time                                   `json:"updated_at"`
}

func (u User) AuthIdentifier() string {
	return IDString(u.ID)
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

func (u User) TwoFactorAccount() string {
	return u.Email
}

func (u User) TwoFactorCredentials() *auth.TwoFactorCredentials {
	if u.TwoFactor == nil {
		return nil
	}

	return &u.TwoFactor.Value
}

func (u User) MailAddress() mail.Address {
	return mail.Address{Name: u.Name, Email: u.Email}
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

func AvatarVersion(avatarPath *string) string {
	if avatarPath == nil {
		return ""
	}

	return strings.TrimSuffix(path.Base(*avatarPath), path.Ext(*avatarPath))
}

// IDString is how an ID goes to the browser, whose numbers can't hold every int64.
func IDString(id int64) string {
	return strconv.FormatInt(id, 10)
}
