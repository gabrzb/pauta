// Package access holds roles, the workspace's permission profiles, the actor
// and the audit log.
package access

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/policies"
)

// EffectiveRole is the broadest of the member's own role and the profiles of
// their groups, read afresh: leaving a group takes its profile away at once.
func EffectiveRole(ctx context.Context, member *models.WorkspaceMember) (models.Role, error) {
	profiles, err := db.Table("groups").Join("group_members", "group_members.group_id", "=", "groups.id").
		WhereEq("groups.workspace_id", member.WorkspaceID).WhereEq("group_members.user_id", member.UserID).
		Pluck[models.Role](ctx, "groups.profile")
	role := member.Role
	for _, p := range profiles {
		if p.Broader(role) {
			role = p
		}
	}

	return role, err
}

// LoadActor builds the actor for member, reading its permissions fresh, so a
// profile change applies on the member's next request.
func LoadActor(ctx context.Context, member *models.WorkspaceMember) (*models.Actor, error) {
	role, err := EffectiveRole(ctx, member)
	if err != nil {
		return nil, err
	}
	actor := &models.Actor{UserID: member.UserID, WorkspaceID: member.WorkspaceID, Role: role, Perms: map[models.Permission]bool{}}
	if role.Administers() {
		return actor, nil
	}

	rows, err := model.Query[models.RolePermission]().
		WhereEq("workspace_id", member.WorkspaceID).WhereEq("role", role).WhereEq("allowed", true).
		Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		actor.Perms[row.Permission] = true
	}

	return actor, nil
}

// Audit records an administrative action by actor on a target.
func Audit(ctx context.Context, actor *models.Actor, action, targetType string, targetID int64, data map[string]any) error {
	if data == nil {
		data = map[string]any{}
	}

	return model.Create(ctx, &models.AuditLog{
		WorkspaceID: actor.WorkspaceID,
		ActorID:     &actor.UserID,
		Action:      action,
		TargetType:  targetType,
		TargetID:    targetID,
		Data:        db.JSON[map[string]any]{V: data},
		CreatedAt:   date.Now(ctx),
	})
}

// Profiles returns the permissions the workspace gives each configurable role.
func Profiles(ctx context.Context, actor *models.Actor) (map[models.Role]map[models.Permission]bool, error) {
	if err := auth.AuthorizeFor(ctx, actor, policies.Administer()); err != nil {
		return nil, err
	}
	rows, err := model.Query[models.RolePermission]().WhereEq("workspace_id", actor.WorkspaceID).Get(ctx)
	if err != nil {
		return nil, err
	}

	profiles := map[models.Role]map[models.Permission]bool{}
	for _, role := range models.ConfigurableRoles {
		profiles[role] = map[models.Permission]bool{}
	}
	for _, row := range rows {
		profiles[row.Role][row.Permission] = row.Allowed
	}

	return profiles, nil
}

// SaveProfile sets the permissions of role to allowed, where a permission
// left out is denied. Members with the role get them on their next request.
func SaveProfile(ctx context.Context, actor *models.Actor, role models.Role, allowed map[models.Permission]bool) error {
	if err := auth.AuthorizeFor(ctx, actor, policies.EditProfile(role)); err != nil {
		return err
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		changes := map[string]any{}
		for _, perm := range models.Permissions {
			n, err := model.Query[models.RolePermission]().
				WhereEq("workspace_id", actor.WorkspaceID).WhereEq("role", role).WhereEq("permission", perm).
				WhereNe("allowed", allowed[perm]).
				Update(ctx, db.Values{"allowed": allowed[perm]})
			if err != nil {
				return err
			}
			if n > 0 {
				changes[string(perm)] = allowed[perm]
			}
		}
		if len(changes) == 0 {
			return nil
		}

		return Audit(ctx, actor, "profile.updated", "role", 0, map[string]any{"role": role, "changes": changes})
	})
}
