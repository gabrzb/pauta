package security_test

import (
	"fmt"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go.laravel.com/mailtest"

	"app/database/factories"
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

// The slot is reserved before the password check, so a parallel burst of
// wrong passwords runs at most 5 checks for one account, and the right
// password is locked out afterwards.
func TestAParallelBurstGetsNoMoreThanFiveChecks(t *testing.T) {
	client := tests.New(t)
	mailtest.New(client)
	user := client.Create(factories.User)

	var wg sync.WaitGroup
	var wrong atomic.Int32
	for i := range 10 {
		browser := client.NewBrowser().WithIP(fmt.Sprintf("10.3.3.%d", i))
		wg.Go(func() {
			errors := browser.From("/entrar").Post("/entrar", url.Values{"email": {user.Email}, "password": {"errada123"}}).
				Prop[map[string]string]("errors")
			if strings.HasPrefix(errors["password"], "Senha incorreta.") {
				wrong.Add(1)
			}
		})
	}
	wg.Wait()
	// The 5th check answers with the lockout itself, so at most 4 say "Senha incorreta".
	if n := wrong.Load(); n > 4 {
		t.Errorf("%d of 10 parallel logins reached the password check and got \"Senha incorreta\"", n)
	}

	client.NewBrowser().WithIP("10.3.3.99").Post("/entrar", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertInvalidMessage("password", locked).AssertGuest()
}
