package security_test

import (
	"testing"

	"go.laravel.com/auth/social"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/tests"
)

func TestGoogleLinksAnExistingAccountOnlyThroughAVerifiedEmail(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	unverified := client.FakeSocial(social.Google, &social.Profile{ID: "g-1", Email: user.Email, EmailVerified: false})
	unverified.Get("/auth/google/callback").
		AssertInertia("Auth/Login").
		AssertFlash("error", "Não conseguimos confirmar seu e-mail com o Google. Entre com e-mail e senha.").
		AssertGuest()
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "provider_id": nil})

	verified := client.NewBrowser().FakeSocial(social.Google, &social.Profile{ID: "g-1", Email: user.Email, EmailVerified: true})
	verified.WithoutRedirects().Get("/auth/google/callback").AssertRedirect("/onboarding/workspace").AssertAuthenticatedAs(&user)
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "provider": "google", "provider_id": "g-1"})
}

func TestGoogleRemovesThePasswordOfAnUnverifiedAccountItTakesOver(t *testing.T) {
	client := tests.New(t)
	squatter := client.Create(factories.User.State(factories.Unverified))

	client.FakeSocial(social.Google, &social.Profile{ID: "g-1", Email: squatter.Email, EmailVerified: true}).
		WithoutRedirects().Get("/auth/google/callback").AssertRedirect("/onboarding/workspace")

	client.AssertDatabaseHas("users", db.Values{"id": squatter.ID, "password": nil})
}

func TestTheOAuthStateIsChecked(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"GOOGLE_CLIENT_ID": "id", "GOOGLE_CLIENT_SECRET": "secret"}))

	client.Get("/auth/google/callback?state=forjado&code=abc").AssertForbidden().AssertGuest()
	client.AssertDatabaseEmpty("users")
}
