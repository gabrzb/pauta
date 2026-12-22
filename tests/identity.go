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

func LastCode(t testing.TB, emails *mailtest.Fake) string {
	t.Helper()
	queued := emails.Queued[mails.Code]()
	if len(queued) == 0 {
		t.Fatal("no code was e-mailed")
	}

	return queued[len(queued)-1].Mailable.Code
}

func LogIn(t testing.TB, client *laraveltest.Client, emails *mailtest.Fake, user *models.User) *webtest.Response {
	t.Helper()
	client.WithoutRedirects().Post("/login", url.Values{"email": {user.Email}, "password": {"password"}, "remember": {"1"}}).AssertRedirect("/verify")
	return client.WithoutRedirects().Post("/verify", url.Values{"code": {LastCode(t, emails)}}).AssertAuthenticatedAs(user)
}
