package security_test

import (
	"encoding/base32"
	"net/url"
	"slices"
	"testing"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/schema"

	"app/database/factories"
	"app/database/migrations"
	"app/mails"
	"app/models"
	"app/services/people"
	"app/tests"
)

const lastMethod = "Mantenha pelo menos um tipo de confirmação ativo."

func TestAdministratorsConfirmEveryLogin(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	owner := client.Create(factories.User)
	ws := tests.Workspace(t, client, &owner, "Atlas")
	admin, _ := tests.Member(t, client, ws, models.RoleAdmin)
	root := client.Create(factories.User.State(factories.Superadmin))
	member, _ := tests.Member(t, client, ws, models.RoleMember)
	lead, _ := tests.Member(t, client, ws, models.RoleMember)
	client.ActingAs(&owner).PostJSON("/w/atlas/admin/groups", map[string]any{
		"name": "Coordenação", "profile": "admin", "user_ids": []int64{lead.ID},
	}).AssertValid()

	for _, user := range []*models.User{&owner, &admin, &root, &lead} {
		browser := client.NewBrowser()
		tests.LogIn(t, browser, emails, user)
		browser.WithoutRedirects().Post("/logout", nil)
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
	authenticator := enableAuthenticator(t, client, &user)
	client.Travel(time.Minute)

	browser := client.NewBrowser()
	browser.WithoutRedirects().Post("/login", login(&user)).AssertRedirect("/verify")
	browser.Get("/verify").AssertProp("methods", []any{"authenticator", "email", "recovery"}).AssertProp("method", "authenticator").AssertProp("emailed", false)
	emails.AssertNotSent[mails.Code]()
	code := authenticator.CurrentCode(client.Context())
	browser.Post("/verify", step("key", "AAAAA-AAAAA-AAAAA-AAAAA")).AssertInvalid("code").AssertGuest()
	browser.WithoutRedirects().Post("/verify", step("authenticator", code)).AssertRedirect("/home").AssertAuthenticatedAs(&user)

	other := client.NewBrowser()
	other.WithoutRedirects().Post("/login", login(&user)).AssertRedirect("/verify")
	other.Post("/verify", step("authenticator", code)).AssertInvalid("code").AssertGuest()

	other.From("/verify").Post("/verify/resend", nil).AssertFlash("resent", true).AssertProp("emailed", true)
	other.WithoutRedirects().Post("/verify", step("email", tests.LastCode(t, emails))).AssertAuthenticatedAs(&user)
}

func TestEachRecoveryCodeLogsInOnce(t *testing.T) {
	client := tests.New(t)
	mailtest.New(client)
	user := client.Create(factories.User)
	codes := enableAuthenticator(t, client, &user).RecoveryCodes()

	browser := client.NewBrowser()
	browser.WithoutRedirects().Post("/login", login(&user)).AssertRedirect("/verify")
	browser.WithoutRedirects().Post("/verify", step("recovery", codes[0])).AssertRedirect("/home").AssertAuthenticatedAs(&user)

	other := client.NewBrowser()
	other.WithoutRedirects().Post("/login", login(&user)).AssertRedirect("/verify")
	other.Post("/verify", step("recovery", codes[0])).AssertInvalidMessage("code", "Código errado ou já usado. Tente outro da sua lista.").AssertGuest()

	client.Refresh(&user)
	settings := client.NewBrowser().ActingAs(&user).From("/home")
	fresh := settings.Post("/security/recovery-codes", password()).AssertValid().Flash[[]string]("recoveryCodes")
	if len(fresh) != 8 {
		t.Fatalf("%d new codes, want 8", len(fresh))
	}
	other.Post("/verify", step("recovery", codes[1])).AssertInvalid("code").AssertGuest()
	other.WithoutRedirects().Post("/verify", step("recovery", fresh[0])).AssertAuthenticatedAs(&user)
}

func TestAnAccountWithoutPasswordUsesTheAuthenticatorToo(t *testing.T) {
	client := tests.New(t)
	mailtest.New(client)
	user := client.Create(factories.User, func(u *models.User) { u.Password = nil })
	authenticator := enableAuthenticator(t, client, &user)
	turnOffEmail(t, client, &user)
	client.Travel(time.Minute)
	google := func() *laraveltest.Client {
		browser := client.NewBrowser().FakeSocial(social.Google, &social.Profile{ID: "g-1", Email: user.Email, EmailVerified: true}).WithoutRedirects()
		browser.Get("/auth/google/callback").AssertRedirect("/verify").AssertGuest()

		return browser
	}

	code := step("authenticator", authenticator.CurrentCode(client.Context()))
	first, second := google(), google()
	first.Post("/verify", code).AssertRedirect("/home").AssertAuthenticatedAs(&user)
	second.Post("/verify", code).AssertInvalid("code").AssertGuest()

	settings := client.NewBrowser().ActingAs(&user).From("/home")
	settings.Put("/security/email", url.Values{"enabled": {"1"}}).AssertValid()
	client.Refresh(&user)
	settings.ActingAs(&user).Delete("/security/authenticator").AssertValid()
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "two_factor": nil})
}

