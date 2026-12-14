package security_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/tests"
)

// A wrong password, an unknown e-mail and a Google-only account (no password)
// answer alike, so the login form never tells who has an account. The hash is
// still checked for an unknown e-mail (auth.Validate's dummy bcrypt), so the
// time doesn't tell either.
func TestFailedLoginsDontRevealWhoHasAnAccount(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)
	googleOnly := client.Create(factories.User)
	if err := model.Update(client.Context(), &googleOnly, db.Values{"password": nil, "provider": "google", "provider_id": "g-1"}); err != nil {
		t.Fatal(err)
	}

	cases := []struct{ name, email, ip string }{
		{"wrong password", user.Email, "10.0.0.1"},
		{"unknown e-mail", "ninguem@empresa.com.br", "10.0.0.2"},
		{"google-only", googleOnly.Email, "10.0.0.3"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			client.NewBrowser().WithIP(c.ip).WithoutRedirects().Post("/entrar", url.Values{"email": {c.email}, "password": {"errada123"}}).
				AssertStatus(302).
				AssertInvalidMessage("password", "Senha incorreta. Restam 4 tentativas antes do bloqueio por 15 min.").
				AssertValid("email").
				AssertGuest()
		})
	}
	emails.AssertNothingSent()
}

// "Reenviar código" after a sign-up answers the same whether or not the
// e-mail already had an account: right away, after 60 s, and once the
// hourly cap of codes runs out.
func TestResendingASignUpCodeDoesntRevealWhoHasAnAccount(t *testing.T) {
	client := tests.New(t)
	mailtest.New(client)
	owner := client.Create(factories.User)

	signUp := func(email string) *laraveltest.Client {
		browser := client.NewBrowser()
		browser.WithoutRedirects().Post("/cadastro", url.Values{"name": {"Ana Souza"}, "email": {email}, "password": {"segredo-forte1"}}).
			AssertRedirect("/verificar")
		return browser
	}
	resend := func(browser *laraveltest.Client) string {
		errors := browser.From("/verificar").Post("/verificar/reenviar", nil).Prop[map[string]string]("errors")
		return errors["code"]
	}
	taken, free := signUp(owner.Email), signUp("nova@empresa.com.br")

	for step := range 11 {
		if a, b := resend(taken), resend(free); a != b {
			t.Fatalf("resend %d: taken e-mail got %q, free e-mail got %q", step, a, b)
		}
		client.Travel(61 * time.Second)
	}
}
