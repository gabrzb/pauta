package feature_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestTheRootRedirectsToTheLoginPage(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertInertia("Auth/Login")
}

func TestTheLoginPageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/entrar").AssertOK().AssertInertia("Auth/Login").AssertTitle("Entrar no seu workspace · Pauta").AssertProp("auth.user", nil)
}

func TestWorkspacePagesRenderForSignedInUsers(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	tests.Workspace(t, client, &user, "Atlas")

	client.ActingAs(&user).
		Get("/w/atlas/atividade").
		AssertOK().
		AssertInertia("Messaging/Activity").
		AssertProp("auth.user.email", user.Email).
		AssertPropMissing("auth.user.password")
}

func TestLoggingOutEndsTheSession(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).WithoutRedirects().Post("/sair", nil).AssertRedirect("/entrar").AssertGuest()
}
