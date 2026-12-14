// Package policies holds the workspace's abilities, decided for an actor:
// check them with auth.AuthorizeFor(ctx, actor, ...).
package policies

import (
	"context"
	"slices"

	"go.laravel.com/auth"

	"app/models"
)

// Use allows a configurable permission, such as sending attachments.
func Use(perm models.Permission) auth.Ability[models.Actor] {
	return func(_ context.Context, actor *models.Actor) error {
		return auth.Allow(actor.Can(perm))
	}
}

// Administer allows the admin area: members, groups, employees and profiles.
func Administer() auth.Ability[models.Actor] {
	return func(_ context.Context, actor *models.Actor) error {
		if !actor.Role.Administers() {
			return auth.Deny("Só administradores acessam esta parte do workspace.")
		}

		return nil
	}
}

// EditProfile allows setting the permissions of role. Only the configurable
// roles have a profile to edit.
func EditProfile(role models.Role) auth.Ability[models.Actor] {
	return func(ctx context.Context, actor *models.Actor) error {
		if !slices.Contains(models.ConfigurableRoles, role) {
			return auth.DenyAsNotFound()
		}

		return Administer()(ctx, actor)
	}
}

// ChangeRole allows giving target the role to. Nobody changes their own role
// or the owner's, and nobody becomes a second owner.
func ChangeRole(target *models.WorkspaceMember, to models.Role) auth.Ability[models.Actor] {
	return func(_ context.Context, actor *models.Actor) error {
		if to == models.RoleOwner {
			return auth.Deny("Cada workspace tem uma só proprietária.")
		}

		return manage(actor, target)
	}
}

// RemoveMember allows taking target out of the workspace.
func RemoveMember(target *models.WorkspaceMember) auth.Ability[models.Actor] {
	return func(_ context.Context, actor *models.Actor) error {
		return manage(actor, target)
	}
}

// ResetPassword allows e-mailing target a link to choose a new password.
func ResetPassword(target *models.WorkspaceMember) auth.Ability[models.Actor] {
	return func(_ context.Context, actor *models.Actor) error {
		return manage(actor, target)
	}
}

func manage(actor *models.Actor, target *models.WorkspaceMember) error {
	switch {
	case target.WorkspaceID != actor.WorkspaceID:
		return auth.DenyAsNotFound()
	case !actor.Role.Administers():
		return auth.Deny("Só a administração do workspace pode fazer isso.")
	case target.UserID == actor.UserID:
		return auth.Deny("Você não pode mudar o próprio acesso.")
	case target.Role == models.RoleOwner:
		return auth.Deny("A proprietária não pode ser rebaixada nem removida.")
	}

	return nil
}

// ManageAccess allows blocking target, unblocking them and giving them a code.
func ManageAccess(target *models.WorkspaceMember) auth.Ability[models.Actor] {
	return func(_ context.Context, actor *models.Actor) error {
		return manage(actor, target)
	}
}
