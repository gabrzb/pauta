package security_test

import (
	"encoding/base32"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/auth/social"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/mails"
	"app/models"
	"app/services/identity"
	"app/services/people"
	"app/tests"
)

const lastMethod = "Mantenha pelo menos um tipo de confirmação ativo."

func TestTOTPMatchesTheRFC(t *testing.T) {
	secret := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString([]byte("12345678901234567890"))
	// RFC 6238, appendix B, SHA-1, cut to 6 digits.
	for at, want := range map[int64]string{59: "287082", 1111111109: "081804", 2000000000: "279037"} {
		if got, err := identity.TOTP(secret, at/30); err != nil || got != want {
			t.Errorf("TOTP at %d = %s, %v; want %s", at, got, err, want)
		}
	}
}

func TestAdministratorsConfirmEveryLogin(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	owner := client.Create(factories.User)
	ws := tests.Workspace(t, client, &owner, "Atlas")
	admin, _ := tests.Member(t, client, ws, models.RoleAdmin)
	root := client.Create(factories.User.State(factories.Superadmin))
	member, _ := tests.Member(t, client, ws, models.RoleMember)

	for _, user := range []*models.User{&owner, &admin, &root} {
		browser := client.NewBrowser()
		tests.LogIn(t, browser, emails, user)
		browser.WithoutRedirects().Post("/logout", nil)
		// The device is trusted by now, and still the password isn't enough.
		browser.WithoutRedirects().Post("/login", login(user)).AssertRedirect("/verify").AssertGuest()
	}

	browser := client.NewBrowser()
	tests.LogIn(t, browser, emails, &member)
	browser.WithoutRedirects().Post("/logout", nil)
	browser.WithoutRedirects().Post("/login", login(&member)).AssertRedirect("/w/atlas").AssertAuthenticatedAs(&member)
}

func TestLoggingInWithTheAuthenticator(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)
	secret := enableAuthenticator(t, client, &user)
	client.Travel(time.Minute)

	browser := client.NewBrowser()
	browser.WithoutRedirects().Post("/login", login(&user)).AssertRedirect("/verify")
	browser.Get("/verify").AssertProp("methods", []any{"authenticator", "email"}).AssertProp("method", "authenticator").AssertProp("emailed", false)
	emails.AssertNotSent[mails.Code]()
	code := totp(t, client, secret)
	browser.Post("/verify", step("key", "AAAAA-AAAAA-AAAAA-AAAAA")).AssertInvalid("code").AssertGuest()
	browser.WithoutRedirects().Post("/verify", step("authenticator", code)).AssertRedirect("/home").AssertAuthenticatedAs(&user)

	// The same code doesn't open a second session.
	other := client.NewBrowser()
	other.WithoutRedirects().Post("/login", login(&user)).AssertRedirect("/verify")
	other.Post("/verify", step("authenticator", code)).AssertInvalid("code").AssertGuest()

	// Switching to e-mail sends the code at once.
	other.From("/verify").Post("/verify/resend", nil).AssertFlash("resent", true).AssertProp("emailed", true)
	other.WithoutRedirects().Post("/verify", step("email", tests.LastCode(t, emails))).AssertAuthenticatedAs(&user)
}

func TestLoggingInWithTheKey(t *testing.T) {
	client := tests.New(t)
	mailtest.New(client)
	user := client.Create(factories.User)
	settings := client.ActingAs(&user).From("/home")
	old := settings.Post("/security/key", password()).AssertValid().Flash[string]("key")
	key := settings.Post("/security/key", password()).AssertValid().Flash[string]("key")
	client.AssertDatabaseMissing("users", db.Values{"login_key_hash": key})

	browser := client.NewBrowser()
	browser.WithoutRedirects().Post("/login", login(&user)).AssertRedirect("/verify")
	browser.Post("/verify", step("key", old)).AssertInvalidMessage("code", "Chave incorreta. Confira e tente de novo.").AssertGuest()
	typed := key[:5] + " " + key[6:11] + key[12:17] + key[18:]
	browser.WithoutRedirects().Post("/verify", step("key", typed)).AssertRedirect("/home").AssertAuthenticatedAs(&user)
}

