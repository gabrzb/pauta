// Package platform holds what a superadmin sets for every workspace, and the
// record of administrative actions.
package platform

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/pagination"

	"app/models"
	"app/policies"
)

// Settings returns the platform's settings.
func Settings(ctx context.Context) (*models.Settings, error) {
	settings, err := model.Query[models.Settings]().First(ctx)

	return &settings, err
}

// Action is a line of the history: who did what, where and to whom. Actor is
// nil once their account is gone, Workspace for an action on the platform
// itself, and Target unless it was done to a member.
type Action struct {
	ID        int64                   `json:"id"`
	Action    string                  `json:"action"`
	Actor     *string                 `json:"actor"`
	Workspace *string                 `json:"workspace"`
	Target    *string                 `json:"target"`
	Data      db.JSON[map[string]any] `json:"data"`
	CreatedAt time.Time               `json:"created_at"`
}

// History lists the administrative actions, newest first, of every workspace
// or only of workspaceID when it isn't 0.
func History(ctx context.Context, user *models.User, workspaceID int64, page pagination.Page) (*pagination.SimplePaginator[Action], error) {
	if err := auth.AuthorizeFor(ctx, user, policies.ManageWorkspaces()); err != nil {
		return nil, err
	}
	query := db.Table("audit_log").
		LeftJoin("users as actors", "actors.id", "=", "audit_log.actor_id").
		LeftJoin("workspaces", "workspaces.id", "=", "audit_log.workspace_id").
		LeftJoinOn("workspace_members as members", func(q *db.Query) *db.Query {
			return q.WhereColumn("members.id", "=", "audit_log.target_id").WhereEq("audit_log.target_type", "workspace_member")
		}).
		LeftJoin("users as targets", "targets.id", "=", "members.user_id").
		Select("audit_log.id", "audit_log.action", "actors.name as actor", "workspaces.name as workspace",
			"targets.name as target", "audit_log.data", "audit_log.created_at").
		OrderByDesc("audit_log.id")
	if workspaceID != 0 {
		query = query.WhereEq("audit_log.workspace_id", workspaceID)
	}

	return query.SimplePaginate[Action](ctx, page)
}
