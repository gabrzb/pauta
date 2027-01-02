package identity

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services/access"
)

func SetSuperadmin(ctx context.Context, user *models.User, superadmin bool) error {
	action := "superadmin.granted"
	if !superadmin {
		action = "superadmin.revoked"
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Update(ctx, user, db.Values{"superadmin": superadmin}); err != nil {
			return err
		}

		return access.Audit(ctx, &models.Actor{}, action, "user", user.ID, map[string]any{"email": user.Email})
	})
}
