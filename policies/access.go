package policies

import (
	"context"
	"slices"

	"go.laravel.com/auth"

	"app/lang"
	"app/models"
)

func Use(perm models.Permission) auth.Ability[models.Actor] {
	return func(_ context.Context, actor *models.Actor) error {
		return auth.Allow(actor.Can(perm))
	}
}

func Administer() auth.Ability[models.Actor] {
	return func(ctx context.Context, actor *models.Actor) error {
		if !actor.Role.Administers() {
			return auth.Deny(lang.T(ctx, "Only administrators can open this part of the workspace."))
		}

		return nil
	}
}

func EditProfile(role models.Role) auth.Ability[models.Actor] {
	return func(ctx context.Context, actor *models.Actor) error {
		if !slices.Contains(models.ConfigurableRoles, role) {
			return auth.DenyAsNotFound()
		}

		return Administer()(ctx, actor)
	}
}

func ChangeRole(target *models.WorkspaceMember, to models.Role) auth.Ability[models.Actor] {
	return func(ctx context.Context, actor *models.Actor) error {
		if to == models.RoleOwner {
			return auth.Deny(lang.T(ctx, "Each workspace has only one owner."))
		}

		return manage(ctx, actor, target)
	}
}

func manage(ctx context.Context, actor *models.Actor, target *models.WorkspaceMember) error {
	switch {
	case target.WorkspaceID != actor.WorkspaceID:
		return auth.DenyAsNotFound()
	case !actor.Role.Administers():
		return auth.Deny(lang.T(ctx, "Only the workspace's administrators can do this."))
	case target.UserID == actor.UserID:
		return auth.Deny(lang.T(ctx, "You can't change your own access."))
	case target.Role == models.RoleOwner:
		return auth.Deny(lang.T(ctx, "The owner can't be demoted or removed."))
	}

	return nil
}

func ManageMember(target *models.WorkspaceMember) auth.Ability[models.Actor] {
	return func(ctx context.Context, actor *models.Actor) error {
		return manage(ctx, actor, target)
	}
}
