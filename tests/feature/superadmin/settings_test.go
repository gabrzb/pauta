package superadmin_test

import (
	"bufio"
	"bytes"
	"image"
	"image/png"
	"net"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/auth/social"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/lang"
	"app/mails"
	"app/models"
	"app/services/identity"
	"app/services/platform"
	"app/services/workspaces"
	"app/tests"
)

func general(change map[string]any) map[string]any {
	form := map[string]any{"name": "Pauta", "language": "pt", "invite_only": false, "max_file_mb": 25, "invite_days": 7, "code_days": 7, "storage_gb": nil}
	for key, value := range change {
		form[key] = value
	}

	return form
}

func save(t *testing.T, client *laraveltest.Client, root *models.User, change map[string]any) {
	t.Helper()
	client.ActingAs(root).From("/superadmin/settings").PutJSON("/superadmin/settings", general(change)).AssertOK()
}

func TestTheSettingsAreValidatedSavedAndTold(t *testing.T) {
	client := tests.New(t)
	root := newSuperadmin(t, client)
	put := func(change map[string]any) { save(t, client, &root, change) }

	for field, value := range map[string]any{"name": "", "max_file_mb": 101, "invite_days": 0, "code_days": 31, "storage_gb": 0} {
		client.ActingAs(&root).From("/superadmin/settings").PutJSON("/superadmin/settings", general(map[string]any{field: value})).AssertInvalid(field)
	}
	put(nil)
	client.AssertDatabaseCount("audit_log", 0)

	put(map[string]any{"name": "Conversa", "storage_gb": 5, "invite_only": true})
	client.ActingAs(&root).Get("/superadmin/settings").AssertTitle("Geral · Conversa").
		AssertProp("settings.storage_gb", 5).AssertProp("platform.name", "Conversa")
	client.ActingAs(&root).Get("/superadmin/history").
		AssertProp("lines.data.0.description", "Alterou nome da plataforma: Conversa; espaço por workspace: 5 GB; cadastro: só por convite")
	put(map[string]any{"name": "Conversa", "invite_only": true})
	client.ActingAs(&root).Get("/superadmin/history").
		AssertProp("lines.data.0.description", "Alterou espaço por workspace: sem limite")

	owner := client.Create(factories.User)
	tests.Workspace(t, client, &owner, "Atlas")
	client.ActingAs(&owner).Get("/w/atlas/people").AssertTitle("Conversa")
	client.ActingAs(&owner).PutJSON("/superadmin/settings", general(nil)).AssertForbidden()
	client.ActingAs(&owner).PutJSON("/superadmin/mail", nil).AssertForbidden()
	client.ActingAs(&owner).DeleteJSON("/superadmin/mail", nil).AssertForbidden()
	client.ActingAs(&owner).DeleteJSON("/superadmin/logo", nil).AssertForbidden()
}

func TestTheDeadlinesFollowTheSettings(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	root := newSuperadmin(t, client)
	save(t, client, &root, map[string]any{"invite_days": 1, "code_days": 2})
	ws, err := workspaces.Create(client.Context(), &root, "Atlas", "ana@atlas.com.br")
	if err != nil {
		t.Fatal(err)
	}
	code := tests.LastInvite(t, emails)
	employee, _ := tests.Member(t, client, ws, models.RoleMessagesOnly)
	access, err := identity.IssueAccessCode(client.Context(), ws.ID, employee.ID)
	if err != nil {
		t.Fatal(err)
	}

	client.Travel(25 * time.Hour)
	if _, err := workspaces.Find(client.Context(), code, nil); err != workspaces.ErrInvalidInvite {
		t.Errorf("the invite should have run out, got %v", err)
	}
	if _, err := identity.FindAccessCode(client.Context(), access); err != nil {
		t.Errorf("the access code should still work, got %v", err)
	}
	client.Travel(24 * time.Hour)
	if _, err := identity.FindAccessCode(client.Context(), access); err != identity.ErrCodeExpired {
		t.Errorf("the access code should have run out, got %v", err)
	}
}

