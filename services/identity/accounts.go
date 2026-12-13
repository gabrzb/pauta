package identity

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"strings"

	"go.laravel.com/auth/social"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/mail"
	"go.laravel.com/model"

	"app/mails"
	"app/models"
)

// Register creates an unverified account and sends its e-mail code. When the
// e-mail already has an account, it changes nothing, e-mails the owner instead
// and returns nil, so the sign-up form never reveals who has an account.
func Register(ctx context.Context, name, email, password string) (*models.User, error) {
	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return nil, err
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (*models.User, error) {
		existing, err := model.Query[models.User]().Where("email", "=", email).First(ctx)
		if err == nil {
			return nil, mail.To(&existing).Queue(ctx, mails.AccountExists{})
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}

		user := models.User{Name: name, Email: email, Password: &hashed}
		if err := model.Create(ctx, &user); err != nil {
			return nil, err
		}

		return &user, SendCode(ctx, &user, EmailCode, "")
	})
}

// MarkEmailVerified records that the user proved they own their e-mail.
func MarkEmailVerified(ctx context.Context, user *models.User) error {
	if user.EmailVerifiedAt != nil {
		return nil
	}

	return model.Update(ctx, user, db.Values{"email_verified_at": date.Now(ctx)})
}

// UserFromProfile finds or creates the account of someone who logged in with
// a provider. It links an existing account only through an e-mail the provider
// verified, and returns nil when there is none.
func UserFromProfile(ctx context.Context, profile *social.Profile) (*models.User, error) {
	linked, err := model.Query[models.User]().
		Where("provider", "=", profile.Provider).Where("provider_id", "=", profile.ID).First(ctx)
	if err == nil {
		return &linked, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	email := strings.ToLower(profile.VerifiedEmail())
	if email == "" {
		return nil, nil
	}

	user, err := model.Query[models.User]().Where("email", "=", email).First(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		now := date.Now(ctx)
		user = models.User{
			Name:            cmp.Or(profile.Name, email),
			Email:           email,
			EmailVerifiedAt: &now,
			Provider:        &profile.Provider,
			ProviderID:      &profile.ID,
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
