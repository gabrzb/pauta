// Package access holds roles, the workspace's permission profiles, the actor
// and the audit log.
package access

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// EffectiveRole is the broadest of the member's own role and the profiles of
// their groups.
func EffectiveRole(ctx context.Context, member *models.WorkspaceMember) (models.Role, error) {
	// shortcut: groups arrive in Task 10; until then the member's own role is the whole answer.
	return member.Role, nil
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
