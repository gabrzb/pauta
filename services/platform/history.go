package platform

import (
	"context"
	"fmt"
	"iter"
	"slices"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/pagination"

	"app/lang"
	"app/models"
	"app/policies"
)

type ActionType struct {
	Value    string `json:"value"`
	Label    string `json:"label"`
	describe func(context.Context, action) string
}

// actionTypes is all the history knows about each action given to access.Audit.
var actionTypes = []ActionType{
	{"workspace.created", "Workspace created", says("Created the workspace")},
	{"workspace.suspended", "Workspace suspended", says("Suspended the workspace")},
	{"workspace.reactivated", "Workspace reactivated", says("Reactivated the workspace")},
	{"admin.invited", "Administrator invited", says("Invited %s to administer", data("email"))},
	{"admin.invite_canceled", "Invite canceled", says("Canceled the invite to %s", data("email"))},
	{"role.changed", "Person's role changed", says("Changed %s's role from %s to %s", action.who, role("from"), role("to"))},
	{"admin_group.joined", "Administrator through a group", says("Made %s an administrator through the group @%s", action.who, data("handle"))},
	{"admin_group.left", "No longer administrator through a group", says("Took %s out of the administrators' group @%s", action.who, data("handle"))},
	{"password_link.sent", "Password link sent", says("Sent %s a link to create a new password", action.who)},
	{"member.removed", "Person removed", says("Removed %s", action.who)},
	{"member.blocked", "Person blocked", says("Blocked %s", action.who)},
	{"member.unblocked", "Person unblocked", says("Unblocked %s", action.who)},
	{"employees.added", "Employees added", describeEmployees},
	{"access_code.issued", "Access code issued", says("Issued an access code for %s", action.who)},
	{"group.created", "Group created", says("Created the group @%s", data("handle"))},
	{"group.deleted", "Group deleted", says("Deleted the group @%s", data("handle"))},
	{"profile.updated", "Permissions changed", says("Changed the permissions of the %s profile", role("role"))},
	{"settings.updated", "Settings changed", describeSettings},
	{"logo.updated", "Logo changed", says("Changed the logo")},
	{"logo.removed", "Logo removed", says("Removed the logo")},
	{"mail.updated", "Mail server changed", says("Changed the mail server to %s", data("host"))},
	{"mail.reset", "Mail server removed", says("Went back to the installation's mail server")},
	{"superadmin.granted", "Superadmin granted", says("Made %s a superadmin", data("email"))},
	{"superadmin.revoked", "Superadmin revoked", says("Revoked superadmin access from %s", data("email"))},
	{"setup.finished", "Installation finished", says("Finished the installation")},
}

func ActionTypes(ctx context.Context) []ActionType {
	types := slices.Clone(actionTypes)
	for i := range types {
		types[i].Label = lang.T(ctx, types[i].Label)
	}

	return types
}

type HistoryFilters struct {
	Q            string
	Workspace    int64
	Action       string
	Since, Until time.Time
}

type Line struct {
	ID          int64     `json:"id"`
	CreatedAt   time.Time `json:"created_at"`
	Actor       string    `json:"actor"`
	Superadmin  bool      `json:"superadmin"`
	Description string    `json:"description"`
	Workspace   string    `json:"workspace"`
}

func History(ctx context.Context, user *models.User, filters HistoryFilters, page pagination.Page) (*pagination.Paginator[Line], error) {
	if err := auth.AuthorizeFor(ctx, user, policies.ManageWorkspaces()); err != nil {
		return nil, err
	}
	list, err := history(filters).Paginate[action](ctx, page)
	if err != nil {
		return nil, err
	}

	return list.Map(func(a action) Line { return a.line(ctx) }), nil
}

func AllHistory(ctx context.Context, user *models.User, filters HistoryFilters) (iter.Seq2[Line, error], error) {
	if err := auth.AuthorizeFor(ctx, user, policies.ManageWorkspaces()); err != nil {
		return nil, err
	}

	return func(yield func(Line, error) bool) {
		for a, err := range history(filters).Cursor[action](ctx) {
			if err != nil {
				yield(Line{}, err)
				return
			}
			if !yield(a.line(ctx), nil) {
				return
			}
		}
	}, nil
}

