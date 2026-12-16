// Package access holds roles, the workspace's permission profiles, the actor
// and the audit log.
package access

import (
	"context"
	"strings"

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

// AdministersElsewhere refuses to make people admins of a workspace: each of
// Names already administers another one.
type AdministersElsewhere struct {
	Names []string
}

func (e *AdministersElsewhere) Error() string {
	if len(e.Names) == 1 {
		return e.Names[0] + " já administra outro workspace."
	}

	return "Já administram outro workspace: " + strings.Join(e.Names, ", ") + "."
}

// Administrators queries the memberships that run their workspace: owners,
// admins, and whoever a group gives the admin profile. A removed member runs
// nothing, even while their groups still list them.
func Administrators() *db.Query {
	return db.Table("workspace_members").
		WhereNull("workspace_members.removed_at").
		WhereRaw(`workspace_members.role in (?) or exists (
			select 1 from groups join group_members on group_members.group_id = groups.id
			where groups.workspace_id = workspace_members.workspace_id
				and group_members.user_id = workspace_members.user_id and groups.profile = ?)`,
			db.In([]models.Role{models.RoleOwner, models.RoleAdmin}), models.RoleAdmin)
}

// MayAdminister fails with AdministersElsewhere when any of userIDs runs a
// workspace other than workspaceID: a person administers one at most. Call it
// in the transaction that makes them an admin: the lock on their accounts
// makes promotions in two workspaces take turns.
func MayAdminister(ctx context.Context, workspaceID int64, userIDs []int64) error {
	if _, err := model.Query[models.User]().WhereIn("id", userIDs).OrderBy("id").LockForUpdate().Get(ctx); err != nil {
		return err
	}
	names, err := Administrators().
		Join("users", "users.id", "=", "workspace_members.user_id").
		WhereNe("workspace_members.workspace_id", workspaceID).WhereIn("users.id", userIDs).
		GroupBy("users.id", "users.name").OrderBy("users.name").
		Pluck[string](ctx, "users.name")
	if err != nil {
		return err
	}
	if len(names) > 0 {
		return &AdministersElsewhere{Names: names}
	}

	return nil
}

// CheckReturn applies MayAdminister to a member who just came in or back, if
// their role, or the groups they were in before, make them an admin.
func CheckReturn(ctx context.Context, member *models.WorkspaceMember) error {
	role, err := EffectiveRole(ctx, member)
	if err != nil || !role.Administers() {
		return err
	}

	return MayAdminister(ctx, member.WorkspaceID, []int64{member.UserID})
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
