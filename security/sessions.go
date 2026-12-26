package security

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/cookie"
	"go.laravel.com/date"
	"go.laravel.com/hash"
	"go.laravel.com/mail"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/lang"
	"app/mails"
	"app/models"
	"app/services/identity"
	"app/services/platform"
	"app/services/workspaces"
)

const (
	epochKey     = "auth.epoch"
	pendingKey   = "auth.pending"
	setupKey     = "auth.setup"
	rememberKey  = "auth.remember"
	intendedKey  = "url.intended"
	deviceCookie = "pauta_device"
	HomePath     = "/home"
)

type SessionEpoch struct{}

func (SessionEpoch) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil || !r.HasSession() {
		return next(r)
	}
	stored, ok := r.Session().Value[int64](epochKey)
	switch {
	case !ok:
		// A login through the remember cookie (whose token rotates with the
		// epoch) or a test's ActingAs: the session starts at today's epoch.
		StoreSessionEpoch(r, user.SessionEpoch)
	case stored != user.SessionEpoch:
		r.Session().Invalidate()

		return web.Fail(auth.ErrUnauthenticated)
	}

	return next(r)
}

func StoreSessionEpoch(r *web.Request, epoch int64) {
	r.Session().Put(epochKey, epoch)
}

func LogIn(r *web.Request, user *models.User, remember bool) error {
	if err := auth.Login(r, user, remember); err != nil {
		return err
	}
	r.Session().Forget(pendingKey, setupKey)
	StoreSessionEpoch(r, user.SessionEpoch)

	return nil
}

// FinishLogin logs in a user whose password, provider or access code checked
// out, or sends them to /verify when a second step is due. Every login goes
// through it. byEmail says that what they logged in with already proved the
// e-mail, which also makes this browser trusted.
func FinishLogin(r *web.Request, user *models.User, remember, byEmail bool) *web.Response {
	device, newCookie := Device(r)
	needed, err := identity.NeedsSecondStep(r, user, device, byEmail)
	if err != nil {
		return web.Fail(err)
	}
	var res *web.Response
	if needed {
		emailed := identity.Methods(user)[0] == identity.ByEmail
		if emailed {
			if err := identity.SendCode(r, user, identity.DeviceCode, device); err != nil && !errors.Is(err, identity.ErrResendTooSoon) {
				return web.Fail(err)
			}
		}
		StartPending(r, Pending{UserID: user.ID, Email: user.Email, Purpose: identity.DeviceCode, Remember: remember}, emailed)
		res = web.Redirect("/verify")
	} else {
		if byEmail {
			if err := identity.TrustDevice(r, user.ID, device); err != nil {
				return web.Fail(err)
			}
		}
		if err := LogIn(r, user, remember); err != nil {
			return web.Fail(err)
		}
		res = RedirectHome(r, user)
	}
	if newCookie != nil {
		res.WithCookie(newCookie)
	}

	return res
}

func SendPasswordLink(r *web.Request, email string) error {
	return auth.SendResetLinkWith(r, email, func(ctx context.Context, user *models.User, link string) error {
		brand, err := platform.Brand(ctx, user)
		if err != nil {
			return err
		}

		return mail.To(user).Queue(ctx, mails.ResetPassword{Brand: brand, Link: link})
	})
}

type currentPassword struct {
	CurrentPassword string `json:"current_password"`
}

func ConfirmPassword(r *web.Request) error {
	form, err := r.Validate[currentPassword]()
	if err != nil {
		return err
	}
	user := models.CurrentUser(r)
	if user.Password == nil {
		return nil
	}
	_, err = rate.Attempt(r, "confirm-password:"+user.AuthIdentifier(), rate.PerMinute(10), rate.PerHour(30))
	if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
		return tooMany.On("current_password", lang.T(r, "Too many tries. Try again in :seconds s."))
	}
	if err != nil {
		return err
	}
	if !hash.Check(form.CurrentPassword, *user.Password) {
		return &web.InputError{Fields: validation.Errors{{Field: "current_password", Messages: []string{"Wrong password."}}}}
	}

	return nil
}

