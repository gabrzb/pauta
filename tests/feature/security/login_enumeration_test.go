package security_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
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
