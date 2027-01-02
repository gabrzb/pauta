package workspaces

import (
	"context"
	"errors"
	"strings"
	"unicode"

	"go.laravel.com/auth"
	"go.laravel.com/broadcast"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"app/events"
	"app/mails"
	"app/models"
	"app/policies"
	"app/services/access"
	"app/services/identity"
	"app/services/platform"
)

// Long enough that guessing needs no limit for the whole server, which would let anyone block everybody's invites.
const inviteCodeLength = 10

var ErrInvalidInvite = errors.New("workspaces: invalid invite")

type Preview struct {
	Workspace models.Workspace
	Inviter   string
	Email     string
	Members   int
	Channels  int
	Role      models.Role
}

func InviteByEmail(ctx context.Context, ws *models.Workspace, inviter *models.User, email string) error {
	return inviteByEmail(ctx, ws, inviter, email, nil)
}

func inviteByEmail(ctx context.Context, ws *models.Workspace, inviter *models.User, email string, role *models.Role) error {
	email = strings.ToLower(email)
	invite, err := createInvite(ctx, ws, inviter.ID, &email, role)
	if err != nil {
		return err
	}

	settings, err := platform.Settings(ctx)
	if err != nil {
		return err
	}
	var invitee *models.User
	if user, err := model.Query[models.User]().WhereEq("email", email).First(ctx); err == nil {
		invitee = &user
	} else if !db.IsNotFound(err) {
		return err
	}
	brand, err := platform.Brand(ctx, invitee)
	if err != nil {
		return err
	}

	return db.AfterCommit(ctx, func(ctx context.Context) error {
		return mail.To(mail.Addr(email)).Queue(ctx, mails.Invite{Brand: brand, Days: settings.InviteDays, Code: invite.Code, Workspace: ws.Name, Inviter: inviter.Name})
	})
}

func CreateLink(ctx context.Context, ws *models.Workspace, inviterID int64) error {
	_, err := createInvite(ctx, ws, inviterID, nil, nil)

	return err
}

var ErrSuperadmin = errors.New("This is a superadmin account and can't join workspaces.")

func InviteAdmin(ctx context.Context, ws *models.Workspace, inviter *models.User, email string) error {
	if ws.SuspendedAt != nil {
		return ErrSuspended
	}
	email = strings.ToLower(strings.TrimSpace(email))

	return db.Transaction(ctx, func(ctx context.Context) error {
		invitee, err := model.Query[models.User]().WhereEq("email", email).First(ctx)
		switch {
		case db.IsNotFound(err):
		case err != nil:
			return err
		case invitee.Superadmin:
			return ErrSuperadmin
		default:
			if err := access.MayAdminister(ctx, ws.ID, []int64{invitee.ID}); err != nil {
				return err
			}
		}
		if err := inviteByEmail(ctx, ws, inviter, email, new(models.RoleAdmin)); err != nil {
			return err
		}

		return access.Audit(ctx, &models.Actor{UserID: inviter.ID, WorkspaceID: ws.ID}, "admin.invited", "workspace", ws.ID, map[string]any{"email": email})
	})
}

func CancelAdminInvite(ctx context.Context, user *models.User, id int64, email string) (bool, error) {
	if err := auth.AuthorizeFor(ctx, user, policies.ManageWorkspaces()); err != nil {
		return false, err
	}
	email = strings.ToLower(email)

	return db.TransactionValue(ctx, func(ctx context.Context) (bool, error) {
		n, err := pendingAdminInvites(ctx).WhereEq("workspace_id", id).WhereEq("email", email).Delete(ctx)
		if err != nil || n == 0 {
			return false, err
		}

		return true, access.Audit(ctx, &models.Actor{UserID: user.ID, WorkspaceID: id}, "admin.invite_canceled", "workspace", id, map[string]any{"email": email})
	})
}

func MaySignUp(ctx context.Context, code, email string) (bool, error) {
	settings, err := platform.Settings(ctx)
	if err != nil || !settings.InviteOnly {
		return err == nil, err
	}
	invite, err := usableInvite(model.Query[models.Invite](), ctx, code)
	if errors.Is(err, ErrInvalidInvite) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	return invite.Email == nil || strings.EqualFold(*invite.Email, email), nil
}

func Invited(ctx context.Context, email string) (bool, error) {
	return model.Query[models.Invite]().WhereEq("email", strings.ToLower(email)).WhereNull("accepted_at").
		WhereGt("expires_at", date.Now(ctx)).WhereIn("workspace_id", models.OpenWorkspaces()).Exists(ctx)
}

