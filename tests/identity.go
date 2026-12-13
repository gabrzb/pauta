package tests

import (
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/webtest"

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
// with "Manter conectado" checked, confirming the new-device code, so client
// holds a real session and a remember cookie. It returns
// the last response, which sets the remember cookie and redirects.
func LogIn(t testing.TB, client *laraveltest.Client, emails *mailtest.Fake, user *models.User) *webtest.Response {
	t.Helper()
	client.WithoutRedirects().Post("/entrar", url.Values{"email": {user.Email}, "password": {"password"}, "remember": {"1"}}).AssertRedirect("/verificar")
	return client.WithoutRedirects().Post("/verificar", url.Values{"code": {LastCode(t, emails)}}).AssertAuthenticatedAs(user)
}
