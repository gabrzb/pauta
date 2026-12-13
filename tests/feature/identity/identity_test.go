package identity_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/auth/social"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/mails"
	"app/tests"
)

func TestSigningUpVerifiesTheEmailWithACode(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	guest := client.WithoutRedirects()

	guest.Post("/cadastro", url.Values{"name": {"Ana  Souza"}, "email": {" Ana@Empresa.com.br"}, "password": {"segredo-forte1"}}).
		AssertRedirect("/verificar")
	client.Get("/verificar").AssertOK().AssertInertia("Auth/Verify").AssertProp("email", "ana@empresa.com.br")
	emails.AssertQueued(func(m mails.Code, email mail.QueuedEmail) bool {
		return !m.NewDevice && email.HasTo("ana@empresa.com.br")
	})
	client.Get("/onboarding/workspace").AssertGuest()

	guest.Post("/verificar", url.Values{"code": {tests.LastCode(t, emails)}}).
		AssertRedirect("/onboarding/workspace").
		AssertCookieMissing("remember_web")

	client.Get("/onboarding/workspace").AssertOK().AssertInertia("Workspaces/Create").AssertProp("auth.user.name", "Ana Souza")
	client.AssertDatabaseCount("trusted_devices", 1)
	client.AssertDatabaseMissing("users", db.Values{"email": "ana@empresa.com.br", "email_verified_at": nil})
}

func TestSignUpValidationUsesThePrototypeTexts(t *testing.T) {
	client := tests.New(t)

	client.Post("/cadastro", url.Values{"name": {"Ana"}, "email": {"ana@empresa.com.br"}, "password": {"segredo-forte1"}}).
		AssertInvalidMessage("name", "Informe nome e sobrenome.")
	client.Post("/cadastro", url.Values{"name": {"Ana Souza"}, "email": {"ana"}, "password": {"curta"}}).
		AssertInvalidMessage("email", "Digite um e-mail válido.").
		AssertInvalidMessage("password", "Use pelo menos 8 caracteres.")
}

func TestSigningUpWithATakenEmailLooksTheSameAndWarnsTheOwner(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	owner := client.Create(factories.User)

	client.WithoutRedirects().Post("/cadastro", url.Values{"name": {"Outra Pessoa"}, "email": {owner.Email}, "password": {"outra-senha1"}}).
		AssertRedirect("/verificar")

	emails.AssertNotSent[mails.Code]()
	emails.AssertQueued(func(_ mails.AccountExists, email mail.QueuedEmail) bool { return email.HasTo(owner.Email) })
	client.AssertDatabaseCount("users", 1)
	client.Post("/verificar", url.Values{"code": {"123456"}}).AssertInvalidMessage("code", "Código incorreto ou expirado. Confira o último e-mail.")
}

func TestANewDeviceAsksForACodeOnlyTheFirstTime(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)

	tests.LogIn(t, client, emails, &user)
	emails.AssertQueued(func(m mails.Code, email mail.QueuedEmail) bool { return m.NewDevice && email.HasTo(user.Email) })

	client.WithoutRedirects().Post("/sair", nil).AssertRedirect("/entrar")
	client.WithoutRedirects().Post("/entrar", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/onboarding/workspace").
		AssertAuthenticatedAs(&user)
	emails.AssertQueuedTimes[mails.Code](1)

	// Another browser has no device cookie: it gets a code again.
	other := client.NewBrowser()
	other.WithoutRedirects().Post("/entrar", url.Values{"email": {user.Email}, "password": {"password"}}).AssertRedirect("/verificar").AssertGuest()
	emails.AssertQueuedTimes[mails.Code](2)
}

func TestAWrongPasswordSaysHowManyTriesAreLeft(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/entrar", url.Values{"email": {user.Email}, "password": {"errada123"}}).
		AssertInvalidMessage("password", "Senha incorreta. Restam 4 tentativas antes do bloqueio por 15 min.").
		AssertGuest()
	client.Post("/entrar", url.Values{"email": {user.Email}, "password": {"curta"}}).
		AssertInvalidMessage("password", "A senha tem pelo menos 8 caracteres.")
}

func TestUnverifiedUsersConfirmTheirEmailWhenTheyLogIn(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User.State(factories.Unverified))

	client.WithoutRedirects().Post("/entrar", url.Values{"email": {user.Email}, "password": {"password"}}).AssertRedirect("/verificar").AssertGuest()
	client.WithoutRedirects().Post("/verificar", url.Values{"code": {tests.LastCode(t, emails)}}).AssertRedirect("/onboarding/workspace").AssertAuthenticatedAs(&user)
	client.AssertDatabaseMissing("users", db.Values{"id": user.ID, "email_verified_at": nil})
}

func TestCodesCanBeResentEverySixtySeconds(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)
	client.WithoutRedirects().Post("/entrar", url.Values{"email": {user.Email}, "password": {"password"}})
	first := tests.LastCode(t, emails)

	client.From("/verificar").Post("/verificar/reenviar", nil).AssertInvalidMessage("code", "Aguarde 60 s para pedir outro código.")
	emails.AssertQueuedTimes[mails.Code](1)

	client.Travel(61 * time.Second)
	client.From("/verificar").Post("/verificar/reenviar", nil).AssertInertia("Auth/Verify").AssertFlash("resent", true)
	emails.AssertQueuedTimes[mails.Code](2)

	// The new code replaced the first one.
	client.Post("/verificar", url.Values{"code": {first}}).AssertInvalid("code").AssertGuest()
	client.WithoutRedirects().Post("/verificar", url.Values{"code": {tests.LastCode(t, emails)}}).AssertAuthenticatedAs(&user)
}

