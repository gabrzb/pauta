package security_test

import (
	"encoding/json"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/config"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/mails"
	"app/services/identity"
	"app/tests"
)

func TestLoggingInGivesTheSessionANewID(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)
	name := config.From(client.Context()).Session.Cookie

	// An attacker fixes the victim's session ID before the victim logs in.
	planted := client.Get("/entrar").Cookie(name).Value
	attacker := client.NewBrowser().WithCookie(name, planted)

	tests.LogIn(t, client, emails, &user)

	if client.Get("/onboarding/workspace").AssertOK().Cookie(name).Value == planted {
		t.Error("the session kept the ID it had before the login")
	}
	attacker.WithoutRedirects().Get("/onboarding/workspace").AssertRedirect("/entrar")
}

func TestResettingThePasswordGivesTheSessionANewID(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)
	name := config.From(client.Context()).Session.Cookie
	tests.LogIn(t, client, emails, &user)
	before := client.Get("/onboarding/workspace").Cookie(name).Value

	client.From("/recuperar-senha").Post("/recuperar-senha", url.Values{"email": {user.Email}})
	link, _ := url.Parse(emails.Queued[mails.ResetPassword]()[0].Mailable.Link)
	res := client.From(link.RequestURI()).Post("/redefinir-senha", url.Values{
		"token": {strings.TrimPrefix(link.Path, "/redefinir-senha/")}, "email": {user.Email},
		"password": {"nova-senha-1"}, "password_confirmation": {"nova-senha-1"},
	}).AssertFlash("reset", true)

	if res.Cookie(name).Value == before {
		t.Error("the session kept its ID through the password reset")
	}
	// The session that reset the password stays logged in; the others don't.
	client.Get("/onboarding/workspace").AssertOK().AssertAuthenticatedAs(&user)
}

func TestATamperedRememberCookieIsRejected(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)
	tests.LogIn(t, client, emails, &user)

	forged, _ := json.Marshal(map[string]string{"id": strconv.FormatInt(user.ID, 10), "token": "adivinhado", "fingerprint": "x"})
	client.NewBrowser().WithCookie("remember_web", string(forged)).WithoutRedirects().Get("/onboarding/workspace").AssertRedirect("/entrar")
}

func TestInvalidatingSessionsEndsOpenSessionsAndRememberCookies(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)
	remember := tests.LogIn(t, client, emails, &user).Cookie("remember_web").Value
	// A copy of the remember cookie, as on a second device whose session expired.
	laptop := client.NewBrowser().WithCookie("remember_web", remember)
	laptop.Get("/onboarding/workspace").AssertOK()

	if _, err := identity.InvalidateSessions(client.Context(), user.ID); err != nil {
		t.Fatal(err)
	}

	client.WithoutRedirects().Get("/onboarding/workspace").AssertRedirect("/entrar")
	laptop.WithoutRedirects().Get("/onboarding/workspace").AssertRedirect("/entrar")
	client.NewBrowser().WithCookie("remember_web", remember).WithoutRedirects().Get("/onboarding/workspace").AssertRedirect("/entrar")
}

func TestARemovedUserLosesTheSessionAndRememberCookie(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)
	remember := tests.LogIn(t, client, emails, &user).Cookie("remember_web").Value

	if err := model.Delete(client.Context(), &user); err != nil {
		t.Fatal(err)
	}

	client.WithoutRedirects().Get("/onboarding/workspace").AssertRedirect("/entrar")
	client.NewBrowser().WithCookie("remember_web", remember).WithoutRedirects().Get("/onboarding/workspace").AssertRedirect("/entrar")
}
