package people

import (
	"context"
	"errors"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/broadcast"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/pagination"

	"app/events"
	"app/models"
	"app/policies"
	"app/services/access"
	"app/services/identity"
)

var ErrCannotEnter = errors.New("This person can't enter the workspace yet: they need to use the access code or be unblocked.")

type Member struct {
	ID         int64       `json:"id"`
	UserID     int64       `json:"user_id"`
	Name       string      `json:"name"`
	Email      string      `json:"email"`
	Role       models.Role `json:"role"`
	Title      string      `json:"title"`
	LastSeenAt *time.Time  `json:"last_seen_at"`
}

type ActiveMember struct {
	Member
	Messages int `json:"messages"`
}

type Profile struct {
	Name       string  `json:"name"`
	Email      string  `json:"email"`
	Title      string  `json:"title"`
	Status     string  `json:"status"`
	AvatarPath *string `json:"-"`
	Avatar     string  `json:"avatar"`
}

func List(ctx context.Context, actor *models.Actor) ([]Member, error) {
	if err := auth.AuthorizeFor(ctx, actor, policies.Administer()); err != nil {
		return nil, err
	}

	return members(actor).Get[Member](ctx)
}

type Filters struct {
	Q string `json:"q"`
}

func Members(ctx context.Context, actor *models.Actor, filters Filters, page pagination.Page) (*pagination.Paginator[ActiveMember], error) {
	if err := auth.AuthorizeFor(ctx, actor, policies.Administer()); err != nil {
		return nil, err
	}

	return members(actor).WhereRaw("strpos(lower(users.name || ' ' || users.email), lower(?)) > 0", filters.Q).
		SelectRaw(`(select count(*) from messages join conversations on conversations.id = messages.conversation_id
			where messages.user_id = workspace_members.user_id and messages.deleted_at is null
			and conversations.workspace_id = workspace_members.workspace_id) as messages`).
		Paginate[ActiveMember](ctx, page)
}

func Count(ctx context.Context, actor *models.Actor) (int, error) {
	return models.ActiveMembers().WhereEq("workspace_id", actor.WorkspaceID).Count(ctx)
}

func ByIDs(ctx context.Context, actor *models.Actor, userIDs []int64) ([]Member, error) {
	if err := auth.AuthorizeFor(ctx, actor, policies.Administer()); err != nil {
		return nil, err
	}

	return members(actor).WhereIn("workspace_members.user_id", userIDs).Get[Member](ctx)
}

func Ungrouped(ctx context.Context, actor *models.Actor, page pagination.Page) (*pagination.Paginator[Member], error) {
	if err := auth.AuthorizeFor(ctx, actor, policies.Administer()); err != nil {
		return nil, err
	}
	grouped := db.Table("group_members").Join("groups", "groups.id", "=", "group_members.group_id").
		WhereEq("groups.workspace_id", actor.WorkspaceID).Select("group_members.user_id")

	return members(actor).WhereNe("workspace_members.role", models.RoleOwner).
		WhereNotIn("workspace_members.user_id", grouped).Paginate[Member](ctx, page)
}

func members(actor *models.Actor) *db.Query {
	return db.Table("workspace_members").
		Join("users", "users.id", "=", "workspace_members.user_id").
		WhereEq("workspace_members.workspace_id", actor.WorkspaceID).
		WhereNull("workspace_members.removed_at").
		Select("workspace_members.id", "workspace_members.user_id", "users.name", "users.email",
			"workspace_members.role", "workspace_members.title", "workspace_members.last_seen_at").
		OrderBy("users.name").OrderBy("workspace_members.id")
}

func RoleCounts(ctx context.Context, actor *models.Actor) (map[models.Role]int, error) {
	if err := auth.AuthorizeFor(ctx, actor, policies.Administer()); err != nil {
		return nil, err
	}
	type held struct {
		UserID int64
		Role   models.Role
	}
	members, err := db.Table("workspace_members").
		WhereEq("workspace_id", actor.WorkspaceID).WhereNull("removed_at").
		Select("user_id", "role").
		Get[held](ctx)
	if err != nil {
		return nil, err
	}
	fromGroups, err := db.Table("groups").Join("group_members", "group_members.group_id", "=", "groups.id").
		WhereEq("groups.workspace_id", actor.WorkspaceID).
		Select("group_members.user_id", "groups.profile as role").
		Get[held](ctx)
	if err != nil {
		return nil, err
	}

	broadest := map[int64]models.Role{}
	for _, m := range members {
		broadest[m.UserID] = m.Role
	}
	for _, g := range fromGroups {
		if role, ok := broadest[g.UserID]; ok && g.Role.Broader(role) {
			broadest[g.UserID] = g.Role
		}
	}
	counts := map[models.Role]int{}
	for _, role := range broadest {
		counts[role]++
	}

	return counts, nil
}

