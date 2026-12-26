package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/lang"
	"app/models"
)

func ManageWorkspaces() auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		if !user.Superadmin {
			return auth.Deny(lang.T(ctx, "Only superadmins can open this page."))
		}

		return nil
	}
}
