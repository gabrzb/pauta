package security

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/models"
	"app/services/access"
	"app/services/identity"
	"app/services/workspaces"
)

const (
	challengeLifetime = 15 * time.Minute
	loginPrefix       = "login-challenge:"
	setupPrefix       = "password-setup:"
)

var ErrChallengeExpired = errors.New("security: the login challenge is invalid or expired")

func TokenUser(r *web.Request) (*models.User, error) {
	return identity.TokenUser(r, r.BearerToken())
}

// Challenge is an app's login waiting for its second step, as Pending is a
// browser's. The app carries it encrypted, having no session to keep it in.
type Challenge struct {
	UserID    int64            `json:"user_id"`
	Purpose   identity.Purpose `json:"purpose"`
	Device    string           `json:"device"`
	Name      string           `json:"name"`
	ExpiresAt time.Time        `json:"expires_at"`
}

func (c Challenge) Seal(ctx context.Context) (string, error) {
	return c.seal(ctx, loginPrefix)
}

// SealSetup is for who still has to create their password. A setup never
// answers a login's second step, nor the other way around.
func (c Challenge) SealSetup(ctx context.Context) (string, error) {
	return c.seal(ctx, setupPrefix)
}

func OpenChallenge(ctx context.Context, sealed string) (*Challenge, error) {
	return open(ctx, sealed, loginPrefix)
}

func OpenSetup(ctx context.Context, sealed string) (*Challenge, error) {
	return open(ctx, sealed, setupPrefix)
}

func (c Challenge) seal(ctx context.Context, prefix string) (string, error) {
	c.ExpiresAt = date.Now(ctx).Add(challengeLifetime)
	data, err := json.Marshal(c)
	if err != nil {
		return "", err
	}

	return crypt.EncryptString(ctx, prefix+string(data))
}

func open(ctx context.Context, sealed, prefix string) (*Challenge, error) {
	data, err := crypt.DecryptString(ctx, sealed)
	if err != nil {
		return nil, ErrChallengeExpired
	}
	data, ok := strings.CutPrefix(data, prefix)
	if !ok {
		return nil, ErrChallengeExpired
	}
	var c Challenge
	if err := json.Unmarshal([]byte(data), &c); err != nil || !date.Now(ctx).Before(c.ExpiresAt) {
		return nil, ErrChallengeExpired
	}

	return &c, nil
}

// APIWorkspace does for the API what ResolveWorkspace does for pages, without
// the props that every page shares.
type APIWorkspace struct{}

func (APIWorkspace) Handle(r *web.Request, next web.Next) *web.Response {
	_, member, err := workspaces.Membership(r, r.PathValue("ws"), models.CurrentUser(r).ID)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	if err := workspaces.Touch(r, member); err != nil {
		return web.Fail(err)
	}
	actor, err := access.LoadActor(r, member)
	if err != nil {
		return web.Fail(err)
	}

	return next(r.WithContext(context.WithValue(r.Context(), actorKey{}, actor)))
}
