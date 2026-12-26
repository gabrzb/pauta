// Package setup takes a new install from no accounts to a superadmin who can
// always get back in: a confirmed e-mail, a working mail server and a login key.
package setup

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/lang"
	"app/models"
	"app/services"
	"app/services/access"
	"app/services/identity"
	"app/services/platform"
)

type Step string

const (
	Account Step = "account"
	Mail    Step = "mail"
	Confirm Step = "confirm"
	Key     Step = "key"
	Ready   Step = "ready"
)

var (
	ErrEmailTaken = errors.New("There is already an account with this e-mail. Use another one.")
	ErrStarted    = errors.New("setup: the superadmin already exists")
	ErrUnfinished = errors.New("setup: a required step is missing")
)

func Open(ctx context.Context) (bool, error) {
	if services.From(ctx).SetupToken == "" {
		return false, nil
	}
	settings, err := platform.Settings(ctx)

	return err == nil && settings.SetUpAt == nil, err
}

func Matches(ctx context.Context, token string) bool {
	want, got := sha256.Sum256([]byte(services.From(ctx).SetupToken)), sha256.Sum256([]byte(token))

	return subtle.ConstantTimeCompare(want[:], got[:]) == 1
}

// Superadmin is the account the install is for, or nil before it exists.
func Superadmin(ctx context.Context) (*models.User, error) {
	user, err := model.Query[models.User]().WhereEq("superadmin", true).OrderBy("id").First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}

	return &user, err
}

func Next(settings *models.Settings, user *models.User) Step {
	switch {
	case user == nil:
		return Account
	case settings.MailHost == nil:
		return Mail
	case user.EmailVerifiedAt == nil:
		return Confirm
	case user.LoginKeyHash == nil:
		return Key
	}

	return Ready
}

func CreateSuperadmin(ctx context.Context, name, email, password string) (*models.User, error) {
	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return nil, err
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (*models.User, error) {
		// The lock makes two submits take turns, so only one account comes out.
		settings, err := model.Query[models.Settings]().LockForUpdate().First(ctx)
		if err != nil {
			return nil, err
		}
		existing, err := Superadmin(ctx)
		if err != nil {
			return nil, err
		}
		if existing != nil {
			return nil, ErrStarted
		}
		if err := free(ctx, email); err != nil {
			return nil, err
		}
		// What they install in becomes the platform's language, which they then follow like everyone.
		if err := model.Update(ctx, &settings, db.Values{"language": lang.Of(ctx)}); err != nil {
			return nil, err
		}
		user := models.User{Name: name, Email: email, Password: &hashed, Superadmin: true}
		if err := model.Create(ctx, &user); err != nil {
			return nil, err
		}

		return &user, access.Audit(ctx, &models.Actor{UserID: user.ID}, "superadmin.granted", "user", user.ID, map[string]any{"email": email})
	})
}

// SendCode e-mails the code that proves the address, after moving the account
// to email when the first one was mistyped.
func SendCode(ctx context.Context, user *models.User, email string) error {
	if email == user.Email {
		return identity.ResendCode(ctx, user, identity.EmailCode, "")
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := free(ctx, email); err != nil {
			return err
		}
		if err := model.Update(ctx, user, db.Values{"email": email, "email_verified_at": nil}); err != nil {
			return err
		}

		return identity.SendCode(ctx, user, identity.EmailCode, "")
	})
}

func ConfirmEmail(ctx context.Context, user *models.User, code string) error {
	if err := identity.ConfirmCode(ctx, user.ID, identity.EmailCode, "", code); err != nil {
		return err
	}

	return identity.MarkEmailVerified(ctx, user)
}

func Finish(ctx context.Context, user *models.User) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		settings, err := model.Query[models.Settings]().LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		if Next(&settings, user) != Ready {
			return ErrUnfinished
		}
		if err := model.Update(ctx, &settings, db.Values{"set_up_at": date.Now(ctx)}); err != nil {
			return err
		}

		return access.Audit(ctx, &models.Actor{UserID: user.ID}, "setup.finished", "settings", 0, nil)
	})
}

func free(ctx context.Context, email string) error {
	taken, err := model.Query[models.User]().WhereEq("email", email).Exists(ctx)
	if err == nil && taken {
		return ErrEmailTaken
	}

	return err
}
