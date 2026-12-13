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

func TestOneIPTryingManyEmailsIsBlocked(t *testing.T) {
	client := tests.New(t)
	mailtest.New(client)
	user := client.Create(factories.User)

	for i := range 5 {
		client.WithIP("10.1.1.1").Post("/entrar", url.Values{"email": {fmt.Sprintf("pessoa%d@empresa.com.br", i)}, "password": {"errada123"}})
	}
	client.WithIP("10.1.1.1").Post("/entrar", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertInvalidMessage("password", locked).AssertGuest()
	client.NewBrowser().WithIP("10.2.2.2").WithoutRedirects().Post("/entrar", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/verificar")
}

// The attempt is reserved before the password check, so a parallel burst runs
// at most 5 checks: with the right password in every request, at most 5 get
// past it, and the next one is refused.
func TestAParallelBurstGetsNoMoreThanFiveChecks(t *testing.T) {
	client := tests.New(t)
	mailtest.New(client)
	user := client.Create(factories.User)

	var wg sync.WaitGroup
	var checked atomic.Int32
	for range 10 {
		browser := client.NewBrowser().WithIP("10.3.3.3").WithoutRedirects()
		wg.Go(func() {
			res := browser.Post("/entrar", url.Values{"email": {user.Email}, "password": {"password"}})
			if res.Header.Get("Location") == "/verificar" {
				checked.Add(1)
			}
		})
	}
	wg.Wait()
	if n := checked.Load(); n > 5 || n == 0 {
		t.Errorf("%d of 10 parallel logins reached the password check, want 1 to 5", n)
	}

	client.NewBrowser().WithIP("10.3.3.3").Post("/entrar", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertInvalid("password").AssertGuest()
}
