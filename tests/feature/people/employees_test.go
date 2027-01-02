package people_test

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/handlers/codelogins"
	"app/lang"
	"app/mails"
	"app/models"
	"app/services/people"
	"app/tests"
)

type depot struct {
	client *laraveltest.Client
	emails *mailtest.Fake
	ws     *models.Workspace
	owner  models.User
	group  models.Group
	routes models.Conversation
}

func newDepot(t *testing.T) depot {
	client := tests.New(t)
	emails := mailtest.New(client)
	owner := client.Create(factories.User)
	ws := tests.Workspace(t, client, &owner, "Atlas")
	routes := tests.Channel(t, client, ws, "rotas", false, &owner)
	client.ActingAs(&owner).From("/w/atlas/admin/groups/new").PostJSON("/w/atlas/admin/groups", map[string]any{
		"name": "Motoristas Curitiba", "profile": "messages_only", "user_ids": []int64{owner.ID}, "channel_ids": []int64{routes.ID},
	}).AssertRedirectContains("/w/atlas/admin/groups/")
	group, err := model.Query[models.Group]().Latest("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return depot{client, emails, ws, owner, group, routes}
}

func (d depot) add(t *testing.T, lines ...people.NewEmployee) []string {
	t.Helper()
	return tests.Employees(t, d.client, d.emails, &d.owner, "atlas", d.group.ID, lines...)
}

func (d depot) member(t *testing.T, number string) models.WorkspaceMember {
	t.Helper()
	m, err := model.Query[models.WorkspaceMember]().WhereEq("workspace_id", d.ws.ID).WhereEq("employee_number", number).First(d.client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return m
}

func (d depot) path(m models.WorkspaceMember, rest string) string {
	return "/w/atlas/admin/employees/" + itoa(m.ID) + rest
}

func firstAccess(t *testing.T, client *laraveltest.Client, code string) *laraveltest.Client {
	t.Helper()
	phone := client.NewBrowser()
	phone.WithoutRedirects().PostJSON("/login/code", map[string]string{"code": code}).AssertRedirect("/login/code/password")
	phone.Get("/login/code/password").AssertOK()
	phone.WithoutRedirects().PostJSON("/login/code/password", map[string]string{"password": "senha-forte-1", "password_confirmation": "senha-forte-1"}).
		AssertRedirect("/w/atlas")

	return phone
}

func TestAddingEmployeesEmailsEachTheirCode(t *testing.T) {
	d := newDepot(t)

	codes := d.add(t,
		people.NewEmployee{Name: "Roberto Nunes", EmployeeNumber: "20431", Email: "Roberto@Gmail.com"},
		people.NewEmployee{Name: "Aline Costa", EmployeeNumber: "20311", Email: "aline@hotmail.com"},
	)

	if len(codes) != 2 {
		t.Fatalf("codes = %v, want one e-mail each", codes)
	}
	sent := d.emails.Queued[mails.AccessCode]()
	if sent[0].Mailable.Workspace != "Atlas" || !strings.HasSuffix(sent[0].Mailable.Link, "/login/code") {
		t.Errorf("the e-mail says %+v", sent[0].Mailable)
	}

	roberto := d.member(t, "20431")
	if roberto.Role != models.RoleMessagesOnly || roberto.AccessState != models.AccessWaiting {
		t.Errorf("Roberto is %s/%s, want messages_only/waiting", roberto.Role, roberto.AccessState)
	}
	d.client.AssertDatabaseHas("users", db.Values{"id": roberto.UserID, "email": "roberto@gmail.com", "password": nil})
	d.client.AssertDatabaseHas("group_members", db.Values{"group_id": d.group.ID, "user_id": roberto.UserID})
	d.client.AssertDatabaseHas("conversation_members", db.Values{"conversation_id": d.routes.ID, "user_id": roberto.UserID})
	d.client.AssertDatabaseMissing("access_codes", db.Values{"code_hash": codes[0]})

	d.client.ActingAs(&d.owner).From("/w/atlas/admin/employees").PostJSON("/w/atlas/admin/employees", map[string]any{
		"lines": []people.NewEmployee{{Name: "Sandro Reis", EmployeeNumber: "20120", Email: "sandro@gmail.com"}},
	}).AssertFlash("success", "Código de acesso enviado para Sandro Reis").AssertFlashMissing("codes")

	d.client.ActingAs(&d.owner).Get("/w/atlas/admin/employees").AssertOK().
		AssertProp("employees.data.0.name", "Aline Costa").
		AssertProp("employees.data.0.access_state", "waiting").
		AssertProp("employees.data.0.group_name", "Motoristas Curitiba").
		AssertProp("employees.data.1.email", "roberto@gmail.com")
}

func TestInvalidLinesAreReportedWithoutStoppingTheRest(t *testing.T) {
	d := newDepot(t)
	d.add(t, people.NewEmployee{Name: "Sandro Reis", EmployeeNumber: "20120", Email: "sandro@gmail.com"})

	res := d.client.ActingAs(&d.owner).From("/w/atlas/admin/employees").PostJSON("/w/atlas/admin/employees", map[string]any{
		"group_id": d.group.ID,
		"lines": []people.NewEmployee{
			{Name: "Wellington Silva", EmployeeNumber: "20877", Email: "wellington@gmail.com"},
			{Name: "Diego", EmployeeNumber: "19554", Email: "diego@gmail.com"},
			{Name: "Lucas Araújo", EmployeeNumber: "12", Email: "lucas@gmail.com"},
			{Name: "Thiago Santos", EmployeeNumber: "21003", Email: "não-é-email"},
			{Name: "Outro Sandro", EmployeeNumber: "20120", Email: "outro@gmail.com"},
			{Name: "Fernanda Rocha", EmployeeNumber: "20877", Email: "fernanda@gmail.com"},
			{Name: "Patrícia Gomes", EmployeeNumber: "20955"},
			{Name: "Sandro Reis", EmployeeNumber: "20121", Email: "sandro@gmail.com"},
			{Name: "Márcia Freitas", EmployeeNumber: "21017", Email: "wellington@gmail.com"},
		},
	})

	if added := res.Flash[[]string]("added"); len(added) != 1 || added[0] != "Wellington Silva" {
		t.Errorf("added = %v, want only Wellington", added)
	}
	want := []people.LineError{
		{Line: 2, Name: "Diego", Message: "Precisa de nome e sobrenome."},
		{Line: 3, Name: "Lucas Araújo", Message: "A matrícula tem de 4 a 6 dígitos."},
		{Line: 4, Name: "Thiago Santos", Message: "E-mail inválido."},
		{Line: 5, Name: "Outro Sandro", Message: "Matrícula já cadastrada."},
		{Line: 6, Name: "Fernanda Rocha", Message: "Matrícula já cadastrada."},
		{Line: 7, Name: "Patrícia Gomes", Message: "Informe o e-mail da pessoa: o código vai para lá."},
		{Line: 8, Name: "Sandro Reis", Message: "Já faz parte do workspace."},
		{Line: 9, Name: "Márcia Freitas", Message: "Já faz parte do workspace."},
	}
	got := res.Flash[[]people.LineError]("lineErrors")
	if len(got) != len(want) {
		t.Fatalf("line errors = %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("line error %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestAPastedFormulaIsOnlyText(t *testing.T) {
	d := newDepot(t)

	codes := d.add(t, people.NewEmployee{Name: `=HYPERLINK("http://x.io","Ana Lima")`, EmployeeNumber: "+20999", Email: "ana@x.com"},
		people.NewEmployee{Name: "@Bruno Dias", EmployeeNumber: "20998", Email: "-bruno@x.com"})

	if len(codes) != 2 {
		t.Fatalf("codes = %v, want both lines added", codes)
	}
	d.client.AssertDatabaseHas("users", db.Values{"name": `HYPERLINK("http://x.io","Ana Lima")`})
	d.client.AssertDatabaseHas("users", db.Values{"name": "Bruno Dias", "email": "bruno@x.com"})
	d.client.AssertDatabaseHas("workspace_members", db.Values{"employee_number": "20999"})
}

func TestTheFirstAccessSetsAPasswordAndThenTheEmployeeLogsInWithIt(t *testing.T) {
	d := newDepot(t)
	code := d.add(t, people.NewEmployee{Name: "Roberto Nunes", EmployeeNumber: "20431", Email: "roberto@gmail.com"})[0]
	roberto := d.member(t, "20431")

	user, err := model.Find[models.User](d.client.Context(), roberto.UserID)
	if err != nil {
		t.Fatal(err)
	}
	d.client.ActingAs(&user).Get("/w/atlas").AssertNotFound()

	d.client.NewBrowser().From("/login/code").PostJSON("/login/code/preview", map[string]string{"code": code[3:]}).
		AssertFlash("preview.workspace", "Atlas").AssertFlash("preview.group", "Motoristas Curitiba")
	phone := d.client.NewBrowser()
	phone.WithoutRedirects().PostJSON("/login/code", map[string]string{"code": code}).AssertRedirect("/login/code/password").AssertGuest()
	phone.WithoutRedirects().Get("/w/atlas").AssertRedirect("/login")
	phone.From("/login/code/password").PostJSON("/login/code/password", map[string]string{"password": "curta", "password_confirmation": "curta"}).
		AssertInvalidMessage("password", "Use pelo menos 8 caracteres.")
	phone.WithoutRedirects().PostJSON("/login/code/password", map[string]string{"password": "senha-forte-1", "password_confirmation": "senha-forte-1"}).
		AssertRedirect("/w/atlas")
	phone.Get("/w/atlas/c/"+itoa(d.routes.ID)).AssertOK().AssertProp("role", "messages_only")

	if d.member(t, "20431").AccessState != models.AccessActive {
		t.Error("the first access didn't make the employee active")
	}
	d.client.AssertDatabaseMissing("users", db.Values{"id": roberto.UserID, "email_verified_at": nil})

	phone.From("/w/atlas").Post("/logout", nil)
	phone.WithoutRedirects().Post("/login", url.Values{"email": {"roberto@gmail.com"}, "password": {"senha-forte-1"}}).AssertRedirect("/w/atlas")
	d.client.NewBrowser().From("/login/code").PostJSON("/login/code", map[string]string{"code": code}).
		AssertInvalidMessage("code", lang.In(lang.Portuguese, codelogins.InvalidMessage)).AssertGuest()
}

func TestThePasswordStepNeedsACodeSpentInThisSession(t *testing.T) {
	d := newDepot(t)
	code := d.add(t, people.NewEmployee{Name: "Roberto Nunes", EmployeeNumber: "20431", Email: "roberto@gmail.com"})[0]
	stranger := d.client.NewBrowser()
	stranger.WithoutRedirects().Get("/login/code/password").AssertRedirect("/login/code")
	stranger.WithoutRedirects().PostJSON("/login/code/password", map[string]string{"password": "senha-forte-1", "password_confirmation": "senha-forte-1"}).
		AssertRedirect("/login/code")

	firstAccess(t, d.client, code)
	d.client.AssertDatabaseMissing("users", db.Values{"email": "roberto@gmail.com", "password": nil})
}

func TestAnExistingAccountJoinsWithItsOwnPassword(t *testing.T) {
	d := newDepot(t)
	carla := d.client.Create(factories.User)

	code := d.add(t, people.NewEmployee{Name: "Outro Nome", EmployeeNumber: "20500", Email: carla.Email})[0]

	d.client.AssertDatabaseHas("users", db.Values{"id": carla.ID, "name": carla.Name})
	d.client.ActingAs(&carla).Get("/w/atlas").AssertNotFound()
	phone := d.client.NewBrowser()
	phone.WithoutRedirects().PostJSON("/login/code", map[string]string{"code": code}).AssertRedirect("/w/atlas")
	phone.Get("/w/atlas").AssertOK().AssertAuthenticatedAs(&carla)
}

func TestACodeExpiresAfterSevenDays(t *testing.T) {
	d := newDepot(t)
	code := d.add(t, people.NewEmployee{Name: "Thiago Santos", EmployeeNumber: "21003", Email: "thiago@gmail.com"})[0]

	d.client.Travel(7*24*time.Hour + time.Minute)

	d.client.NewBrowser().From("/login/code").PostJSON("/login/code", map[string]string{"code": code}).
		AssertInvalidMessage("code", lang.In(lang.Portuguese, codelogins.ExpiredMessage)).AssertGuest()
	d.client.ActingAs(&d.owner).Get("/w/atlas/admin/employees").AssertProp("employees.data.0.access_state", "expired")
}

func TestANewCodeReplacesTheOldOne(t *testing.T) {
	d := newDepot(t)
	old := d.add(t, people.NewEmployee{Name: "Lucas Araújo", EmployeeNumber: "20902", Email: "lucas@gmail.com"})[0]
	lucas := d.member(t, "20902")

	d.client.ActingAs(&d.owner).From("/w/atlas/admin/employees").Post(d.path(lucas, "/codes"), nil).
		AssertFlash("toast", "Novo código enviado para Lucas Araújo").AssertFlashMissing("codes")
	sent := d.emails.Queued[mails.AccessCode]()
	fresh := sent[len(sent)-1].Mailable.Code

	d.client.NewBrowser().From("/login/code").PostJSON("/login/code", map[string]string{"code": old}).
		AssertInvalidMessage("code", lang.In(lang.Portuguese, codelogins.InvalidMessage))
	firstAccess(t, d.client, fresh)
}

func TestBlockingEndsTheSessionAtOnceAndUnblockingLetsTheEmployeeBack(t *testing.T) {
	d := newDepot(t)
	code := d.add(t, people.NewEmployee{Name: "Diego Martins", EmployeeNumber: "19554", Email: "diego@gmail.com"})[0]
	diego := d.member(t, "19554")
	phone := firstAccess(t, d.client, code)
	phone.Get("/w/atlas").AssertOK()

	d.client.ActingAs(&d.owner).From("/w/atlas/admin/employees").Post(d.path(diego, "/block"), nil).AssertFlash("toast", "Diego Martins bloqueado")

	phone.WithoutRedirects().Get("/w/atlas").AssertRedirect("/login")
	phone.Post("/login", url.Values{"email": {"diego@gmail.com"}, "password": {"senha-forte-1"}})
	phone.Get("/w/atlas").AssertNotFound()
	d.client.ActingAs(&d.owner).Get("/w/atlas/admin/employees").AssertProp("employees.data.0.access_state", "blocked")
	d.client.AssertDatabaseHas("audit_log", db.Values{"action": "member.blocked", "target_id": diego.ID})
	d.client.ActingAs(&d.owner).From("/w/atlas/admin/employees").Post(d.path(diego, "/codes"), nil).AssertForbidden()

	d.client.ActingAs(&d.owner).From("/w/atlas/admin/employees").Delete(d.path(diego, "/block")).AssertFlash("toast", "Diego Martins desbloqueado")
	phone.Get("/w/atlas").AssertOK()
}

func TestBlockingOrUnblockingAgainChangesNothing(t *testing.T) {
	d := newDepot(t)
	code := d.add(t, people.NewEmployee{Name: "Diego Martins", EmployeeNumber: "19554", Email: "diego@gmail.com"})[0]
	diego := d.member(t, "19554")
	firstAccess(t, d.client, code)
	as := d.client.ActingAs(&d.owner).From("/w/atlas/admin/employees")
	logged := func(action string) int64 {
		n, err := db.Table("audit_log").WhereEq("action", action).Count(d.client.Context())
		if err != nil {
			t.Fatal(err)
		}

		return int64(n)
	}

	as.Delete(d.path(diego, "/block")).AssertOK()
	d.client.AssertDatabaseHas("workspace_members", db.Values{"id": diego.ID, "access_state": models.AccessActive})
	for range 2 {
		as.Post(d.path(diego, "/block"), nil).AssertOK()
	}
	if logged("member.blocked") != 1 || logged("member.unblocked") != 0 {
		t.Errorf("logged %d blocks and %d unblocks, want 1 and 0", logged("member.blocked"), logged("member.unblocked"))
	}
}

func TestPromotingAnEmployeeTakesThemOffTheList(t *testing.T) {
	d := newDepot(t)
	code := d.add(t, people.NewEmployee{Name: "Jéssica Lopes", EmployeeNumber: "20990", Email: "jessica@gmail.com"})[0]
	jessica := d.member(t, "20990")
	firstAccess(t, d.client, code)

	d.client.ActingAs(&d.owner).From("/w/atlas/admin/employees").PatchJSON("/w/atlas/admin/members/"+itoa(jessica.ID), map[string]string{"role": "member"}).
		AssertFlash("toast", "Jéssica Lopes agora é membro")
	d.client.ActingAs(&d.owner).Get("/w/atlas/admin/employees").AssertProp("employees.data", []any{})
}

func TestTheEmployeesAreFilteredOnTheServer(t *testing.T) {
	d := newDepot(t)
	d.add(t, people.NewEmployee{Name: "Aline Costa", EmployeeNumber: "20311", Email: "aline@gmail.com"})
	d.client.Travel(8 * 24 * time.Hour)
	codes := d.add(t,
		people.NewEmployee{Name: "Diego Martins", EmployeeNumber: "19554", Email: "diego@gmail.com"},
		people.NewEmployee{Name: "Roberto Nunes", EmployeeNumber: "20431", Email: "roberto@gmail.com"},
	)
	tests.Employees(t, d.client, d.emails, &d.owner, "atlas", 0, people.NewEmployee{Name: "Sandro Reis", EmployeeNumber: "20120", Email: "sandro@gmail.com"})
	firstAccess(t, d.client, codes[0])
	d.client.ActingAs(&d.owner).Post(d.path(d.member(t, "20431"), "/block"), nil).AssertOK()

	for query, names := range map[string][]string{
		"":                                {"Aline Costa", "Diego Martins", "Roberto Nunes", "Sandro Reis"},
		"?status=expired":                 {"Aline Costa"},
		"?status=active":                  {"Diego Martins"},
		"?status=blocked":                 {"Roberto Nunes"},
		"?status=waiting":                 {"Sandro Reis"},
		"?q=MARTINS":                      {"Diego Martins"},
		"?q=204":                          {"Roberto Nunes"},
		"?group=" + itoa(d.group.ID):      {"Aline Costa", "Diego Martins", "Roberto Nunes"},
		"?q=a&status=waiting&group=99999": {},
	} {
		page := d.client.ActingAs(&d.owner).Get("/w/atlas/admin/employees"+query).AssertOK().
			AssertProp("employees.total", len(names)).
			AssertProp("counts", map[string]int{"active": 1, "waiting": 1, "expired": 1, "blocked": 1})
		for i, name := range names {
			page.AssertProp(fmt.Sprintf("employees.data.%d.name", i), name)
		}
	}
}

func TestOnlyAnEmployeeWhoCanEnterIsPromoted(t *testing.T) {
	d := newDepot(t)
	code := d.add(t, people.NewEmployee{Name: "Diego Martins", EmployeeNumber: "19554", Email: "diego@gmail.com"})[0]
	diego := d.member(t, "19554")
	as := d.client.ActingAs(&d.owner).From("/w/atlas/admin")
	promote := func(role models.Role) *webtest.Response {
		return as.PatchJSON("/w/atlas/admin/members/"+itoa(diego.ID), map[string]any{"role": role})
	}
	refused := "Essa pessoa ainda não entra no workspace: ela precisa usar o código de acesso ou ser desbloqueada."

	promote(models.RoleMember).AssertFlash("toast", refused)
	firstAccess(t, d.client, code)
	as.Post(d.path(diego, "/block"), nil).AssertOK()
	promote(models.RoleMember).AssertFlash("toast", refused)
	d.client.AssertDatabaseHas("workspace_members", db.Values{"id": diego.ID, "role": "messages_only"})

	if _, err := db.Table("workspace_members").WhereEq("id", diego.ID).Update(d.client.Context(), db.Values{"role": "member"}); err != nil {
		t.Fatal(err)
	}
	promote(models.RoleMessagesOnly).AssertFlash("toast", "Diego Martins agora é só mensagens")
	as.Delete(d.path(diego, "/block")).AssertFlash("toast", "Diego Martins desbloqueado")
}

func TestTheCodeLoginPageTakesTheCode(t *testing.T) {
	client := tests.New(t)
	client.Get("/login/code").AssertOK()
	client.From("/login/code").Post("/login/code", url.Values{"code": {"AT-ZZZZZZZZZZ"}}).AssertInvalidMessage("code", lang.In(lang.Portuguese, codelogins.InvalidMessage))
}

func itoa(id int64) string { return strconv.FormatInt(id, 10) }

func TestARemovedEmployeeComesBackWithTheSameNumber(t *testing.T) {
	d := newDepot(t)
	roberto := people.NewEmployee{Name: "Roberto Nunes", EmployeeNumber: "20431", Email: "roberto@gmail.com"}
	d.add(t, roberto)
	d.client.ActingAs(&d.owner).From("/w/atlas/admin/employees").Delete(fmt.Sprintf("/w/atlas/admin/members/%d", d.member(t, "20431").ID))

	if codes := d.add(t, people.NewEmployee{Name: "Outra Pessoa", EmployeeNumber: "20431", Email: "outra@gmail.com"}); len(codes) != 0 {
		t.Error("the number went to someone else")
	}
	if codes := d.add(t, roberto); len(codes) != 1 {
		t.Fatal("Roberto got no code")
	}
	if m := d.member(t, "20431"); m.RemovedAt != nil {
		t.Errorf("Roberto is still removed: %+v", m)
	}
}
