package access

import (
	"context"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/lang"
	"app/models"
	"app/policies"
)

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

type AdministersElsewhere struct {
	Names []string
}

func (e *AdministersElsewhere) Error() string {
	return "access: already administer another workspace: " + strings.Join(e.Names, ", ")
}

func (e *AdministersElsewhere) Text(ctx context.Context) string {
	if len(e.Names) == 1 {
		return lang.T(ctx, "%s already administers another workspace.", e.Names[0])
	}

	return lang.T(ctx, "Already administer another workspace: %s.", strings.Join(e.Names, ", "))
}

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

func Audit(ctx context.Context, actor *models.Actor, action, targetType string, targetID int64, data map[string]any) error {
	if data == nil {
		data = map[string]any{}
	}

	var workspaceID, actorID *int64
	if actor.WorkspaceID != 0 {
		workspaceID = &actor.WorkspaceID
	}
	if actor.UserID != 0 {
		actorID = &actor.UserID
	} else {
		data["server"] = true
	}

	return model.Create(ctx, &models.AuditLog{
		WorkspaceID: workspaceID,
		ActorID:     actorID,
		Action:      action,
		TargetType:  targetType,
		TargetID:    targetID,
		Data:        db.JSON[map[string]any]{V: data},
		CreatedAt:   date.Now(ctx),
	})
}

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

func SaveProfile(ctx context.Context, actor *models.Actor, role models.Role, allowed map[models.Permission]bool) error {
	if err := auth.AuthorizeFor(ctx, actor, policies.EditProfile(role)); err != nil {
		return err
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		rows, err := model.Query[models.RolePermission]().WhereEq("workspace_id", actor.WorkspaceID).WhereEq("role", role).
			LockForUpdate().Get(ctx)
		if err != nil {
			return err
		}
		before := map[models.Permission]bool{}
		for _, row := range rows {
			before[row.Permission] = row.Allowed
		}
		changes := map[string]any{}
		var changed []db.Values
		for _, perm := range models.Permissions {
			if before[perm] != allowed[perm] {
				changes[string(perm)] = allowed[perm]
				changed = append(changed, db.Values{"workspace_id": actor.WorkspaceID, "role": role, "permission": perm, "allowed": allowed[perm]})
			}
		}
		if len(changes) == 0 {
			return nil
		}
		_, err = db.Table("role_permissions").Upsert(ctx, changed, []string{"workspace_id", "role", "permission"}, []string{"allowed"})
		if err != nil {
			return err
		}

		return Audit(ctx, actor, "profile.updated", "role", 0, map[string]any{"role": role, "changes": changes})
	})
}
