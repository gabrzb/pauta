package tests

import (
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"

	"app/mails"
	"app/models"
)

// LastCode returns the last 6-digit code e-mailed.
func LastCode(t testing.TB, emails *mailtest.Fake) string {
	t.Helper()
	queued := emails.Queued[mails.Code]()
	if len(queued) == 0 {
		t.Fatal("no code was e-mailed")
	}

	return queued[len(queued)-1].Mailable.Code
}

// LogIn goes through the whole login of a factory user (password "password"),
// confirming the new-device code, so client holds a real session.
func LogIn(t testing.TB, client *laraveltest.Client, emails *mailtest.Fake, user *models.User) {
	t.Helper()
	client.WithoutRedirects().Post("/entrar", url.Values{"email": {user.Email}, "password": {"password"}}).AssertRedirect("/verificar")
	client.WithoutRedirects().Post("/verificar", url.Values{"code": {LastCode(t, emails)}}).AssertRedirect("/onboarding/workspace")
}