func Find(ctx context.Context, code string, user *models.User) (*Preview, error) {
	invite, err := usableInvite(model.Query[models.Invite](), ctx, code)
	if err != nil {
		return nil, err
	}
	if user != nil {
		member, err := model.Query[models.WorkspaceMember]().WhereEq("workspace_id", invite.WorkspaceID).WhereEq("user_id", user.ID).First(ctx)
		if err != nil && !db.IsNotFound(err) {
			return nil, err
		}
		if user.Superadmin || !invites(&invite, user) || barred(&invite, &member) {
			return nil, ErrInvalidInvite
		}
	}
	ws, err := model.Find[models.Workspace](ctx, invite.WorkspaceID)
	if err != nil {
		return nil, err
	}
	inviter, err := model.Find[models.User](ctx, invite.InvitedBy)
	if err != nil {
		return nil, err
	}
	members, err := models.ActiveMembers().WhereEq("workspace_id", ws.ID).Count(ctx)
	if err != nil {
		return nil, err
	}
	channels, err := model.Query[models.Conversation]().WhereEq("workspace_id", ws.ID).WhereEq("kind", models.KindChannel).Count(ctx)
	if err != nil {
		return nil, err
	}

	preview := &Preview{Workspace: ws, Inviter: inviter.Name, Members: members, Channels: channels}
	if invite.Email != nil {
		preview.Email = *invite.Email
	}
	if user != nil || invite.Role != nil {
		preview.Role = roleFor(&invite, &ws, user)
	}

	return preview, nil
}

func Accept(ctx context.Context, user *models.User, code string) (*models.Workspace, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (*models.Workspace, error) {
		// The person's account is locked before anything else, so two accepts of
		// theirs take turns instead of each waiting for rows the other holds.
		if _, err := model.Query[models.User]().LockForUpdate().Find(ctx, user.ID); err != nil {
			return nil, err
		}
		// The lock makes two accepts of one e-mail invite take turns, so only the first passes.
		invite, err := usableInvite(model.Query[models.Invite]().LockForUpdate(), ctx, code)
		if err != nil {
			return nil, err
		}
		if user.Superadmin || !invites(&invite, user) {
			return nil, ErrInvalidInvite
		}
		ws, err := model.Find[models.Workspace](ctx, invite.WorkspaceID)
		if err != nil {
			return nil, err
		}

		role := roleFor(&invite, &ws, user)
		member, joined, err := model.FirstOrCreate[models.WorkspaceMember](ctx,
			db.Values{"workspace_id": ws.ID, "user_id": user.ID},
			db.Values{"role": role},
		)
		if err != nil {
			return nil, err
		}
		if barred(&invite, &member) {
			return nil, ErrInvalidInvite
		}
		if member.RemovedAt != nil {
			if err := model.Update(ctx, &member, db.Values{"removed_at": nil, "role": role}); err != nil {
				return nil, err
			}
			joined = true
		}
		if invite.Role != nil {
			values := db.Values{"access_state": models.AccessActive, "blocked_at": nil}
			if role.Broader(member.Role) {
				values["role"] = role
			}
			if err := model.Update(ctx, &member, values); err != nil {
				return nil, err
			}
		}
		if invite.Role != nil {
			if err := access.MayAdminister(ctx, ws.ID, []int64{user.ID}); err != nil {
				return nil, err
			}
			if _, err := model.Query[models.Invite]().WhereEq("workspace_id", ws.ID).WhereEq("email", invite.Email).
				WhereEq("role", invite.Role).WhereNull("accepted_at").Update(ctx, db.Values{"accepted_at": date.Now(ctx)}); err != nil {
				return nil, err
			}
			if err := startLink(ctx, &ws, user); err != nil {
				return nil, err
			}
		}
		if joined {
			general, err := GeneralChannelID(ctx, ws.ID)
			if err != nil {
				return nil, err
			}
			if _, _, err := model.FirstOrCreate[models.ConversationMember](ctx,
				db.Values{"conversation_id": general, "user_id": user.ID},
				db.Values{"joined_at": date.Now(ctx)},
			); err != nil {
				return nil, err
			}
			if err := event.Dispatch(broadcast.ToOthers(ctx), events.MemberChanged{Workspace: ws.Slug, UserID: user.ID}); err != nil {
				return nil, err
			}
		}
		if invite.Email != nil {
			if err := model.Update(ctx, &invite, db.Values{"accepted_at": date.Now(ctx)}); err != nil {
				return nil, err
			}
		}

		return &ws, nil
	})
}

