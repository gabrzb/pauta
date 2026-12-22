// Package workspaces holds workspaces, their members and invites.
package workspaces

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"app/models"
	"app/services/access"
)

// GeneralChannel is the channel every workspace starts with and everyone joins.
const GeneralChannel = "geral"

// defaultProfiles are the prototype's starting permissions; owner and admin
// may do everything and have no row.
var defaultProfiles = map[models.Role][]models.Permission{
	models.RoleMember:       models.Permissions,
	models.RoleGuest:        {models.PermAttachments, models.PermReact, models.PermEditOwn, models.PermDMAny},
	models.RoleMessagesOnly: {models.PermAttachments, models.PermReact},
}

// freeMailDomains are shared by strangers, so they never make anyone a member.
var freeMailDomains = []string{
	"gmail.com", "googlemail.com", "outlook.com", "hotmail.com", "live.com", "yahoo.com",
	"yahoo.com.br", "icloud.com", "uol.com.br", "bol.com.br", "terra.com.br", "proton.me",
}

// Open makes an empty workspace: its profiles and its #geral, with nobody in
// it. People with an e-mail at domain join as members.
func Open(ctx context.Context, creator *models.User, name, domain string) (*models.Workspace, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (*models.Workspace, error) {
		slug, err := uniqueSlug(ctx, name)
		if err != nil {
			return nil, err
		}
		ws := models.Workspace{Slug: slug, Name: name, Domain: domain, CreatedBy: creator.ID}
		if err := model.Create(ctx, &ws); err != nil {
			return nil, err
		}
		if err := seedProfiles(ctx, ws.ID); err != nil {
			return nil, err
		}

		return &ws, model.Create(ctx, &models.Conversation{
			WorkspaceID: ws.ID, Kind: models.KindChannel, Name: new(GeneralChannel), CreatedBy: creator.ID,
		})
	})
}

// Create opens a workspace and invites adminEmail to run it. The creator
// doesn't join.
func Create(ctx context.Context, creator *models.User, name, adminEmail string) (*models.Workspace, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (*models.Workspace, error) {
		ws, err := Open(ctx, creator, name, MemberDomain(adminEmail))
		if err != nil {
			return nil, err
		}

		if err := access.Audit(ctx, &models.Actor{UserID: creator.ID, WorkspaceID: ws.ID}, "workspace.created", "workspace", ws.ID, nil); err != nil {
			return nil, err
		}

		return ws, InviteAdmin(ctx, ws, creator, adminEmail)
	})
}

// ForUser lists the workspaces userID can enter, oldest membership first.
func ForUser(ctx context.Context, userID int64) ([]models.Workspace, error) {
	return model.Query[models.Workspace]().
		Join("workspace_members", "workspace_members.workspace_id", "=", "id").
		WhereEq("workspace_members.user_id", userID).
		WhereNull("workspace_members.removed_at").
		WhereEq("workspace_members.access_state", models.AccessActive).
		WhereNull("workspaces.suspended_at").
		OrderBy("workspace_members.id").
		Get(ctx)
}

// InCommon lists the slugs of the workspaces that everyone in conversation
// convID may enter, oldest first.
func InCommon(ctx context.Context, convID int64) ([]string, error) {
	seats := db.Table("conversation_members").Select("user_id").WhereEq("conversation_id", convID)
	people, err := seats.Count(ctx)
	if err != nil {
		return nil, err
	}

	return models.AdmittedMembers().Join("workspaces", "workspaces.id", "=", "workspace_members.workspace_id").
		WhereIn("workspace_members.user_id", seats).
		GroupBy("workspaces.id", "workspaces.slug").HavingRaw("count(*) = ?", people).
		OrderBy("workspaces.id").Pluck[string](ctx, "workspaces.slug")
}

// Employee reports whether userID came in as an employee (Só mensagens) of
// some workspace, even one that has since blocked or removed them.
func Employee(ctx context.Context, userID int64) (bool, error) {
	return model.Query[models.WorkspaceMember]().WhereEq("user_id", userID).WhereEq("role", models.RoleMessagesOnly).Exists(ctx)
}