func TestWithTheSignUpClosedOnlyTheInvitedGetAnAccount(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	root := newSuperadmin(t, client)
	guest := client.NewBrowser()
	guest.Get("/login").AssertProp("signup", true)
	save(t, client, &root, map[string]any{"invite_only": true})
	if _, err := workspaces.Create(client.Context(), &root, "Atlas", "ana@atlas.com.br"); err != nil {
		t.Fatal(err)
	}
	code := tests.LastInvite(t, emails)
	signUp := func(email, invite string) url.Values {
		return url.Values{"name": {"Ana Souza"}, "email": {email}, "password": {"senha-forte"}, "invite": {invite}}
	}

	guest.Get("/login").AssertProp("signup", false)
	guest.Get("/signup").AssertInertia("Auth/Login").AssertFlash("error", lang.In(lang.Portuguese, identity.ErrSignUpClosed.Error()))
	guest.Get("/signup?invite=AT-XXXXX").AssertInertia("Auth/Login")
	guest.Get("/signup?invite=" + code).AssertInertia("Auth/Signup")
	guest.From("/signup").Post("/signup", signUp("rui@fora.com", "")).AssertInvalid("email")
	guest.From("/signup").Post("/signup", signUp("rui@fora.com", code)).AssertInvalid("email")
	client.AssertDatabaseMissing("users", db.Values{"email": "rui@fora.com"})
	guest.WithoutRedirects().Post("/signup", signUp("Ana@atlas.com.br", code)).AssertRedirect("/verify")
	client.AssertDatabaseHas("users", db.Values{"email": "ana@atlas.com.br"})
}

func TestWithTheSignUpClosedGoogleOnlyCreatesInvitedAccounts(t *testing.T) {
	client := tests.New(t)
	mailtest.New(client)
	root := newSuperadmin(t, client)
	save(t, client, &root, map[string]any{"invite_only": true})
	if _, err := workspaces.Create(client.Context(), &root, "Atlas", "ana@atlas.com.br"); err != nil {
		t.Fatal(err)
	}
	old := client.Create(factories.User)
	enter := func(id, email string) *laraveltest.Client {
		return client.NewBrowser().FakeSocial(social.Google, &social.Profile{ID: id, Name: "Ana", Email: email, EmailVerified: true})
	}

	enter("g-1", "rui@fora.com").Get("/auth/google/callback").AssertInertia("Auth/Login").
		AssertFlash("error", lang.In(lang.Portuguese, identity.ErrSignUpClosed.Error())).AssertGuest()
	client.AssertDatabaseMissing("users", db.Values{"email": "rui@fora.com"})
	enter("g-2", "ana@atlas.com.br").WithoutRedirects().Get("/auth/google/callback").AssertRedirect("/home")
	enter("g-3", old.Email).WithoutRedirects().Get("/auth/google/callback").AssertRedirect("/home").AssertAuthenticatedAs(&old)
}

func TestTheLogoIsShownToEveryoneAndReplaced(t *testing.T) {
	client := tests.New(t)
	root := newSuperadmin(t, client)
	var picture bytes.Buffer
	if err := png.Encode(&picture, image.NewRGBA(image.Rect(0, 0, 400, 128))); err != nil {
		t.Fatal(err)
	}
	if err := platform.SetLogo(client.Context(), &root, bytes.NewReader([]byte("<svg/>"))); err != platform.ErrBadLogo {
		t.Errorf("want ErrBadLogo, got %v", err)
	}
	set := func() string {
		t.Helper()
		if err := platform.SetLogo(client.Context(), &root, bytes.NewReader(picture.Bytes())); err != nil {
			t.Fatal(err)
		}
		settings, err := platform.Settings(client.Context())
		if err != nil {
			t.Fatal(err)
		}

		return platform.LogoPath(settings)
	}

	first := set()
	guest := client.NewBrowser()
	guest.Get("/login").AssertProp("platform.logo", first)
	shown, err := png.DecodeConfig(strings.NewReader(guest.Get(first).AssertOK().Body))
	if err != nil || shown.Width != 200 || shown.Height != 64 {
		t.Errorf("want the logo at 200x64, got %dx%d (%v)", shown.Width, shown.Height, err)
	}
	second := set()
	guest.Get(first).AssertNotFound()
	guest.Get(second).AssertOK()
	client.ActingAs(&root).From("/superadmin/settings").DeleteJSON("/superadmin/logo", nil).AssertOK().AssertProp("platform.logo", "")
	guest.Get(second).AssertNotFound()
}

func TestTheEmailsCarryPautasLogoUntilThePlatformHasItsOwnBrand(t *testing.T) {
	client := tests.New(t)
	settings, err := platform.Settings(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name, logo any
		want       string
	}{
		{nil, nil, "/email-logo.png"},
		{nil, "platform/atlas.png", "/logo/atlas.png"},
		{"Conversa", nil, ""},
	} {
		if err := model.Update(client.Context(), settings, db.Values{"name": tt.name, "logo_path": tt.logo}); err != nil {
			t.Fatal(err)
		}
		brand, err := platform.Brand(client.Context(), nil)
		if err != nil {
			t.Fatal(err)
		}
		if got, _ := url.Parse(brand.Logo); got.Path != tt.want {
			t.Errorf("name %v, logo %v: want %q, got %q", tt.name, tt.logo, tt.want, brand.Logo)
		}
	}
}