func history(filters HistoryFilters) *db.Query {
	query := db.Table("audit_log").
		LeftJoin("users as actors", "actors.id", "=", "audit_log.actor_id").
		LeftJoin("workspaces", "workspaces.id", "=", "audit_log.workspace_id").
		LeftJoinOn("workspace_members as members", func(q *db.Query) *db.Query {
			return q.WhereColumn("members.id", "=", "audit_log.target_id").WhereEq("audit_log.target_type", "workspace_member")
		}).
		LeftJoin("users as targets", "targets.id", "=", "members.user_id").
		Select("audit_log.id", "audit_log.action", "actors.name as actor", "actors.superadmin", "workspaces.name as workspace",
			"targets.name as target", "audit_log.data", "audit_log.created_at").
		OrderByDesc("audit_log.id")
	if filters.Q != "" {
		query = query.WhereRaw(
			"strpos(lower(concat_ws(chr(10), actors.name, actors.email, targets.name, targets.email, audit_log.data->>'email')), lower(?)) > 0", filters.Q)
	}
	if filters.Workspace != 0 {
		query = query.WhereEq("audit_log.workspace_id", filters.Workspace)
	}
	if filters.Action != "" {
		query = query.WhereEq("audit_log.action", filters.Action)
	}
	if !filters.Since.IsZero() {
		query = query.WhereGe("audit_log.created_at", filters.Since)
	}
	if !filters.Until.IsZero() {
		query = query.WhereLt("audit_log.created_at", filters.Until)
	}

	return query
}

type action struct {
	ID         int64
	Action     string
	Actor      *string
	Superadmin *bool
	Workspace  *string
	Target     *string
	Data       db.JSON[map[string]any]
	CreatedAt  time.Time
}

func (a action) line(ctx context.Context) Line {
	line := Line{ID: a.ID, CreatedAt: a.CreatedAt, Description: a.describe(ctx)}
	switch {
	case a.Actor != nil:
		line.Actor = *a.Actor
	case a.Data.V["server"] == true:
		line.Actor = lang.T(ctx, "By the server")
	default:
		line.Actor = lang.T(ctx, "Deleted account")
	}
	if a.Superadmin != nil {
		line.Superadmin = *a.Superadmin
	}
	if a.Workspace != nil {
		line.Workspace = *a.Workspace
	}

	return line
}

func (a action) describe(ctx context.Context) string {
	for _, t := range actionTypes {
		if t.Value == a.Action {
			return t.describe(ctx, a)
		}
	}

	return a.Action
}

// detail fills in one blank of what an action says.
type detail func(action, context.Context) string

func data(key string) detail {
	return func(a action, _ context.Context) string { return fmt.Sprint(a.Data.V[key]) }
}

func role(key string) detail {
	return func(a action, ctx context.Context) string {
		return lang.T(ctx, models.Role(data(key)(a, ctx)).Label())
	}
}

func (a action) who(ctx context.Context) string {
	if a.Target == nil {
		return lang.T(ctx, "someone")
	}

	return *a.Target
}

func says(text string, details ...detail) func(context.Context, action) string {
	return func(ctx context.Context, a action) string {
		blanks := make([]any, len(details))
		for i, d := range details {
			blanks[i] = d(a, ctx)
		}

		return lang.T(ctx, text, blanks...)
	}
}

func describeEmployees(ctx context.Context, a action) string {
	if count := fmt.Sprint(a.Data.V["count"]); count != "1" {
		return lang.T(ctx, "Added %s employees", count)
	}

	return lang.T(ctx, "Added 1 employee")
}

func describeSettings(ctx context.Context, a action) string {
	changes := a.Data.V
	var told []string
	for _, s := range []struct{ column, format string }{
		{"name", "platform name: %v"},
		{"language", "language: %v"},
		{"max_file_mb", "size per file: %v MB"},
		{"invite_days", "invites valid for: %v days"},
		{"code_days", "codes valid for: %v days"},
		{"storage_gb", "space per workspace: %v GB"},
	} {
		value, changed := changes[s.column]
		switch {
		case changed && value == nil:
			told = append(told, lang.T(ctx, "space per workspace: no limit"))
		case changed:
			told = append(told, lang.T(ctx, s.format, value))
		}
	}
	if inviteOnly, changed := changes["invite_only"]; changed {
		text := "sign-up: open to anyone"
		if inviteOnly == true {
			text = "sign-up: by invite only"
		}
		told = append(told, lang.T(ctx, text))
	}

	return lang.T(ctx, "Changed %s", strings.Join(told, "; "))
}

type WorkspaceOption struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func HistoryWorkspaces(ctx context.Context) ([]WorkspaceOption, error) {
	return db.Table("workspaces").Select("id", "name").OrderBy("name").OrderBy("id").Get[WorkspaceOption](ctx)
}
