package identity

import (
	"context"
	"errors"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/date"
	"go.laravel.com/rate"
)

const (
	// LoginLockout is how long a login stays blocked after the 5th failure.
	LoginLockout     = 15 * time.Minute
	maxLoginAttempts = 5
)

// loginLimit allows 5 logins per e-mail and per IP within 15 minutes.
var loginLimit = rate.Per(maxLoginAttempts, LoginLockout)

// LoginThrottle counts logins by normalized e-mail and by IP.
type LoginThrottle struct {
	keys []string
	// spent holds the keys whose last attempt Reserve just took.
	spent []string
}

// ThrottleLogin returns the throttle for email (already trimmed and
// lowercased) from ip.
func ThrottleLogin(email, ip string) *LoginThrottle {
	return &LoginThrottle{keys: []string{"login:email:" + email, "login:ip:" + ip}}
}

// Reserve takes one attempt from every key before the password is checked,
// so a parallel burst can't run more than 5 checks. It returns the attempts
// left, or how long the login is blocked (wait > 0).
func (t *LoginThrottle) Reserve(ctx context.Context) (left int, wait time.Duration, err error) {
	for _, key := range t.keys {
		until, locked, err := cache.Get[time.Time](ctx, "lock:"+key)
		if err != nil {
			return 0, 0, err
		}
		if locked {
			wait = max(wait, until.Sub(date.Now(ctx)))
		}
	}
	if wait > 0 {
		return 0, wait, nil
	}

	left = maxLoginAttempts
	for _, key := range t.keys {
		quota, err := rate.Attempt(ctx, key, loginLimit)
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			wait = max(wait, tooMany.RetryAfter)
			continue
		}
		if err != nil {
			return 0, 0, err
		}
		if quota.Remaining == 0 {
			t.spent = append(t.spent, key)
		}
		left = min(left, quota.Remaining)
	}

	return left, wait, nil
}

// Failed records that the reserved attempt had a wrong password. A key with
// no attempts left stays locked for the full 15 minutes: the token
// bucket alone would give one attempt back every 3 minutes.
func (t *LoginThrottle) Failed(ctx context.Context) error {
	until := date.Now(ctx).Add(LoginLockout)
	for _, key := range t.spent {
		if err := cache.Put(ctx, "lock:"+key, until, LoginLockout); err != nil {
			return err
		}
	}

	return nil
}

// Succeeded clears the e-mail's count. The IP's count stays, so logging in to
// one's own account doesn't reset a password spray from that IP.
func (t *LoginThrottle) Succeeded(ctx context.Context) error {
	return rate.Clear(ctx, t.keys[0])
}