// Pending is a login waiting for its code. It lives only in this
// session, so another browser can't finish it. UserID is 0 for a sign-up whose
// e-mail already had an account: no code will ever match.
type Pending struct {
	UserID   int64            `json:"user_id"`
	Email    string           `json:"email"`
	Purpose  identity.Purpose `json:"purpose"`
	Invite   string           `json:"invite,omitempty"`
	Remember bool             `json:"remember"`
	// SentAt is when the last code went out (or would have, for UserID 0),
	// in Unix milliseconds: both kinds of pending login wait 60 s alike.
	// It is 0 while no code went out: the login started with another method.
	SentAt int64 `json:"sent_at"`
}

func StartPending(r *web.Request, pending Pending, emailed bool) {
	if emailed {
		pending.SentAt = date.Now(r).UnixMilli()
	}
	r.Session().Regenerate()
	r.Session().Put(pendingKey, pending)
}

func CodeResent(r *web.Request, pending Pending) {
	pending.SentAt = date.Now(r).UnixMilli()
	r.Session().Put(pendingKey, pending)
}

func (p Pending) CanResend(r *web.Request) bool {
	return date.Now(r).Sub(time.UnixMilli(p.SentAt)) >= identity.ResendAfter
}

func PendingLogin(r *web.Request) (Pending, bool) {
	pending, ok := r.Session().Value[Pending](pendingKey)

	return pending, ok && pending.Email != ""
}

type PasswordSetup struct {
	UserID    int64  `json:"user_id"`
	Workspace string `json:"workspace"`
}

func StartPasswordSetup(r *web.Request, setup PasswordSetup) {
	r.Session().Regenerate()
	r.Session().Put(setupKey, setup)
}

func PendingPasswordSetup(r *web.Request) (PasswordSetup, bool) {
	setup, ok := r.Session().Value[PasswordSetup](setupKey)

	return setup, ok && setup.UserID != 0
}

func RememberThroughRedirect(r *web.Request, remember bool) {
	r.Session().Put(rememberKey, remember)
}

func RememberedChoice(r *web.Request) bool {
	remember, _ := r.Session().Pull[bool](rememberKey)

	return remember
}

func Device(r *web.Request) (string, *http.Cookie) {
	if id := r.CookieValue(deviceCookie); id != "" {
		return id, nil
	}
	id := identity.NewDeviceID()

	return id, cookie.Forever(deviceCookie, id)
}

// partOfAPage are the images that a page open at logout may still ask for.
var partOfAPage = regexp.MustCompile(`^/w/[^/]+/(files/\d+|people/\d+/avatar)(\?|$)`)

func RedirectHome(r *web.Request, user *models.User) *web.Response {
	if intended, ok := r.Session().Pull[string](intendedKey); ok {
		if path, ok := internalPath(intended); ok && !partOfAPage.MatchString(path) {
			return web.Redirect(path)
		}
	}

	mine, err := workspaces.ForUser(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	if len(mine) == 0 {
		return web.Redirect(HomePath)
	}

	return web.Redirect("/w/" + mine[0].Slug)
}

func Intend(r *web.Request, path string) {
	r.Session().Put(intendedKey, path)
}

func IntendedInvite(r *web.Request) string {
	intended, _ := r.Session().Value[string](intendedKey)
	u, err := url.Parse(intended)
	if err != nil {
		return ""
	}
	code, ok := strings.CutPrefix(u.Path, "/invite/")
	if !ok {
		return ""
	}

	return code
}

// internalPath keeps only the path and query of raw, refusing anything a
// browser could read as another host ("//evil.com", "/\evil.com").
func internalPath(raw string) (string, bool) {
	u, err := url.Parse(raw)
	if err != nil || strings.ContainsAny(raw, "\\\r\n\t") {
		return "", false
	}
	path := u.EscapedPath()
	if !strings.HasPrefix(path, "/") || strings.HasPrefix(path, "//") {
		return "", false
	}
	if u.RawQuery != "" {
		path += "?" + u.RawQuery
	}

	return path, true
}