func TestAMailServerIsSavedOnlyAfterItTakesTheTest(t *testing.T) {
	client := tests.New(t)
	root := newSuperadmin(t, client)
	server, received := smtpServer(t)
	form := map[string]any{"host": "127.0.0.1", "port": server, "username": "", "password": "", "from": "oi@conversa.app"}
	with := func(key string, value any) map[string]any {
		changed := map[string]any{key: value}
		for k, v := range form {
			if k != key {
				changed[k] = v
			}
		}

		return changed
	}
	put := func(form map[string]any) *webtest.Response {
		return client.ActingAs(&root).From("/superadmin/mail").PutJSON("/superadmin/mail", form)
	}

	put(with("port", 465)).AssertInvalid("port")
	put(with("port", 1)).AssertInvalid("host")
	put(with("username", "conta")).AssertInvalid("password")
	withPassword := with("username", "conta")
	withPassword["password"] = "segredo"
	put(withPassword).AssertInvalid("host")
	client.AssertDatabaseMissing("settings", db.Values{"mail_host": "127.0.0.1"})

	put(form).AssertOK().AssertProp("mail.host", "127.0.0.1")
	if got := next(t, received); !strings.Contains(got, "RCPT TO:<"+root.Email+">") || !strings.Contains(got, "MAIL FROM:<oi@conversa.app>") {
		t.Errorf("unexpected test e-mail:\n%s", got)
	}

	email, err := mail.Render(client.Context(), mail.Message{To: []mail.Address{mail.Addr("ana@atlas.com.br")}, Subject: "Oi", Text: "Oi"})
	if err != nil {
		t.Fatal(err)
	}
	if err := (platform.Mailer{Default: mails.SMTP{Host: "127.0.0.1", Port: 1}}).Send(client.Context(), email); err != nil {
		t.Fatal(err)
	}
	if got := next(t, received); !strings.Contains(got, "RCPT TO:<ana@atlas.com.br>") || !strings.Contains(got, "MAIL FROM:<oi@conversa.app>") {
		t.Errorf("the e-mail should go through the saved server:\n%s", got)
	}

	client.Command("mail:reset").AssertSuccessful()
	client.AssertDatabaseHas("settings", db.Values{"mail_host": nil, "mail_from": nil})
	client.ActingAs(&root).Get("/superadmin/history").
		AssertProp("lines.data.0.description", "Voltou ao servidor de e-mail da instalação").
		AssertProp("lines.data.0.actor", "Pelo servidor").
		AssertProp("lines.data.1.description", "Mudou o servidor de e-mail para 127.0.0.1")
}

func TestTheSavedPasswordIsNeverSentToAnotherServer(t *testing.T) {
	client := tests.New(t)
	root := newSuperadmin(t, client)
	server, _ := smtpServer(t)
	settings, err := platform.Settings(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), settings, db.Values{
		"mail_host": "smtp.conversa.app", "mail_port": 587, "mail_username": "conta", "mail_password": "cifrada",
	}); err != nil {
		t.Fatal(err)
	}

	err = platform.SaveMailServer(client.Context(), &root, platform.MailServer{Host: "127.0.0.1", Port: server, Username: "conta", From: "oi@conversa.app"})
	if err != platform.ErrPasswordNeeded {
		t.Errorf("want ErrPasswordNeeded, got %v", err)
	}
}

func next(t *testing.T, received <-chan string) string {
	t.Helper()
	select {
	case talk := <-received:
		return talk
	case <-time.After(5 * time.Second):
		t.Fatal("no e-mail arrived")
		return ""
	}
}

func smtpServer(t *testing.T) (port int, received <-chan string) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	said := make(chan string, 10)
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			if talk := serveSMTP(conn); strings.Contains(talk, "DATA") {
				said <- talk
			}
		}
	}()

	return listener.Addr().(*net.TCPAddr).Port, said
}

func serveSMTP(conn net.Conn) string {
	defer conn.Close()
	var talk strings.Builder
	reply := func(line string) { _, _ = conn.Write([]byte(line + "\r\n")) }
	reply("220 teste")
	inData := false
	for lines := bufio.NewScanner(conn); lines.Scan(); {
		line := lines.Text()
		talk.WriteString(line + "\n")
		switch {
		case inData && line == ".":
			inData = false
			reply("250 ok")
		case inData:
		case line == "DATA":
			inData = true
			reply("354 pode mandar")
		case line == "QUIT":
			reply("221 tchau")
			return talk.String()
		default:
			reply("250 ok")
		}
	}

	return talk.String()
}
