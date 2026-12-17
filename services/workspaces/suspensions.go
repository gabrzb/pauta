package workspaces

import (
	"context"
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/policies"
	"app/services/access"
)

// ErrSuspended refuses an invite to a workspace nobody can enter.
var ErrSuspended = errors.New("Este workspace está suspenso. Reative-o antes de convidar.")

// Suspend keeps everyone out of workspace id and deletes nothing.
func Suspend(ctx context.Context, user *models.User, id int64) (*models.Workspace, error) {
	return setSuspended(ctx, user, id, true)
}

// Reactivate lets everyone back into workspace id, as they were.
func Reactivate(ctx context.Context, user *models.User, id int64) (*models.Workspace, error) {
	return setSuspended(ctx, user, id, false)
}

func setSuspended(ctx context.Context, user *models.User, id int64, suspended bool) (*models.Workspace, error) {
	if err := auth.AuthorizeFor(ctx, user, policies.ManageWorkspaces()); err != nil {
		return nil, err
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (*models.Workspace, error) {
		ws, err := model.Query[models.Workspace]().LockForUpdate().Find(ctx, id)
		if err != nil {
			return nil, err
		}
		if (ws.SuspendedAt != nil) == suspended {
			return &ws, nil
		}
		action, values := "workspace.reactivated", db.Values{"suspended_at": nil}
		if suspended {
			action, values = "workspace.suspended", db.Values{"suspended_at": date.Now(ctx)}
		}
		if err := model.Update(ctx, &ws, values); err != nil {
			return nil, err
		}

		return &ws, access.Audit(ctx, &models.Actor{UserID: user.ID, WorkspaceID: ws.ID}, action, "workspace", ws.ID, nil)
	})
}

// SuspendedFor lists the workspaces userID could enter if they weren't suspended.
func SuspendedFor(ctx context.Context, userID int64) ([]models.Workspace, error) {
	return model.Query[models.Workspace]().
		WhereNotNull("suspended_at").
		WhereIn("id", db.Table("workspace_members").Select("workspace_id").WhereEq("user_id", userID).
			WhereNull("removed_at").WhereEq("access_state", models.AccessActive)).
		OrderBy("name").
		Get(ctx)
}
