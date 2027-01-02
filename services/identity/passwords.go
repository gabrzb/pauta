package identity

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// SetFirstPassword says false when the account already has a password.
func SetFirstPassword(ctx context.Context, userID int64, password string) (bool, error) {
	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return false, err
	}
	set, err := model.Query[models.User]().WhereEq("id", userID).WhereNull("password").Update(ctx, db.Values{"password": hashed})

	return set > 0, err
}

func ResetPassword(r *web.Request, email, token, password string) (*models.User, error) {
	return db.TransactionValue(r, func(ctx context.Context) (*models.User, error) {
		user, err := auth.ResetPassword[models.User](r.WithContext(ctx), email, token, password)
		if err != nil {
			return nil, err
		}
		_, err = InvalidateSessions(ctx, user.ID)

		return user, err
	})
}

func SetLanguage(ctx context.Context, user *models.User, language *string) error {
	return model.Update(ctx, user, db.Values{"language": language})
}