func TestPasswordResetLogsOutTheOtherSessions(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)
	tests.LogIn(t, client, emails, &user)
	client.Get("/onboarding/workspace").AssertOK()

	other := client.NewBrowser()
	other.From("/recuperar-senha").Post("/recuperar-senha", url.Values{"email": {user.Email}}).
		AssertInertia("Auth/Forgot").AssertFlash("sent", user.Email)
	link := emails.Queued[mails.ResetPassword]()[0].Mailable.Link
	parsed, _ := url.Parse(link)
	token := strings.TrimPrefix(parsed.Path, "/redefinir-senha/")

	other.Get(parsed.RequestURI()).AssertOK().AssertInertia("Auth/ResetPassword").AssertProp("valid", true)
	other.From(parsed.RequestURI()).Post("/redefinir-senha", url.Values{
		"token": {token}, "email": {user.Email}, "password": {"password"}, "password_confirmation": {"password"},
	}).AssertInvalidMessage("password", "Use uma senha diferente da anterior.")
	other.From(parsed.RequestURI()).Post("/redefinir-senha", url.Values{
		"token": {token}, "email": {user.Email}, "password": {"nova-senha-1"}, "password_confirmation": {"outra-senha"},
	}).AssertInvalidMessage("password", "As senhas não conferem.")
	other.From(parsed.RequestURI()).Post("/redefinir-senha", url.Values{
		"token": {token}, "email": {user.Email}, "password": {"nova-senha-1"}, "password_confirmation": {"nova-senha-1"},
	}).AssertOK().AssertInertia("Auth/ResetPassword").AssertFlash("reset", true)

	client.WithoutRedirects().Get("/onboarding/workspace").AssertRedirect("/entrar")
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "session_epoch": 1})
}

func TestResetLinksForUnknownEmailsAnswerTheSame(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)

	client.From("/recuperar-senha").Post("/recuperar-senha", url.Values{"email": {"ninguem@empresa.com.br"}}).
		AssertInertia("Auth/Forgot").AssertFlash("sent", "ninguem@empresa.com.br")
	emails.AssertNothingSent()
}

func TestTheGoogleButtonShowsOnlyWhenConfigured(t *testing.T) {
	tests.New(t).Get("/entrar").AssertProp("google", false)
	tests.New(t, laraveltest.Env(map[string]string{"GOOGLE_CLIENT_ID": "id", "GOOGLE_CLIENT_SECRET": "secret"})).
		Get("/entrar").AssertProp("google", true)
}

func TestPeopleCanSignUpWithGoogle(t *testing.T) {
	client := tests.New(t)
	google := client.FakeSocial(social.Google, &social.Profile{ID: "g-1", Name: "Ana Souza", Email: "ana@empresa.com.br", EmailVerified: true})

	google.WithoutRedirects().Get("/auth/google/callback").AssertRedirect("/onboarding/workspace")

	client.Get("/onboarding/workspace").AssertOK().AssertProp("auth.user.email", "ana@empresa.com.br")
	client.AssertDatabaseHas("users", db.Values{"email": "ana@empresa.com.br", "provider": "google", "provider_id": "g-1", "password": nil})
}

func TestCancellingGoogleGoesBackToTheLoginPage(t *testing.T) {
	client := tests.New(t)

	client.FakeSocialDenied(social.Google).WithoutRedirects().Get("/auth/google/callback").AssertRedirect("/entrar")
}

func TestLoggingOutForgetsTheRememberCookie(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)
	tests.LogIn(t, client, emails, &user)

	client.WithoutRedirects().Post("/sair", nil).AssertRedirect("/entrar").AssertCookieExpired("remember_web").AssertGuest()
	client.WithoutRedirects().Get("/onboarding/workspace").AssertRedirect("/entrar")
}

func TestRememberMeSurvivesTheDeviceCodeStep(t *testing.T) {
	for _, remember := range []bool{true, false} {
		t.Run(fmt.Sprint("remember=", remember), func(t *testing.T) {
			client := tests.New(t)
			emails := mailtest.New(client)
			user := client.Create(factories.User)
			form := url.Values{"email": {user.Email}, "password": {"password"}}
			if remember {
				form.Set("remember", "1")
			}

			client.WithoutRedirects().Post("/entrar", form).AssertRedirect("/verificar").AssertCookieMissing("remember_web")
			res := client.WithoutRedirects().Post("/verificar", url.Values{"code": {tests.LastCode(t, emails)}}).AssertAuthenticatedAs(&user)
			assertRemembered(t, res, remember)

			// A trusted device logs in straight away, with the box as it is now.
			client.WithoutRedirects().Post("/sair", nil)
			res = client.WithoutRedirects().Post("/entrar", form).AssertRedirect("/onboarding/workspace")
			assertRemembered(t, res, remember)
		})
	}
}

func TestRememberMeSurvivesTheGoogleRoundTrip(t *testing.T) {
	for _, remember := range []bool{true, false} {
		t.Run(fmt.Sprint("remember=", remember), func(t *testing.T) {
			client := tests.New(t)
			google := client.FakeSocial(social.Google, &social.Profile{ID: "g-1", Email: "ana@empresa.com.br", EmailVerified: true})
			redirect := "/auth/google/redirect"
			if remember {
				redirect += "?remember=1"
			}

			google.WithoutRedirects().Get(redirect).AssertRedirectContains("social.fake")
			res := google.WithoutRedirects().Get("/auth/google/callback").AssertRedirect("/onboarding/workspace")
			assertRemembered(t, res, remember)
		})
	}
}

func assertRemembered(t *testing.T, res *webtest.Response, remember bool) {
	t.Helper()
	if remember {
		res.AssertCookiePresent("remember_web")
	} else {
		res.AssertCookieMissing("remember_web")
	}
}
