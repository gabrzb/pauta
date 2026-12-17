package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

// ManageWorkspaces allows creating workspaces and inviting who runs them. It
// says nothing about getting into one, which takes a membership.
func ManageWorkspaces() auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		if !user.Superadmin {
			return auth.Deny("Só superadmins acessam esta página.")
		}

		return nil
	}
}
