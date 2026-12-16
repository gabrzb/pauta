// Package people holds the workspace's members, as the admin manages them,
// and each person's own profile.
package people

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/broadcast"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/events"
	"app/models"
	"app/policies"
	"app/services/access"
	"app/services/identity"
)

// Member is a row of the admin's member list.
type Member struct {
	ID         int64       `json:"id"`
	UserID     int64       `json:"user_id"`
	Name       string      `json:"name"`
	Email      string      `json:"email"`
	Role       models.Role `json:"role"`
	Title      string      `json:"title"`
	LastSeenAt *time.Time  `json:"last_seen_at"`
	// shortcut: always 0 until messages exist (Task 7), then count each member's messages.
	Messages int `json:"messages"`
}

// Profile is what a person shows the workspace about themselves.
type Profile struct {
	Name       string  `json:"name"`
	Email      string  `json:"email"`
	Title      string  `json:"title"`
	Status     string  `json:"status"`
	AvatarPath *string `json:"-"`
	Avatar     string  `json:"avatar"`
}

// List returns the workspace's members, by name.
func List(ctx context.Context, actor *models.Actor) ([]Member, error) {
	if err := auth.AuthorizeFor(ctx, actor, policies.Administer()); err != nil {
		return nil, err
	}

	return db.Table("workspace_members").
		Join("users", "users.id", "=", "workspace_members.user_id").
		WhereEq("workspace_members.workspace_id", actor.WorkspaceID).
		WhereNull("workspace_members.removed_at").
		Select("workspace_members.id", "workspace_members.user_id", "users.name", "users.email",
			"workspace_members.role", "workspace_members.title", "workspace_members.last_seen_at").
		OrderBy("users.name").
		Get[Member](ctx)
}

// RoleCounts counts the workspace's members with each role.
func RoleCounts(ctx context.Context, actor *models.Actor) (map[models.Role]int, error) {
	if err := auth.AuthorizeFor(ctx, actor, policies.Administer()); err != nil {
		return nil, err
	}
	type roleCount struct {
		Role  models.Role
		Count int
	}
	rows, err := db.Table("workspace_members").
		WhereEq("workspace_id", actor.WorkspaceID).WhereNull("removed_at").
		Select("role").SelectRaw("count(*) as count").GroupBy("role").
		Get[roleCount](ctx)
	if err != nil {
		return nil, err
	}
	counts := map[models.Role]int{}
	for _, row := range rows {
		counts[row.Role] = row.Count
	}

	return counts, nil
}

// Find returns the member id names in the actor's workspace, and their user.
// A member of another workspace, or a removed one, is not found.
func Find(ctx context.Context, actor *models.Actor, id int64) (*models.WorkspaceMember, *models.User, error) {
	member, err := models.ActiveMembers().WhereEq("workspace_id", actor.WorkspaceID).Find(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	user, err := model.Find[models.User](ctx, member.UserID)
	if err != nil {
		return nil, nil, err
	}

	return &member, &user, nil
}

// ChangeRole gives member id the role, and returns who they are.
func ChangeRole(ctx context.Context, actor *models.Actor, id int64, role models.Role) (*models.User, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (*models.User, error) {
		member, user, err := Find(ctx, actor, id)
		if err != nil {
			return nil, err
		}
		if err := auth.AuthorizeFor(ctx, actor, policies.ChangeRole(member, role)); err != nil {
			return nil, err
		}
		if role.Administers() {
			if err := access.MayAdminister(ctx, actor.WorkspaceID, []int64{user.ID}); err != nil {
				return nil, err
			}
		}

		from := member.Role
		if err := model.Update(ctx, member, db.Values{"role": role}); err != nil {
			return nil, err
		}

		return user, access.Audit(ctx, actor, "role.changed", "workspace_member", member.ID, map[string]any{"from": from, "to": role})
	})
}

// Remove takes member id out of the workspace and its groups and ends their sessions. Their
// messages stay, under their name; coming back takes a new invite.
func Remove(ctx context.Context, actor *models.Actor, id int64) (*models.User, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (*models.User, error) {
		member, user, err := Find(ctx, actor, id)
		if err != nil {
			return nil, err
		}
		if err := auth.AuthorizeFor(ctx, actor, policies.RemoveMember(member)); err != nil {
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

// ProfileOf returns the actor's own profile in their workspace.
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

// UpdateProfile saves the actor's name, and their title and status in the
// workspace. The e-mail is the administration's to set.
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