// Find locks the member, so two changes to them take turns.
func Find(ctx context.Context, actor *models.Actor, id int64) (*models.WorkspaceMember, *models.User, error) {
	member, err := models.ActiveMembers().WhereEq("workspace_id", actor.WorkspaceID).LockForUpdate().Find(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	user, err := model.Find[models.User](ctx, member.UserID)
	if err != nil {
		return nil, nil, err
	}

	return &member, &user, nil
}

func ChangeRole(ctx context.Context, actor *models.Actor, id int64, role models.Role) (*models.User, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (*models.User, error) {
		member, user, err := Find(ctx, actor, id)
		if err != nil {
			return nil, err
		}
		if err := auth.AuthorizeFor(ctx, actor, policies.ChangeRole(member, role)); err != nil {
			return nil, err
		}
		// Only the employees page unblocks people and sends codes, and a promotion takes them off it.
		if member.AccessState != models.AccessActive && role != models.RoleMessagesOnly {
			return nil, ErrCannotEnter
		}
		if role.Administers() {
			if err := access.MayAdminister(ctx, actor.WorkspaceID, []int64{user.ID}); err != nil {
				return nil, err
			}
		}

		from := member.Role
		if from == role {
			return user, nil
		}
		if err := model.Update(ctx, member, db.Values{"role": role}); err != nil {
			return nil, err
		}

		return user, access.Audit(ctx, actor, "role.changed", "workspace_member", member.ID, map[string]any{"from": from, "to": role})
	})
}

func Remove(ctx context.Context, actor *models.Actor, id int64) (*models.User, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (*models.User, error) {
		member, user, err := Find(ctx, actor, id)
		if err != nil {
			return nil, err
		}
		if err := auth.AuthorizeFor(ctx, actor, policies.ManageMember(member)); err != nil {
			return nil, err
		}

		if err := model.Update(ctx, member, db.Values{"removed_at": date.Now(ctx)}); err != nil {
			return nil, err
		}
		// A group left behind could make them an admin again on coming back.
		if _, err := db.Table("group_members").WhereEq("user_id", user.ID).
			WhereIn("group_id", db.Table("groups").Select("id").WhereEq("workspace_id", actor.WorkspaceID)).Delete(ctx); err != nil {
			return nil, err
		}
		if _, err := identity.InvalidateSessions(ctx, user.ID); err != nil {
			return nil, err
		}
		if err := event.Dispatch(ctx, events.AccessRevoked{UserID: user.ID}); err != nil {
			return nil, err
		}

		return user, access.Audit(ctx, actor, "member.removed", "workspace_member", member.ID, nil)
	})
}

func ProfileOf(ctx context.Context, actor *models.Actor) (Profile, error) {
	profile, err := db.Table("workspace_members").
		Join("users", "users.id", "=", "workspace_members.user_id").
		WhereEq("workspace_members.workspace_id", actor.WorkspaceID).
		WhereEq("workspace_members.user_id", actor.UserID).
		Select("users.name", "users.email", "workspace_members.title", "workspace_members.status", "users.avatar_path").
		First[Profile](ctx)
	profile.Avatar = models.AvatarVersion(profile.AvatarPath)

	return profile, err
}

func UpdateProfile(ctx context.Context, actor *models.Actor, name, title, status string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := model.Query[models.User]().WhereEq("id", actor.UserID).Update(ctx, db.Values{"name": name}); err != nil {
			return err
		}
		_, err := models.ActiveMembers().
			WhereEq("workspace_id", actor.WorkspaceID).WhereEq("user_id", actor.UserID).
			Update(ctx, db.Values{"title": title, "status": status})
		if err != nil {
			return err
		}
		ws, err := model.Query[models.Workspace]().Find(ctx, actor.WorkspaceID)
		if err != nil {
			return err
		}

		return event.Dispatch(broadcast.ToOthers(ctx), events.MemberChanged{Workspace: ws.Slug, UserID: actor.UserID})
	})
}
