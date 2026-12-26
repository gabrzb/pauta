package identity

import (
	"cmp"
	"context"
	"errors"
	"strings"

	"go.laravel.com/auth/social"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/mail"
	"go.laravel.com/model"

	"app/lang"
	"app/mails"
	"app/models"
	"app/services/platform"
)

var ErrSignUpClosed = errors.New("Only people with an invite can sign up. Open the invite link you received.")

func Register(ctx context.Context, name, email, password string) (*models.User, error) {
	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return nil, err
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (*models.User, error) {
		existing, err := model.Query[models.User]().WhereEq("email", email).First(ctx)
		if err == nil {
			brand, err := platform.Brand(ctx, &existing)
			if err != nil {
				return nil, err
			}

			return nil, mail.To(&existing).Queue(ctx, mails.AccountExists{Brand: brand})
		}
		if !db.IsNotFound(err) {
			return nil, err
		}

		user := models.User{Name: name, Email: email, Password: &hashed, Language: lang.Own(ctx)}
		if err := model.Create(ctx, &user); err != nil {
			return nil, err
		}

		return &user, SendCode(ctx, &user, EmailCode, "")
	})
}

func MarkEmailVerified(ctx context.Context, user *models.User) error {
	if user.EmailVerifiedAt != nil {
		return nil
	}

	return model.Update(ctx, user, db.Values{"email_verified_at": date.Now(ctx)})
}

func UserFromProfile(ctx context.Context, profile *social.Profile, mayCreate bool) (*models.User, error) {
	linked, err := model.Query[models.User]().
		WhereEq("provider", profile.Provider).WhereEq("provider_id", profile.ID).First(ctx)
	if err == nil {
		return &linked, nil
	}
	if !db.IsNotFound(err) {
		return nil, err
	}

	email := strings.ToLower(profile.VerifiedEmail())
	if email == "" {
		return nil, nil
	}

	user, err := model.Query[models.User]().WhereEq("email", email).First(ctx)
	if db.IsNotFound(err) {
		if !mayCreate {
			return nil, ErrSignUpClosed
		}
		now := date.Now(ctx)
		user = models.User{
			Name:            cmp.Or(profile.Name, email),
			Email:           email,
			EmailVerifiedAt: &now,
			Provider:        &profile.Provider,
			ProviderID:      &profile.ID,
			Language:        lang.Own(ctx),
		}

		return &user, model.Create(ctx, &user)
	}
	if err != nil {
		return nil, err
	}

	if user.EmailVerifiedAt == nil {
		// Whoever signed up with this unverified e-mail may not own it: their
		// password goes, and with it every session it opened.
		if err := model.Update(ctx, &user, db.Values{"password": nil, "email_verified_at": date.Now(ctx)}); err != nil {
			return nil, err
		}
	}
	if user.Provider == nil {
		if err := model.Update(ctx, &user, db.Values{"provider": profile.Provider, "provider_id": profile.ID}); err != nil {
			return nil, err
		}
	}

	return &user, nil
}
