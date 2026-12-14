package identity

import (
	"context"
	"crypto/rand"
	"fmt"
	"slices"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/date"
)

const (
	// LoginLockout is the window failures are counted in, and how long a key
	// stays locked once it reaches its limit.
	LoginLockout = 15 * time.Minute
	// maxEmailFailures guards one account against password guessing.
	maxEmailFailures = 5
	// maxIPFailures guards against credential stuffing from one IP across
	// many accounts, without locking an office whose people log in fine.
	maxIPFailures = 20
)

// LoginThrottle counts failed logins by normalized e-mail and by IP. Each
// login reserves a slot on both keys before the password is checked, so a
// parallel burst can't run more checks than the limit; a successful login
// gives its slots back, so only failures count.
type LoginThrottle struct {
	keys     []throttleKey
	reserved string
	// left is the failures still allowed after this attempt, per key.
	left []int
}

type throttleKey struct {
	name string
	max  int
}

// slot is one failed or in-flight login, in a key's window.
type slot struct {
	ID string `json:"id"`
	At int64  `json:"at"` // Unix milliseconds
}

// ThrottleLogin returns the throttle for email (already trimmed and
// lowercased) from ip.
func ThrottleLogin(email, ip string) *LoginThrottle {
	return &LoginThrottle{keys: []throttleKey{
		{"login:email:" + email, maxEmailFailures},
		{"login:ip:" + ip, maxIPFailures},
	}}
}

// Reserve takes a slot on both keys before the password is checked. It
// returns how many failures are left before the lockout (the fewer of the two
// keys), or how long the login is blocked (wait > 0), in which case nothing
// stays reserved.
func (t *LoginThrottle) Reserve(ctx context.Context) (left int, wait time.Duration, err error) {
	for _, key := range t.keys {
		until, locked, err := cache.Get[time.Time](ctx, "lock:"+key.name)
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

	t.reserved = rand.Text()
	t.left = nil
	left = maxIPFailures
	for i, key := range t.keys {
		keyLeft, keyWait, err := reserve(ctx, key, t.reserved)
		if err == nil && keyWait > 0 {
			// A refused IP mustn't burn the e-mail's slot, nor the reverse.
			err = t.release(ctx, t.keys[:i])
			wait = keyWait
		}
		if err != nil || wait > 0 {
			return 0, wait, err
		}
		t.left = append(t.left, keyLeft)
		left = min(left, keyLeft)
	}

	return left, 0, nil
}

// Failed keeps the reserved slots as failures. A key that just ran out stays
// locked for the full 15 minutes.
func (t *LoginThrottle) Failed(ctx context.Context) error {
	until := date.Now(ctx).Add(LoginLockout)
	for i, key := range t.keys {
		if t.left[i] == 0 {
			if err := cache.Put(ctx, "lock:"+key.name, until, LoginLockout); err != nil {
				return err
			}
		}
	}

	return nil
}

// Succeeded gives back the reserved slots, and forgets the e-mail's earlier
// failures. The IP keeps its failures, so logging in to one's own account
// doesn't reset a spray from that IP.
func (t *LoginThrottle) Succeeded(ctx context.Context) error {
	if err := cache.Forget(ctx, t.keys[0].name); err != nil {
		return err
	}

	return t.release(ctx, t.keys[1:])
}

func (t *LoginThrottle) release(ctx context.Context, keys []throttleKey) error {
	for _, key := range keys {
		if err := update(ctx, key.name, func(slots []slot) ([]slot, bool) {
			return slices.DeleteFunc(slots, func(s slot) bool { return s.ID == t.reserved }), true
		}); err != nil {
			return err
		}
	}

	return nil
}

// reserve adds a slot to key's window unless it's full. It returns the
// failures left after this one, or how long until a slot frees up.
func reserve(ctx context.Context, key throttleKey, id string) (left int, wait time.Duration, err error) {
	err = update(ctx, key.name, func(slots []slot) ([]slot, bool) {
		if len(slots) >= key.max {
			wait = time.UnixMilli(slots[0].At).Add(LoginLockout).Sub(date.Now(ctx))
			return nil, false
		}
		slots = append(slots, slot{ID: id, At: date.Now(ctx).UnixMilli()})
		left = key.max - len(slots)
		return slots, true
	})

	return left, max(wait, 0), err
}

// update changes key's window atomically: change gets the slots still inside
// the window and returns the new ones, or false to leave the cache alone.
func update(ctx context.Context, key string, change func([]slot) ([]slot, bool)) error {
	for range 100 {
		stored, found, err := cache.Get[[]slot](ctx, key)
		if err != nil {
			return err
		}
		since := date.Now(ctx).Add(-LoginLockout).UnixMilli()
		current := slices.DeleteFunc(slices.Clone(stored), func(s slot) bool { return s.At <= since })
		next, write := change(current)
		if !write {
			return nil
		}
		var old any
		if found {
			old = stored
		}
		swapped, err := cache.CompareAndSwap(ctx, key, old, next, LoginLockout)
		if err != nil || swapped {
			return err
		}
	}

	return fmt.Errorf("identity: the login count %s kept changing while it was counted", key)
}