func TestTheUpdateKeepsTheAuthenticatorsAlreadySetUp(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	user := client.Create(factories.User)
	if err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.DropColumn("two_factor")
		table.Text("totp_secret").Nullable()
		table.BigInteger("totp_last_step").Nullable()
	}); err != nil {
		t.Fatal(err)
	}
	// The secret of RFC 6238, whose code at 1111111109 is 081804.
	secret := base32.StdEncoding.EncodeToString([]byte("12345678901234567890"))
	if _, err := db.Table("users").WhereEq("id", user.ID).Update(ctx, db.Values{"totp_secret": crypt.NewEncrypted(secret), "totp_last_step": 5}); err != nil {
		t.Fatal(err)
	}

	i := slices.IndexFunc(migrations.All, func(m db.Migration) bool {
		return m.Name == "2026_12_27_000002_move_authenticators_to_laravel"
	})
	if err := migrations.All[i].Run(ctx); err != nil {
		t.Fatal(err)
	}

	client.Refresh(&user)
	client.TravelTo(time.Unix(1111111109, 0))
	if code := user.TwoFactor.Value.CurrentCode(client.Context()); code != "081804" {
		t.Errorf("code = %s, want 081804", code)
	}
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
	authenticator := enableAuthenticator(t, client, &user)
	client.Travel(time.Minute)
	browser := client.NewBrowser()
	browser.WithoutRedirects().Post("/login", login(&user)).AssertRedirect("/verify")
	code := authenticator.CurrentCode(client.Context())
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
	authenticator := enableAuthenticator(t, client, &user)
	turnOffEmail(t, client, &user)

	browser := client.NewBrowser()
	browser.WithoutRedirects().Post("/login", login(&user)).AssertRedirect("/verify")
	browser.Get("/verify").AssertProp("methods", []any{"authenticator", "recovery"})
	browser.From("/verify").Post("/verify/resend", nil).AssertInvalid("code")
	browser.Post("/verify", step("email", "123456")).AssertInvalid("code").AssertGuest()
	emails.AssertNotSent[mails.Code]()

	client.ActingAs(&user).Put("/security/email", url.Values{"enabled": {"1"}, "current_password": {"password"}}).AssertValid()
	client.ActingAs(&user).DeleteJSON("/security/authenticator", map[string]string{"current_password": "password"}).AssertValid().AssertFlash("success", "Autenticador removido")
	client.Travel(time.Minute)
	browser.Post("/verify", step("authenticator", authenticator.CurrentCode(client.Context()))).AssertInvalid("code").AssertGuest()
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
	settings.PostJSON("/security/recovery-codes", wrong).AssertInvalidMessage("current_password", message)
	settings.PostJSON("/security/key", wrong).AssertInvalidMessage("current_password", message)
	settings.DeleteJSON("/security/key", wrong).AssertInvalidMessage("current_password", message)
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "login_key_hash": nil, "two_factor": nil, "two_factor_email": true})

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
			if err := model.Update(client.Context(), &user, db.Values{"password": *ana.Password, "email_verified_at": date.Now(client.Context())}); err != nil {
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
	want := map[string]any{"email": true, "authenticator": false, "key": false, "password": true, "recoveryCodes": float64(0)}

	client.ActingAs(&owner).Get("/w/atlas/preferences").AssertInertia("Notifications/Preferences").AssertProp("security", want)
	client.ActingAs(&root).Get("/superadmin/security").AssertInertia("Superadmin/Security").AssertProp("security", want)
	client.ActingAs(&owner).Get("/superadmin/security").AssertForbidden()
}

func login(user *models.User) url.Values {
	return url.Values{"email": {user.Email}, "password": {"password"}}
}

func password() url.Values { return url.Values{"current_password": {"password"}} }

func step(method, code string) url.Values { return url.Values{"method": {method}, "code": {code}} }

func enableAuthenticator(t *testing.T, client *laraveltest.Client, user *models.User) auth.TwoFactorCredentials {
	t.Helper()
	browser := client.NewBrowser().ActingAs(user).From("/home")
	setup := browser.Post("/security/authenticator", password()).AssertValid()
	browser.Put("/security/authenticator", url.Values{"code": {"abc"}}).AssertInvalid("code")
	browser.Put("/security/authenticator", url.Values{"code": {setup.TwoFactorCode()}}).AssertValid()
	client.Refresh(user)
	if !auth.HasTwoFactor(user) {
		t.Fatal("the authenticator is off")
	}

	return user.TwoFactor.Value
}

func turnOffEmail(t *testing.T, client *laraveltest.Client, user *models.User) {
	t.Helper()
	client.NewBrowser().ActingAs(user).From("/home").Put("/security/email", url.Values{"enabled": {"0"}, "current_password": {"password"}}).AssertValid()
}
