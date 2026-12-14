package workspaces

import (
	"context"
	"crypto/rand"
	"errors"
	"math/big"
	"strings"
	"time"
	"unicode"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"app/mails"
	"app/models"
)

const InviteLifetime = 7 * 24 * time.Hour

// ErrInvalidInvite covers an unknown, expired or used code, and an e-mail
// invite opened by someone else.
var ErrInvalidInvite = errors.New("workspaces: invalid invite")

// codeAlphabet leaves out 0, O, 1, I and L, which are easy to misread on paper.
const codeAlphabet = "23456789ABCDEFGHJKMNPQRSTUVWXYZ"

// Preview is what the invite page shows before someone accepts.
type Preview struct {
	Workspace models.Workspace
	Inviter   string
	Members   int
	Channels  int
}

// InviteByEmail e-mails email a single-use invite to ws.
func InviteByEmail(ctx context.Context, ws *models.Workspace, inviter *models.User, email string) error {
	email = strings.ToLower(email)
	invite, err := createInvite(ctx, ws, inviter.ID, &email)
	if err != nil {
		return err
	}

	return db.AfterCommit(ctx, func(ctx context.Context) error {
		return mail.To(mail.Addr(email)).Queue(ctx, mails.Invite{Code: invite.Code, Workspace: ws.Name, Inviter: inviter.Name})
	})
}

// Find returns what the invite page shows for code, or ErrInvalidInvite.
// user is who is looking, or nil for a guest.
func Find(ctx context.Context, code string, user *models.User) (*Preview, error) {
	invite, err := usableInvite(model.Query[models.Invite](), ctx, code)
	if err != nil {
		return nil, err
	}
	if user != nil && !invites(&invite, user) {
		return nil, ErrInvalidInvite
	}
	ws, err := model.Find[models.Workspace](ctx, invite.WorkspaceID)
	if err != nil {
		return nil, err
	}
	inviter, err := model.Find[models.User](ctx, invite.InvitedBy)
	if err != nil {
		return nil, err
	}
	members, err := model.Query[models.WorkspaceMember]().WhereEq("workspace_id", ws.ID).Count(ctx)
	if err != nil {
		return nil, err
	}
	channels, err := model.Query[models.Conversation]().WhereEq("workspace_id", ws.ID).WhereEq("kind", models.KindChannel).Count(ctx)
	if err != nil {
		return nil, err
	}

	return &Preview{Workspace: ws, Inviter: inviter.Name, Members: members, Channels: channels}, nil
}

// Accept makes user a member of the workspace code invites to, and of its
// #geral: a member when their e-mail has the workspace's domain, a guest
// otherwise. Accepting a workspace one already belongs to changes nothing.
func Accept(ctx context.Context, user *models.User, code string) (*models.Workspace, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (*models.Workspace, error) {
		// The lock makes two accepts of one e-mail invite take turns, so only the first passes.
		invite, err := usableInvite(model.Query[models.Invite]().LockForUpdate(), ctx, code)
		if err != nil {
			return nil, err
		}
		if !invites(&invite, user) {
			return nil, ErrInvalidInvite
		}
		ws, err := model.Find[models.Workspace](ctx, invite.WorkspaceID)
		if err != nil {
			return nil, err
		}

		_, joined, err := model.FirstOrCreate[models.WorkspaceMember](ctx,
			db.Values{"workspace_id": ws.ID, "user_id": user.ID},
			db.Values{"role": RoleFor(&ws, user)},
		)
		if err != nil {
			return nil, err
		}
		if joined {
			general, err := GeneralChannelID(ctx, ws.ID)
			if err != nil {
				return nil, err
			}
			if err := model.Create(ctx, &models.ConversationMember{ConversationID: general, UserID: user.ID, JoinedAt: date.Now(ctx)}); err != nil {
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
	invite, err := query.WhereEq("code", strings.ToUpper(strings.TrimSpace(code))).First(ctx)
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

func invites(invite *models.Invite, user *models.User) bool {
	return invite.Email == nil || strings.EqualFold(*invite.Email, user.Email)
}

// RoleFor is the role user gets on joining ws.
func RoleFor(ws *models.Workspace, user *models.User) models.Role {
	if ws.Domain != "" && strings.HasSuffix(strings.ToLower(user.Email), "@"+ws.Domain) {
		return models.RoleMember
	}

	return models.RoleGuest
}

func createInvite(ctx context.Context, ws *models.Workspace, inviterID int64, email *string) (*models.Invite, error) {
	for {
		code, err := randomCode()
		if err != nil {
			return nil, err
		}
		code = codePrefix(ws) + "-" + code
		taken, err := model.Query[models.Invite]().WhereEq("code", code).Exists(ctx)
		if err != nil {
			return nil, err
		}
		if taken {
			continue
		}
		invite := models.Invite{WorkspaceID: ws.ID, Email: email, Code: code, InvitedBy: inviterID, ExpiresAt: date.Now(ctx).Add(InviteLifetime)}

		return &invite, model.Create(ctx, &invite)
	}
}

// codePrefix is the workspace's initials in plain letters, as in "AT-7K2Q9".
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

func randomCode() (string, error) {
	b := make([]byte, 5)
	for i := range b {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(codeAlphabet))))
		if err != nil {
			return "", err
		}
		b[i] = codeAlphabet[n.Int64()]
	}

	return string(b), nil
}