func usableInvite(query *model.Builder[models.Invite], ctx context.Context, code string) (models.Invite, error) {
	invite, err := query.WhereEq("code", strings.ToUpper(strings.TrimSpace(code))).
		WhereIn("workspace_id", models.OpenWorkspaces()).First(ctx)
	if db.IsNotFound(err) {
		return invite, ErrInvalidInvite
	}
	if err != nil {
		return invite, err
	}
	if invite.AcceptedAt != nil || !date.Now(ctx).Before(invite.ExpiresAt) {
		return invite, ErrInvalidInvite
	}

	return invite, nil
}

// barred reports whether member was removed and invite doesn't bring them
// back: the open link and invites sent before the removal don't. An admin
// invite sent before a block doesn't undo it either.
func barred(invite *models.Invite, member *models.WorkspaceMember) bool {
	if invite.Role != nil && member.BlockedAt != nil && invite.CreatedAt.Before(*member.BlockedAt) {
		return true
	}

	return member.RemovedAt != nil && (invite.Email == nil || invite.CreatedAt.Before(*member.RemovedAt))
}

func invites(invite *models.Invite, user *models.User) bool {
	return invite.Email == nil || strings.EqualFold(*invite.Email, user.Email)
}

func startLink(ctx context.Context, ws *models.Workspace, admin *models.User) error {
	exists, err := model.Query[models.Invite]().WhereEq("workspace_id", ws.ID).WhereNull("email").Exists(ctx)
	if err != nil || exists {
		return err
	}
	general, err := GeneralChannelID(ctx, ws.ID)
	if err != nil {
		return err
	}
	if _, err := model.Query[models.Conversation]().WhereEq("id", general).
		Update(ctx, db.Values{"created_by": admin.ID}); err != nil {
		return err
	}

	return CreateLink(ctx, ws, admin.ID)
}

func roleFor(invite *models.Invite, ws *models.Workspace, user *models.User) models.Role {
	if invite.Role != nil {
		return *invite.Role
	}
	if ws.Domain != "" && strings.HasSuffix(strings.ToLower(user.Email), "@"+ws.Domain) {
		return models.RoleMember
	}

	return models.RoleGuest
}

func createInvite(ctx context.Context, ws *models.Workspace, inviterID int64, email *string, role *models.Role) (*models.Invite, error) {
	settings, err := platform.Settings(ctx)
	if err != nil {
		return nil, err
	}
	for {
		code := codePrefix(ws) + "-" + identity.RandomReadable(inviteCodeLength)
		taken, err := model.Query[models.Invite]().WhereEq("code", code).Exists(ctx)
		if err != nil {
			return nil, err
		}
		if taken {
			continue
		}
		invite := models.Invite{WorkspaceID: ws.ID, Email: email, Role: role, Code: code, InvitedBy: inviterID, ExpiresAt: date.Now(ctx).AddDate(0, 0, settings.InviteDays)}

		return &invite, model.Create(ctx, &invite)
	}
}

func codePrefix(ws *models.Workspace) string {
	prefix := strings.Map(func(r rune) rune {
		if r > unicode.MaxASCII || !unicode.IsLetter(r) {
			return -1
		}
		return r
	}, str.ASCII(ws.Initials()))
	if len(prefix) < 2 {
		return "PA"
	}

	return prefix
}

func PendingInvites(ctx context.Context, workspaceID int64) (int, error) {
	return model.Query[models.Invite]().
		WhereEq("workspace_id", workspaceID).WhereNotNull("email").WhereNull("accepted_at").
		WhereGt("expires_at", date.Now(ctx)).
		Count(ctx)
}

// LinkCode is the open link's code, and makes a new link when the last one has expired.
func LinkCode(ctx context.Context, actor *models.Actor) (string, error) {
	invite, err := model.Query[models.Invite]().WhereEq("workspace_id", actor.WorkspaceID).WhereNull("email").
		WhereGt("expires_at", date.Now(ctx)).Latest("id").First(ctx)
	if !db.IsNotFound(err) {
		return invite.Code, err
	}
	ws, err := model.Find[models.Workspace](ctx, actor.WorkspaceID)
	if err != nil {
		return "", err
	}
	fresh, err := createInvite(ctx, &ws, actor.UserID, nil, nil)
	if err != nil {
		return "", err
	}

	return fresh.Code, nil
}
