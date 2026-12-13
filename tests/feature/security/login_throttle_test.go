package security_test

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/mailtest"

	"app/bootstrap"
	"app/database/factories"
	"app/models"
	"app/services/identity"
	"app/tests"
)

const locked = "Muitas tentativas. Tente de novo em 15 min."

func TestTheSixthLoginIsBlockedEvenWithTheRightPassword(t *testing.T) {
	client := tests.New(t)
	mailtest.New(client)
	user := client.Create(factories.User)

	for range 4 {
		client.Post("/entrar", url.Values{"email": {user.Email}, "password": {"errada123"}}).AssertInvalid("password")
	}
	client.Post("/entrar", url.Values{"email": {user.Email}, "password": {"errada123"}}).AssertInvalidMessage("password", locked)

	client.Post("/entrar", url.Values{"email": {user.Email}, "password": {"password"}}).AssertInvalidMessage("password", locked).AssertGuest()

	// The bucket alone would give a try back after 3 minutes; the lock lasts 15.
	client.Travel(14 * time.Minute)
	client.Post("/entrar", url.Values{"email": {user.Email}, "password": {"password"}}).AssertInvalidMessage("password", "Muitas tentativas. Tente de novo em 1 min.")

	client.Travel(2 * time.Minute)
	client.WithoutRedirects().Post("/entrar", url.Values{"email": {user.Email}, "password": {"password"}}).AssertRedirect("/verificar")
}

func TestChangingTheIPOrTheEmailsCaseDoesntResetTheCounter(t *testing.T) {
	client := tests.New(t)
	mailtest.New(client)
	user := client.Create(factories.User)

	// Each try comes from a new IP and spells the e-mail differently: the
	// e-mail counter still sees them all.
	spellings := []string{user.Email, "  " + user.Email, strings.ToUpper(user.Email), " " + strings.ToUpper(user.Email) + " ", user.Email}
	for i, email := range spellings {
		client.NewBrowser().WithIP(fmt.Sprintf("10.0.0.%d", i+1)).Post("/entrar", url.Values{"email": {email}, "password": {"errada123"}})
	}
	client.NewBrowser().WithIP("10.0.9.9").Post("/entrar", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertInvalidMessage("password", locked).AssertGuest()
}

func TestTwentyFailuresFromOneIPLockThatIP(t *testing.T) {
	client := tests.New(t)
	mailtest.New(client)
	user := client.Create(factories.User)

	for i := range 19 {
		client.WithIP("10.1.1.1").Post("/entrar", url.Values{"email": {fmt.Sprintf("pessoa%d@empresa.com.br", i)}, "password": {"errada123"}}).
			AssertInvalid("password")
	}
	client.WithIP("10.1.1.1").Post("/entrar", url.Values{"email": {"pessoa19@empresa.com.br"}, "password": {"errada123"}}).
		AssertInvalidMessage("password", locked)

	client.WithIP("10.1.1.1").Post("/entrar", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertInvalidMessage("password", locked).AssertGuest()
	client.NewBrowser().WithIP("10.2.2.2").WithoutRedirects().Post("/entrar", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/verificar")
}

// Successful logins give their slots back: an office behind one IP never
// locks itself out.
func TestSuccessfulLoginsFromOneIPNeverLock(t *testing.T) {
	client := tests.New(t)
	mailtest.New(client)
	users := client.CreateMany(3, factories.User)

	for i := range 30 {
		client.NewBrowser().WithIP("10.4.4.4").WithoutRedirects().
			Post("/entrar", url.Values{"email": {users[i%3].Email}, "password": {"password"}}).
			AssertRedirect("/verificar")
	}
}

// gatedUsers holds every login at the password check until the test opens
// the gate, so all requests of a burst are in flight at once.
type gatedUsers struct {
	auth.ModelUsers[models.User]
	arrived *atomic.Int32
	gate    chan struct{}
}

func (u gatedUsers) FindForLogin(ctx context.Context, email string) (*models.User, error) {
	u.arrived.Add(1)
	<-u.gate

	return u.ModelUsers.FindForLogin(ctx, email)
}

// The slot is reserved before the password check: with 10 wrong passwords for
// one account in flight together, at most 5 reach the check, and the right
// password is locked out afterwards.
func TestAParallelBurstGetsNoMoreThanFiveChecks(t *testing.T) {
	var arrived, finished atomic.Int32
	gate := make(chan struct{})
	options := bootstrap.Options()
	options.Users = []laravel.UserProvider{laravel.Users[models.User](gatedUsers{arrived: &arrived, gate: gate})}
	client := tests.NewApp(t, options)
	mailtest.New(client)
	user := client.Create(factories.User)

	var wg sync.WaitGroup
	for i := range 10 {
		browser := client.NewBrowser().WithIP(fmt.Sprintf("10.3.3.%d", i)).WithoutRedirects()
		wg.Go(func() {
			browser.Post("/entrar", url.Values{"email": {user.Email}, "password": {"errada123"}})
			finished.Add(1)
		})
	}
	// Every request is either held at the check or already refused.
	deadline := time.Now().Add(5 * time.Second)
	for arrived.Load()+finished.Load() < 10 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	checked := arrived.Load()
	close(gate)
	wg.Wait()

	if checked < 1 || checked > 5 {
		t.Errorf("%d of 10 parallel logins reached the password check, want 1 to 5", checked)
	}
	client.NewBrowser().WithIP("10.3.3.99").Post("/entrar", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertInvalidMessage("password", locked).AssertGuest()
}

// An IP whose window is full refuses the login without spending a slot of
// the e-mail it tried.
func TestARefusedIPDoesntBurnAnEmailSlot(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	// 20 logins in flight from one IP fill its window without locking it.
	for i := range 20 {
		if _, wait, err := identity.ThrottleLogin(fmt.Sprintf("pessoa%d@empresa.com.br", i), "10.5.5.5").Reserve(ctx); err != nil || wait > 0 {
			t.Fatalf("reservation %d: wait %v, err %v", i, wait, err)
		}
	}
	if _, wait, err := identity.ThrottleLogin("alvo@empresa.com.br", "10.5.5.5").Reserve(ctx); err != nil || wait == 0 {
		t.Fatalf("the full IP let the login through: wait %v, err %v", wait, err)
	}

	// The e-mail still has all 5 slots, from another IP.
	for i := range 5 {
		left, wait, err := identity.ThrottleLogin("alvo@empresa.com.br", "10.6.6.6").Reserve(ctx)
		if err != nil || wait > 0 || left != 4-i {
			t.Fatalf("e-mail reservation %d: left %d, wait %v, err %v", i, left, wait, err)
		}
	}
}
