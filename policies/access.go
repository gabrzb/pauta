package policies

import (
	"context"
	"slices"

	"go.laravel.com/auth"

	"app/models"
)

func Use(perm models.Permission) auth.Ability[models.Actor] {
	return func(_ context.Context, actor *models.Actor) error {
		return auth.Allow(actor.Can(perm))
	}
}

func Administer() auth.Ability[models.Actor] {
	return func(_ context.Context, actor *models.Actor) error {
		if !actor.Role.Administers() {
			return auth.Deny("Só administradores acessam esta parte do workspace.")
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
	return func(_ context.Context, actor *models.Actor) error {
		if to == models.RoleOwner {
			return auth.Deny("Cada workspace tem uma só proprietária.")
		}

		return manage(actor, target)
	}
}

func RemoveMember(target *models.WorkspaceMember) auth.Ability[models.Actor] {
	return func(_ context.Context, actor *models.Actor) error {
		return manage(actor, target)
	}
}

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

func ManageAccess(target *models.WorkspaceMember) auth.Ability[models.Actor] {
	return func(_ context.Context, actor *models.Actor) error {
		return manage(actor, target)
	}
}