func TestTriesOfTheSecondStepAreLimited(t *testing.T) {
	client := tests.New(t)
	mailtest.New(client)
	user := client.Create(factories.User)
	secret := enableAuthenticator(t, client, &user)
	client.Travel(time.Minute)
	browser := client.NewBrowser()
	browser.WithoutRedirects().Post("/login", login(&user)).AssertRedirect("/verify")
	code := totp(t, client, secret)
	wrong := "000000"
	if code == wrong {
		wrong = "111111"
	}
	for range 5 {
		browser.Post("/verify", step("authenticator", wrong)).AssertInvalid("code")
	}

	browser.Post("/verify", step("authenticator", code)).AssertInvalid("code").AssertGuest()
}

func TestAMethodThatIsOffDoesntLogIn(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)
	secret := enableAuthenticator(t, client, &user)
	turnOffEmail(t, client, &user)

	browser := client.NewBrowser()
	browser.WithoutRedirects().Post("/login", login(&user)).AssertRedirect("/verify")
	browser.Get("/verify").AssertProp("methods", []any{"authenticator"})
	browser.From("/verify").Post("/verify/resend", nil).AssertInvalid("code")
	browser.Post("/verify", step("email", "123456")).AssertInvalid("code").AssertGuest()
	emails.AssertNotSent[mails.Code]()

	// One turned off halfway through a login no longer finishes it.
	client.ActingAs(&user).Put("/security/email", url.Values{"enabled": {"1"}, "current_password": {"password"}}).AssertValid()
	client.ActingAs(&user).DeleteJSON("/security/authenticator", map[string]string{"current_password": "password"}).AssertValid().AssertFlash("success", "Autenticador removido")
	client.Travel(time.Minute)
	browser.Post("/verify", step("authenticator", totp(t, client, secret))).AssertInvalid("code").AssertGuest()
}

func TestAnAccountKeepsAtLeastOneMethod(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	settings := client.ActingAs(&user).From("/home")
	off := url.Values{"enabled": {"0"}, "current_password": {"password"}}

	settings.Put("/security/email", off).AssertInvalidMessage("method", lastMethod)
	settings.Post("/security/key", password()).AssertValid()
	settings.Put("/security/email", off).AssertValid()
	settings.DeleteJSON("/security/key", map[string]string{"current_password": "password"}).AssertInvalidMessage("method", lastMethod)
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "two_factor_email": false})
	client.AssertDatabaseMissing("users", db.Values{"id": user.ID, "login_key_hash": nil})
}

func TestChangingTheMethodsAsksForThePassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	settings := client.ActingAs(&user).From("/home")
	wrong := map[string]any{"current_password": "errada123", "enabled": false}
	const message = "Senha incorreta."

	settings.PutJSON("/security/email", wrong).AssertInvalidMessage("current_password", message)
	settings.PostJSON("/security/authenticator", wrong).AssertInvalidMessage("current_password", message)
	settings.DeleteJSON("/security/authenticator", wrong).AssertInvalidMessage("current_password", message)
	settings.PostJSON("/security/key", wrong).AssertInvalidMessage("current_password", message)
	settings.DeleteJSON("/security/key", wrong).AssertInvalidMessage("current_password", message)
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "login_key_hash": nil, "totp_secret": nil, "two_factor_email": true})

	// Someone who only uses Google has no password to type.
	google := client.Create(factories.User, func(u *models.User) { u.Password = nil })
	client.ActingAs(&google).From("/home").Post("/security/key", nil).AssertValid()
}

func TestGoogleAloneDoesntReplaceTheMethodsOfAnAccountWithoutEmail(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	google := func() *laraveltest.Client {
		return client.NewBrowser().FakeSocial(social.Google, &social.Profile{ID: "g-1", Email: user.Email, EmailVerified: true}).WithoutRedirects()
	}
	enableAuthenticator(t, client, &user)
	google().Get("/auth/google/callback").AssertRedirect("/home").AssertAuthenticatedAs(&user)

	turnOffEmail(t, client, &user)
	google().Get("/auth/google/callback").AssertRedirect("/verify").AssertGuest()
}

