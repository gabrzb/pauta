package models

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

// Users is where Laravel finds and updates accounts.
type Users struct{ auth.ModelUsers[User] }

// UpdateTwoFactor also works for whoever only logs in with Google. Laravel's
// compares the password with "=", which a null never matches.
func (u Users) UpdateTwoFactor(ctx context.Context, user *User, update auth.TwoFactorUpdate) (*User, error) {
	if user.Password != nil {
		return u.ModelUsers.UpdateTwoFactor(ctx, user, update)
	}

	values := db.Values{"two_factor": nil, "remember_token": update.RememberToken()}
	if !update.IsDisable() {
		values = db.Values{"two_factor": crypt.NewEncrypted(*update.Credentials())}
	}
	// Each update changes updated_at, so of two at once only the first one counts.
	changed, err := model.Query[User]().WhereEq("id", user.ID).WhereNull("password").WhereEq("updated_at", user.UpdatedAt).
		Update(db.Writer(ctx), values)
	if err != nil || changed == 0 {
		return nil, err
	}

	return u.Find(ctx, user.AuthIdentifier())
}
