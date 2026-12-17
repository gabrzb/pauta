package platform

import (
	"context"
	"fmt"
	"iter"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/pagination"

	"app/models"
	"app/policies"
)

// ActionType is a kind of action the history can be narrowed to.
type ActionType struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// ActionTypes are the actions the history knows, in the order its filter shows them.
var ActionTypes = []ActionType{
	{"workspace.created", "Workspace criado"},
	{"workspace.suspended", "Workspace suspenso"},
	{"workspace.reactivated", "Workspace reativado"},
	{"admin.invited", "Administrador convidado"},
	{"admin.invite_canceled", "Convite cancelado"},
	{"role.changed", "Perfil de pessoa alterado"},
	{"member.removed", "Pessoa removida"},
	{"member.blocked", "Pessoa bloqueada"},
	{"member.unblocked", "Pessoa desbloqueada"},
	{"employees.added", "Funcionários cadastrados"},
	{"access_code.issued", "Código de acesso gerado"},
	{"group.created", "Grupo criado"},
	{"group.deleted", "Grupo excluído"},
	{"profile.updated", "Permissões alteradas"},
	{"settings.updated", "Configuração alterada"},
	{"logo.updated", "Logo trocado"},
	{"logo.removed", "Logo removido"},
	{"mail.updated", "Servidor de e-mail alterado"},
	{"mail.reset", "Servidor de e-mail removido"},
	{"superadmin.granted", "Superadmin concedido"},
	{"superadmin.revoked", "Superadmin retirado"},
}

// HistoryFilters narrow the history; a zero field doesn't. Q is part of the
// name of who acted or was acted on, or of an e-mail.
type HistoryFilters struct {
	Q         string
	Workspace int64
	Action    string
	// Since and Until bound the time: from Since on, and before Until.
	Since, Until time.Time
}

// Line is an action as the history tells it.
type Line struct {
	ID         int64     `json:"id"`
	CreatedAt  time.Time `json:"created_at"`
	Actor      string    `json:"actor"`
	Superadmin bool      `json:"superadmin"`
	// Description says what was done, as in "Bloqueou Diego Ramos".
	Description string `json:"description"`
	// Workspace is empty for an action on the platform itself.
	Workspace string `json:"workspace"`
}

// History lists a page of the administrative actions that match filters,
// newest first.
func History(ctx context.Context, user *models.User, filters HistoryFilters, page pagination.Page) (*pagination.Paginator[Line], error) {
	if err := auth.AuthorizeFor(ctx, user, policies.ManageWorkspaces()); err != nil {
		return nil, err
	}
	list, err := history(filters).Paginate[action](ctx, page)
	if err != nil {
		return nil, err
	}

	return list.Map(action.line), nil
}

// AllHistory is History without pages, read as it is ranged over.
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
			if !yield(a.line(), nil) {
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

// action is a row of the audit log with the names it points at. Actor is nil
// for a command on the server, or once their account is gone, and Target
// unless the action was on a member.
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

func (a action) line() Line {
	line := Line{ID: a.ID, CreatedAt: a.CreatedAt, Description: a.describe()}
	switch {
	case a.Actor != nil:
		line.Actor = *a.Actor
	case a.Data.V["server"] == true:
		line.Actor = "Pelo servidor"
	default:
		line.Actor = "Conta excluída"
	}
	if a.Superadmin != nil {
		line.Superadmin = *a.Superadmin
	}
	if a.Workspace != nil {
		line.Workspace = *a.Workspace
	}

	return line
}

func (a action) describe() string {
	who := "uma pessoa"
	if a.Target != nil {
		who = *a.Target
	}
	data := func(key string) string { return fmt.Sprint(a.Data.V[key]) }
	role := func(key string) string { return models.Role(data(key)).Label() }

	switch a.Action {
	case "workspace.created":
		return "Criou o workspace"
	case "workspace.suspended":
		return "Suspendeu o workspace"
	case "workspace.reactivated":
		return "Reativou o workspace"
	case "admin.invited":
		return "Convidou " + data("email") + " para administrar"
	case "admin.invite_canceled":
		return "Cancelou o convite de " + data("email")
	case "role.changed":
		return fmt.Sprintf("Mudou o perfil de %s: de %s para %s", who, role("from"), role("to"))
	case "member.removed":
		return "Removeu " + who
	case "member.blocked":
		return "Bloqueou " + who
	case "member.unblocked":
		return "Desbloqueou " + who
	case "employees.added":
		if data("count") == "1" {
			return "Cadastrou 1 funcionário"
		}
		return "Cadastrou " + data("count") + " funcionários"
	case "access_code.issued":
		return "Gerou um código de acesso para " + who
	case "group.created":
		return "Criou o grupo @" + data("handle")
	case "group.deleted":
		return "Excluiu o grupo @" + data("handle")
	case "profile.updated":
		return "Alterou as permissões do perfil " + role("role")
	case "settings.updated":
		return describeSettings(a.Data.V)
	case "logo.updated":
		return "Trocou o logo"
	case "logo.removed":
		return "Removeu o logo"
	case "mail.updated":
		return "Mudou o servidor de e-mail para " + data("host")
	case "mail.reset":
		return "Voltou ao servidor de e-mail da instalação"
	case "superadmin.granted":
		return "Tornou " + data("email") + " superadmin"
	case "superadmin.revoked":
		return "Retirou o acesso de superadmin de " + data("email")
	}

	return a.Action
}

// describeSettings tells each setting that changed and its new value.
func describeSettings(changes map[string]any) string {
	var told []string
	for _, s := range []struct{ column, format string }{
		{"name", "nome da plataforma: %v"},
		{"max_file_mb", "tamanho por arquivo: %v MB"},
		{"invite_days", "validade dos convites: %v dias"},
		{"code_days", "validade dos códigos: %v dias"},
		{"storage_gb", "espaço por workspace: %v GB"},
	} {
		value, changed := changes[s.column]
		switch {
		case changed && value == nil:
			told = append(told, "espaço por workspace: sem limite")
		case changed:
			told = append(told, fmt.Sprintf(s.format, value))
		}
	}
	if inviteOnly, changed := changes["invite_only"]; changed {
		who := "aberto a qualquer pessoa"
		if inviteOnly == true {
			who = "só por convite"
		}
		told = append(told, "cadastro: "+who)
	}

	return "Alterou " + strings.Join(told, "; ")
}