func TestAnAccessCodeAloneDoesntReplaceTheMethodsOfAnAccountWithoutEmail(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	ana := client.Create(factories.User)
	tests.Workspace(t, client, &ana, "Atlas")
	lines := []people.NewEmployee{
		{Name: "Roberto Nunes", EmployeeNumber: "20431", Email: "roberto@gmail.com"},
		{Name: "Diego Martins", EmployeeNumber: "19554", Email: "diego@gmail.com"},
	}
	for i, code := range tests.Employees(t, client, emails, &ana, "atlas", 0, lines...) {
		user, err := model.Query[models.User]().WhereEq("email", lines[i].Email).First(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		if err := model.Update(client.Context(), &user, db.Values{"two_factor_email": false, "login_key_hash": "x"}); err != nil {
			t.Fatal(err)
		}
		browser := client.NewBrowser().WithoutRedirects()
		if i == 0 {
			// With a password already set, the code goes straight to the step.
			if err := model.Update(client.Context(), &user, db.Values{"password": *ana.Password}); err != nil {
				t.Fatal(err)
			}
			browser.Post("/login/code", url.Values{"code": {code}}).AssertRedirect("/verify").AssertGuest()
			continue
		}
		browser.Post("/login/code", url.Values{"code": {code}}).AssertRedirect("/login/code/password")
		browser.Post("/login/code/password", url.Values{"password": {"senha-forte-1"}, "password_confirmation": {"senha-forte-1"}}).
			AssertRedirect("/verify").AssertGuest()
	}
}

func TestTheSecurityPagesShowWhatIsOn(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	tests.Workspace(t, client, &owner, "Atlas")
	root := client.Create(factories.User.State(factories.Superadmin))
	want := map[string]any{"email": true, "authenticator": false, "key": false, "password": true}

	client.ActingAs(&owner).Get("/w/atlas/preferences").AssertInertia("Notifications/Preferences").AssertProp("security", want)
	client.ActingAs(&root).Get("/superadmin/security").AssertInertia("Superadmin/Security").AssertProp("security", want)
	client.ActingAs(&owner).Get("/superadmin/security").AssertForbidden()
}

func login(user *models.User) url.Values {
	return url.Values{"email": {user.Email}, "password": {"password"}}
}

func password() url.Values { return url.Values{"current_password": {"password"}} }

func step(method, code string) url.Values { return url.Values{"method": {method}, "code": {code}} }

func totp(t *testing.T, client *laraveltest.Client, secret string) string {
	t.Helper()
	code, err := identity.TOTP(secret, date.Now(client.Context()).Unix()/30)
	if err != nil {
		t.Fatal(err)
	}

	return code
}

// enableAuthenticator sets the authenticator up as the security page does, and returns its secret.
func enableAuthenticator(t *testing.T, client *laraveltest.Client, user *models.User) string {
	t.Helper()
	browser := client.NewBrowser().ActingAs(user).From("/home")
	res := browser.Post("/security/authenticator", password()).AssertValid()
	secret := res.Flash[string]("authenticator.secret")
	browser.Put("/security/authenticator", url.Values{"code": {"abc"}}).AssertInvalid("code")
	browser.Put("/security/authenticator", url.Values{"code": {totp(t, client, secret)}}).AssertValid()
	client.AssertDatabaseMissing("users", db.Values{"id": user.ID, "totp_secret": nil})
	client.AssertDatabaseMissing("users", db.Values{"id": user.ID, "totp_secret": secret})

	return secret
}

func turnOffEmail(t *testing.T, client *laraveltest.Client, user *models.User) {
	t.Helper()
	client.NewBrowser().ActingAs(user).From("/home").Put("/security/email", url.Values{"enabled": {"0"}, "current_password": {"password"}}).AssertValid()
}
