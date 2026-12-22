package workspaces

import (
	"context"
	"slices"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/pagination"

	"app/models"
	"app/policies"
	"app/services/access"
)

type Row struct {
	ID            int64     `json:"id"`
	Name          string    `json:"name"`
	Suspended     bool      `json:"suspended"`
	CreatedAt     time.Time `json:"created_at"`
	Admins        []string  `json:"admins"`
	PendingAdmins []string  `json:"pending_admins"`
}

type Status string

const (
	StatusActive    Status = "ativos"
	StatusSuspended Status = "suspensos"
	StatusNoAdmin   Status = "sem-admin"
	StatusInvited   Status = "convite"
)

type OverviewFilters struct {
	Q      string `json:"q"`
	Status Status `json:"status"`
}

func Overview(ctx context.Context, user *models.User, filters OverviewFilters, page pagination.Page) (*pagination.Paginator[Row], error) {
	if err := auth.AuthorizeFor(ctx, user, policies.ManageWorkspaces()); err != nil {
		return nil, err
	}
	list, err := matching(ctx, filters).Paginate(ctx, page)
	if err != nil {
		return nil, err
	}
	rows, err := overviewRows(ctx, list.Items())
	if err != nil {
		return nil, err
	}

	return list.Map(func(ws models.Workspace) Row { return rows[ws.ID] }), nil
}

func AllOverview(ctx context.Context, user *models.User, filters OverviewFilters) ([]Row, error) {
	if err := auth.AuthorizeFor(ctx, user, policies.ManageWorkspaces()); err != nil {
		return nil, err
	}
	list, err := matching(ctx, filters).Get(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := overviewRows(ctx, list)
	if err != nil {
		return nil, err
	}
	all := make([]Row, len(list))
	for i, ws := range list {
		all[i] = rows[ws.ID]
	}

	return all, nil
}

func matching(ctx context.Context, filters OverviewFilters) *model.Builder[models.Workspace] {
	admins := access.Administrators().Select("workspace_members.workspace_id")
	pending := pendingAdminInvites(ctx).Select("workspace_id")

	query := model.Query[models.Workspace]().OrderBy("name").OrderBy("id")
	switch filters.Status {
	case StatusActive:
		query = query.WhereNull("suspended_at")
	case StatusSuspended:
		query = query.WhereNotNull("suspended_at")
	case StatusNoAdmin:
		query = query.WhereNotIn("id", admins)
	case StatusInvited:
		query = query.WhereIn("id", pending)
	}
	if filters.Q != "" {
		found := db.Table("workspaces").Select("id").
			WhereRaw("strpos(lower(name), lower(?)) > 0", filters.Q).
			Union(admins.Join("users", "users.id", "=", "workspace_members.user_id").
				WhereRaw("strpos(lower(users.name), lower(?)) > 0", filters.Q)).
			Union(pending.WhereRaw("strpos(lower(email), lower(?)) > 0", filters.Q))
		query = query.WhereIn("id", found)
	}

	return query
}

func overviewRows(ctx context.Context, list []models.Workspace) (map[int64]Row, error) {
	ids := make([]int64, len(list))
	for i, ws := range list {
		ids[i] = ws.ID
	}
	type administrator struct {
		WorkspaceID int64
		Name        string
	}
	people, err := access.Administrators().Join("users", "users.id", "=", "workspace_members.user_id").
		WhereIn("workspace_members.workspace_id", ids).
		Select("workspace_members.workspace_id", "users.name").OrderBy("users.name").
		Get[administrator](ctx)
	if err != nil {
		return nil, err
	}
	invites, err := pendingAdminInvites(ctx).WhereIn("workspace_id", ids).OrderBy("email").Get[models.Invite](ctx)
	if err != nil {
		return nil, err
	}

	admins := map[int64][]string{}
	for _, p := range people {
		admins[p.WorkspaceID] = append(admins[p.WorkspaceID], p.Name)
	}
	pending := map[int64][]string{}
	for _, invite := range invites {
		if !slices.Contains(pending[invite.WorkspaceID], *invite.Email) {
			pending[invite.WorkspaceID] = append(pending[invite.WorkspaceID], *invite.Email)
		}
	}
	rows := make(map[int64]Row, len(list))
	for _, ws := range list {
		rows[ws.ID] = Row{
			ID: ws.ID, Name: ws.Name, Suspended: ws.SuspendedAt != nil, CreatedAt: ws.CreatedAt,
			Admins: append([]string{}, admins[ws.ID]...), PendingAdmins: append([]string{}, pending[ws.ID]...),
		}
	}

	return rows, nil
}

func pendingAdminInvites(ctx context.Context) *db.Query {
	return db.Table("invites").WhereEq("role", models.RoleAdmin).WhereNull("accepted_at").
		WhereGt("expires_at", date.Now(ctx))
}