// Membership finds the workspace slug names, and userID's membership in it.
// It fails with a not-found error when either is missing, the workspace is suspended, or the member is
// removed, blocked or hasn't redeemed their access code yet, so a stranger can't tell a workspace exists.
func Membership(ctx context.Context, slug string, userID int64) (*models.Workspace, *models.WorkspaceMember, error) {
	ws, err := model.Query[models.Workspace]().WhereEq("slug", slug).First(ctx)
	if err != nil {
		return nil, nil, err
	}
	member, err := models.AdmittedMembers().WhereEq("workspace_id", ws.ID).WhereEq("user_id", userID).First(ctx)
	if err != nil {
		return nil, nil, err
	}

	return &ws, &member, nil
}

// GeneralPath is where someone lands on creating or joining ws: its #geral.
func GeneralPath(ctx context.Context, ws *models.Workspace) (string, error) {
	id, err := GeneralChannelID(ctx, ws.ID)

	return fmt.Sprintf("/w/%s/c/%d", ws.Slug, id), err
}

// GeneralChannelID returns the ID of the workspace's #geral.
func GeneralChannelID(ctx context.Context, workspaceID int64) (int64, error) {
	conv, err := model.Query[models.Conversation]().WhereEq("workspace_id", workspaceID).WhereEq("name", GeneralChannel).First(ctx)
	if err != nil {
		return 0, err
	}

	return conv.ID, nil
}

// Slug is the workspace address a name gives: "Atlas Logística" is
// "atlas-logistica".
func Slug(name string) string {
	return str.Slug(str.ASCII(name))
}

func uniqueSlug(ctx context.Context, name string) (string, error) {
	base := Slug(name)
	if base == "" {
		base = "workspace"
	}
	for n := 1; ; n++ {
		slug := base
		if n > 1 {
			slug = fmt.Sprintf("%s-%d", base, n)
		}
		taken, err := model.Query[models.Workspace]().WhereEq("slug", slug).Exists(ctx)
		if err != nil || !taken {
			return slug, err
		}
	}
}

// MemberDomain is the domain whose people are members of a workspace run by
// email: none for a free mail provider.
func MemberDomain(email string) string {
	_, domain, _ := strings.Cut(strings.ToLower(strings.TrimSpace(email)), "@")
	if slices.Contains(freeMailDomains, domain) {
		return ""
	}

	return domain
}

func seedProfiles(ctx context.Context, workspaceID int64) error {
	var rows []models.RolePermission
	for role, allowed := range defaultProfiles {
		for _, perm := range models.Permissions {
			rows = append(rows, models.RolePermission{WorkspaceID: workspaceID, Role: role, Permission: perm, Allowed: slices.Contains(allowed, perm)})
		}
	}

	return model.InsertMany(ctx, rows)
}

// Touch records that member is using the workspace now, at most once a minute.
func Touch(ctx context.Context, member *models.WorkspaceMember) error {
	now := date.Now(ctx)
	if member.LastSeenAt != nil && now.Sub(*member.LastSeenAt) < time.Minute {
		return nil
	}

	return model.Update(ctx, member, db.Values{"last_seen_at": now})
}

// CodePreview is what the AT-XXXXX login shows before "Entrar": where the code leads.
type CodePreview struct {
	Workspace string `json:"workspace"`
	Initials  string `json:"initials"`
	Group     string `json:"group"`
}

// PreviewCode describes the workspace and first group of the code's member.
func PreviewCode(ctx context.Context, code *models.AccessCode) (CodePreview, error) {
	ws, err := model.Query[models.Workspace]().Find(ctx, code.WorkspaceID)
	if err != nil {
		return CodePreview{}, err
	}
	group, err := db.Table("groups").Join("group_members", "group_members.group_id", "=", "groups.id").
		WhereEq("groups.workspace_id", ws.ID).WhereEq("group_members.user_id", code.UserID).
		OrderBy("groups.name").Value[string](ctx, "groups.name")
	if err != nil && !db.IsNotFound(err) {
		return CodePreview{}, err
	}

	return CodePreview{Workspace: ws.Name, Initials: ws.Initials(), Group: group}, nil
}
