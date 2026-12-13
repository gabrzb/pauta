package security_test

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

func resetLink(t *testing.T, client *laraveltest.Client, emails *mailtest.Fake, user *models.User) (token, page string) {
	t.Helper()
	client.From("/recuperar-senha").Post("/recuperar-senha", url.Values{"email": {user.Email}})
	sent := emails.Queued[mails.ResetPassword]()
	link, _ := url.Parse(sent[len(sent)-1].Mailable.Link)

	return strings.TrimPrefix(link.Path, "/redefinir-senha/"), link.RequestURI()
}

func TestAResetTokenWorksOnce(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)
	token, page := resetLink(t, client, emails, &user)

	client.From(page).Post("/redefinir-senha", url.Values{"token": {token}, "email": {user.Email}, "password": {"nova-senha-1"}, "password_confirmation": {"nova-senha-1"}}).
		AssertFlash("reset", true)
	client.From(page).Post("/redefinir-senha", url.Values{"token": {token}, "email": {user.Email}, "password": {"outra-senha-2"}, "password_confirmation": {"outra-senha-2"}}).
		AssertInvalidMessage("password", "Este link expirou ou já foi usado. Peça um novo.")
	client.Get(page).AssertProp("valid", false)
}

func TestAResetTokenExpiresAfterAnHour(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)
	token, page := resetLink(t, client, emails, &user)

	client.Travel(time.Hour + time.Minute)
	client.From(page).Post("/redefinir-senha", url.Values{"token": {token}, "email": {user.Email}, "password": {"nova-senha-1"}, "password_confirmation": {"nova-senha-1"}}).
		AssertInvalidMessage("password", "Este link expirou ou já foi usado. Peça um novo.")
}

func TestAResetTokenDoesntServeAnotherEmail(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)
	victim := client.Create(factories.User)
	token, page := resetLink(t, client, emails, &user)

	client.From(page).Post("/redefinir-senha", url.Values{"token": {token}, "email": {victim.Email}, "password": {"nova-senha-1"}, "password_confirmation": {"nova-senha-1"}}).
		AssertInvalid("password")
	client.NewBrowser().Post("/entrar", url.Values{"email": {victim.Email}, "password": {"nova-senha-1"}}).AssertInvalid("password")
}
