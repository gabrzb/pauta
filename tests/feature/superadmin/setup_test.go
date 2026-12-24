package superadmin_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

const setupToken = "token-da-instalacao"

func newInstall(t *testing.T) *laraveltest.Client {
	return tests.New(t, laraveltest.Env(map[string]string{"SETUP_TOKEN": setupToken}))
}

func account(email string) url.Values {
	return url.Values{"name": {"Rita Lopes"}, "email": {email}, "password": {"senha-forte"}}
}

func TestSetupOpensOnlyWithTheInstallsToken(t *testing.T) {
	client := newInstall(t)

	client.Get("/setup").AssertNotFound()
	client.Get("/setup?token=errado").AssertNotFound()
	client.Post("/setup", account("rita@conversa.app")).AssertNotFound()
	client.AssertDatabaseCount("users", 0)

	client.WithoutRedirects().Get("/setup?token=" + setupToken).AssertRedirect("/setup")
	client.Get("/setup").AssertInertia("Setup").AssertProp("step", "account")
	client.NewBrowser().Get("/setup").AssertNotFound()
}

func TestWithoutATokenConfiguredSetupStaysClosed(t *testing.T) {
	client := tests.New(t)

	client.Get("/setup").AssertNotFound()
	client.Get("/setup?token=").AssertNotFound()
}

func TestTheSetupGoesFromNothingToAWorkingSuperadmin(t *testing.T) {
	client := newInstall(t)
	server, received := smtpServer(t)
	client.Get("/setup?token=" + setupToken)
	step := func(want string) {
		t.Helper()
		client.Get("/setup").AssertOK().AssertProp("step", want)
	}

	client.WithoutRedirects().Put("/setup", nil).AssertRedirect("/login")
	client.From("/setup").Post("/setup", url.Values{"name": {"Rita"}, "email": {"rita@conversa.app"}, "password": {"senha-forte"}}).AssertInvalid("name")
	client.From("/setup").Post("/setup", account("Rita@errado.app")).AssertOK().AssertProp("step", "mail").AssertProp("email", "rita@errado.app")
	client.Post("/setup", account("outra@conversa.app"))
	client.AssertDatabaseCount("users", 1)
	client.WithoutRedirects().Put("/setup", nil).AssertRedirect("/setup")

	client.From("/setup").PutJSON("/superadmin/mail", map[string]any{"host": "127.0.0.1", "port": server, "username": "", "password": "", "from": "oi@conversa.app"}).
		AssertOK().AssertProp("step", "confirm")
	next(t, received)
	client.Get("/setup?etapa=servidor").AssertProp("step", "mail")
	client.Get("/setup?etapa=workspace").AssertProp("step", "confirm")

	emails := mailtest.New(client)
	client.From("/setup").Post("/setup/code", url.Values{"email": {"rita@errado.app"}}).AssertOK()
	old := tests.LastCode(t, emails)
	client.From("/setup").Post("/setup/code", url.Values{"email": {"rita@errado.app"}}).AssertInvalidMessage("email", "Aguarde 60 s para pedir outro código.")
	client.From("/setup").Post("/setup/code", url.Values{"email": {"rita@conversa.app"}}).AssertOK().AssertProp("email", "rita@conversa.app")
	code := tests.LastCode(t, emails)
	client.From("/setup").Put("/setup/code", url.Values{"code": {old}}).AssertInvalid("code")
	client.From("/setup").Put("/setup/code", url.Values{"code": {code}}).AssertOK().AssertProp("step", "key")

	client.WithoutRedirects().Put("/setup", nil).AssertRedirect("/setup")
	client.Post("/setup/key", nil).AssertOK().AssertProp("step", "ready")
	client.Get("/setup?etapa=aparencia").AssertProp("step", "aparencia")
	client.Get("/setup?etapa=workspace").AssertProp("step", "workspace")
	step("ready")

	client.WithoutRedirects().Put("/setup", nil).AssertRedirect("/superadmin")
	client.Get("/superadmin/history").AssertProp("lines.data.0.description", "Concluiu a instalação").
		AssertProp("lines.data.0.actor", "Rita Lopes")
	client.Get("/setup").AssertNotFound()
	client.NewBrowser().Get("/setup?token=" + setupToken).AssertNotFound()
}

func TestTheLinkPicksTheSetupUpInAnotherBrowser(t *testing.T) {
	client := newInstall(t)
	client.Get("/setup?token=" + setupToken)
	client.Post("/setup", account("rita@conversa.app"))
	rita, err := model.Query[models.User]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	phone := client.NewBrowser()
	phone.Get("/setup?token="+setupToken).AssertInertia("Setup").AssertProp("step", "mail").AssertAuthenticatedAs(&rita)
}

func TestTheSuperadminsEmailCantBeSomeoneElses(t *testing.T) {
	client := newInstall(t)
	taken := client.Create(factories.User)
	client.Get("/setup?token=" + setupToken)

	client.From("/setup").Post("/setup", account(strings.ToUpper(taken.Email))).AssertInvalid("email")
	client.Post("/setup", account("rita@conversa.app"))
	client.From("/setup").Post("/setup/code", url.Values{"email": {taken.Email}}).AssertInvalid("email")
	client.AssertDatabaseHas("users", db.Values{"email": "rita@conversa.app", "superadmin": true})
	client.AssertDatabaseHas("users", db.Values{"email": taken.Email, "superadmin": false})
}
