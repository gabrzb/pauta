package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

func ManageWorkspaces() auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		if !user.Superadmin {
			return auth.Deny("Só superadmins acessam esta página.")
		}

		return nil
	}
}
