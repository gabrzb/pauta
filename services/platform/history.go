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

type ActionType struct {
	Value    string `json:"value"`
	Label    string `json:"label"`
	describe func(action) string
}

// ActionTypes is all the history knows about each action given to access.Audit.
var ActionTypes = []ActionType{
	{"workspace.created", "Workspace criado", says("Criou o workspace")},
	{"workspace.suspended", "Workspace suspenso", says("Suspendeu o workspace")},
	{"workspace.reactivated", "Workspace reativado", says("Reativou o workspace")},
	{"admin.invited", "Administrador convidado", func(a action) string { return "Convidou " + a.data("email") + " para administrar" }},
	{"admin.invite_canceled", "Convite cancelado", func(a action) string { return "Cancelou o convite de " + a.data("email") }},
	{"role.changed", "Perfil de pessoa alterado", func(a action) string {
		return fmt.Sprintf("Mudou o perfil de %s: de %s para %s", a.who(), a.role("from"), a.role("to"))
	}},
	{"member.removed", "Pessoa removida", func(a action) string { return "Removeu " + a.who() }},
	{"member.blocked", "Pessoa bloqueada", func(a action) string { return "Bloqueou " + a.who() }},
	{"member.unblocked", "Pessoa desbloqueada", func(a action) string { return "Desbloqueou " + a.who() }},
	{"employees.added", "Funcionários cadastrados", action.describeEmployees},
	{"access_code.issued", "Código de acesso gerado", func(a action) string { return "Gerou um código de acesso para " + a.who() }},
	{"group.created", "Grupo criado", func(a action) string { return "Criou o grupo @" + a.data("handle") }},
	{"group.deleted", "Grupo excluído", func(a action) string { return "Excluiu o grupo @" + a.data("handle") }},
	{"profile.updated", "Permissões alteradas", func(a action) string { return "Alterou as permissões do perfil " + a.role("role") }},
	{"settings.updated", "Configuração alterada", action.describeSettings},
	{"logo.updated", "Logo trocado", says("Trocou o logo")},
	{"logo.removed", "Logo removido", says("Removeu o logo")},
	{"mail.updated", "Servidor de e-mail alterado", func(a action) string { return "Mudou o servidor de e-mail para " + a.data("host") }},
	{"mail.reset", "Servidor de e-mail removido", says("Voltou ao servidor de e-mail da instalação")},
	{"superadmin.granted", "Superadmin concedido", func(a action) string { return "Tornou " + a.data("email") + " superadmin" }},
	{"superadmin.revoked", "Superadmin retirado", func(a action) string { return "Retirou o acesso de superadmin de " + a.data("email") }},
	{"setup.finished", "Instalação concluída", says("Concluiu a instalação")},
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

	return list.Map(action.line), nil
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
	for _, t := range ActionTypes {
		if t.Value == a.Action {
			return t.describe(a)
		}
	}

	return a.Action
}

func (a action) data(key string) string { return fmt.Sprint(a.Data.V[key]) }

func (a action) role(key string) string { return models.Role(a.data(key)).Label() }

func (a action) who() string {
	if a.Target == nil {
		return "uma pessoa"
	}

	return *a.Target
}

func says(text string) func(action) string {
	return func(action) string { return text }
}

func (a action) describeEmployees() string {
	if a.data("count") == "1" {
		return "Cadastrou 1 funcionário"
	}
	return "Cadastrou " + a.data("count") + " funcionários"
}

func (a action) describeSettings() string {
	changes := a.Data.V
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

type WorkspaceOption struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func HistoryWorkspaces(ctx context.Context) ([]WorkspaceOption, error) {
	return db.Table("workspaces").Select("id", "name").OrderBy("name").OrderBy("id").Get[WorkspaceOption](ctx)
}
