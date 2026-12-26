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

	"app/lang"
	"app/models"
	"app/services/access"
)

var defaultProfiles = map[models.Role][]models.Permission{
	models.RoleMember:       models.Permissions,
	models.RoleGuest:        {models.PermAttachments, models.PermReact, models.PermEditOwn, models.PermDMAny},
	models.RoleMessagesOnly: {models.PermAttachments, models.PermReact},
}

var freeMailDomains = []string{
	"gmail.com", "googlemail.com", "outlook.com", "hotmail.com", "live.com", "yahoo.com",
	"yahoo.com.br", "icloud.com", "uol.com.br", "bol.com.br", "terra.com.br", "proton.me",
}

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
			WorkspaceID: ws.ID, Kind: models.KindChannel, Name: new(lang.In(lang.General(ctx), "general")), CreatedBy: creator.ID,
		})
	})
}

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

func Employee(ctx context.Context, userID int64) (bool, error) {
	return model.Query[models.WorkspaceMember]().WhereEq("user_id", userID).WhereEq("role", models.RoleMessagesOnly).Exists(ctx)
}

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

// GeneralPath leads to the workspace itself when it has no open public channel.
func GeneralPath(ctx context.Context, ws *models.Workspace) (string, error) {
	conv, err := general(ctx, ws.ID)
	if db.IsNotFound(err) || err == nil && conv.ArchivedAt != nil {
		return "/w/" + ws.Slug, nil
	}

	return fmt.Sprintf("/w/%s/c/%d", ws.Slug, conv.ID), err
}

func GeneralChannelID(ctx context.Context, workspaceID int64) (int64, error) {
	conv, err := general(ctx, workspaceID)

	return conv.ID, err
}

// general is the first public channel: people may rename or archive #geral.
func general(ctx context.Context, workspaceID int64) (models.Conversation, error) {
	return model.Query[models.Conversation]().WhereEq("workspace_id", workspaceID).
		WhereEq("kind", models.KindChannel).WhereEq("private", false).
		OrderByRaw("archived_at is not null").OrderBy("id").First(ctx)
}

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

func Touch(ctx context.Context, member *models.WorkspaceMember) error {
	now := date.Now(ctx)
	if member.LastSeenAt != nil && now.Sub(*member.LastSeenAt) < time.Minute {
		return nil
	}

	return model.Update(ctx, member, db.Values{"last_seen_at": now})
}

type CodePreview struct {
	Workspace string `json:"workspace"`
	Initials  string `json:"initials"`
	Group     string `json:"group"`
}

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
