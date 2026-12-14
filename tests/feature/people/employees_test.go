package people_test

import (
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/handlers/codelogins"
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
	rota   models.Conversation
}

func newDepot(t *testing.T) depot {
	client := tests.New(t)
	emails := mailtest.New(client)
	owner := client.Create(factories.User)
	ws := tests.Workspace(t, client, &owner, "Atlas")
	rota := tests.Channel(t, client, ws, "rotas", false, &owner)
	client.ActingAs(&owner).From("/w/atlas/admin/groups/new").PostJSON("/w/atlas/admin/groups", map[string]any{
		"name": "Motoristas Curitiba", "profile": "messages_only", "user_ids": []int64{owner.ID}, "channel_ids": []int64{rota.ID},
	}).AssertRedirectContains("/w/atlas/admin/groups/")
	group, err := model.Query[models.Group]().Latest("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return depot{client, emails, ws, owner, group, rota}
}

func (d depot) add(t *testing.T, lines ...people.NewEmployee) []people.IssuedCode {
	t.Helper()
	return tests.Employees(t, d.client, &d.owner, "atlas", d.group.ID, lines...)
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

func TestAddingEmployeesGivesEachACodeAndEmailsWhoHasAnEmail(t *testing.T) {
	d := newDepot(t)

	codes := d.add(t,
		people.NewEmployee{Name: "Roberto Nunes", EmployeeNumber: "20431", Email: "roberto@gmail.com"},
		people.NewEmployee{Name: "Aline Costa", EmployeeNumber: "20311"},
	)

	if len(codes) != 2 || !codes[0].Emailed || codes[1].Emailed {
		t.Fatalf("codes = %+v, want two, only the first e-mailed", codes)
	}
	sent := d.emails.Queued[mails.AccessCode]()
	if len(sent) != 1 || sent[0].Mailable.Code != codes[0].Code {
		t.Fatalf("e-mailed %+v, want Roberto's code only", sent)
	}
	if sent[0].Mailable.Workspace != "Atlas" || !strings.HasSuffix(sent[0].Mailable.Link, "/login/code") {
		t.Errorf("the e-mail says %+v", sent[0].Mailable)
	}

	roberto := d.member(t, "20431")
	if roberto.Role != models.RoleMessagesOnly || roberto.AccessState != models.AccessWaiting {
		t.Errorf("Roberto is %s/%s, want messages_only/aguardando", roberto.Role, roberto.AccessState)
	}
	d.client.AssertDatabaseHas("group_members", db.Values{"group_id": d.group.ID, "user_id": roberto.UserID})
	d.client.AssertDatabaseHas("conversation_members", db.Values{"conversation_id": d.rota.ID, "user_id": roberto.UserID})
	d.client.AssertDatabaseHas("access_codes", db.Values{"user_id": roberto.UserID, "sent_via": "email"})
	d.client.AssertDatabaseMissing("access_codes", db.Values{"code_hash": codes[0].Code})

	d.client.ActingAs(&d.owner).Get("/w/atlas/admin/employees").AssertOK().
		AssertProp("employees.0.name", "Aline Costa").
		AssertProp("employees.0.access_state", "aguardando").
		AssertProp("employees.0.group_name", "Motoristas Curitiba").
		AssertProp("employees.1.contact_email", "roberto@gmail.com")
	// The admin's member list shows the contact e-mail, never the placeholder.
	for _, m := range d.client.ActingAs(&d.owner).Get("/w/atlas/admin").AssertOK().Prop[[]people.Member]("members") {
		if m.Name == "Roberto Nunes" && m.Email != "roberto@gmail.com" || m.Name == "Aline Costa" && m.Email != "" {
			t.Errorf("%s shows e-mail %q", m.Name, m.Email)
		}
	}
}

func TestInvalidLinesAreReportedWithoutStoppingTheRest(t *testing.T) {
	d := newDepot(t)
	d.add(t, people.NewEmployee{Name: "Sandro Reis", EmployeeNumber: "20120"})

	res := d.client.ActingAs(&d.owner).From("/w/atlas/admin/employees").PostJSON("/w/atlas/admin/employees", map[string]any{
		"group_id": d.group.ID,
		"lines": []people.NewEmployee{
			{Name: "Wellington Silva", EmployeeNumber: "20877"},
			{Name: "Diego", EmployeeNumber: "19554"},
			{Name: "Lucas Araújo", EmployeeNumber: "12"},
			{Name: "Thiago Santos", EmployeeNumber: "21003", Email: "não-é-email"},
			{Name: "Outro Sandro", EmployeeNumber: "20120"},
			{Name: "Fernanda Rocha", EmployeeNumber: "20877"},
		},
	})

	if codes := res.Flash[[]people.IssuedCode]("codes"); len(codes) != 1 || codes[0].Name != "Wellington Silva" {
		t.Errorf("codes = %+v, want only Wellington's", codes)
	}
	want := []people.LineError{
		{Line: 2, Name: "Diego", Message: "Precisa de nome e sobrenome."},
		{Line: 3, Name: "Lucas Araújo", Message: "A matrícula tem de 4 a 6 dígitos."},
		{Line: 4, Name: "Thiago Santos", Message: "E-mail inválido."},
		{Line: 5, Name: "Outro Sandro", Message: "Matrícula já cadastrada."},
		{Line: 6, Name: "Fernanda Rocha", Message: "Matrícula já cadastrada."},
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

	codes := d.add(t, people.NewEmployee{Name: `=HYPERLINK("http://x.io","Ana Lima")`, EmployeeNumber: "+20999"},
		people.NewEmployee{Name: "@Bruno Dias", EmployeeNumber: "20998", Email: "-bruno@x.com"})

	if len(codes) != 2 {
		t.Fatalf("codes = %+v, want both lines added", codes)
	}
	d.client.AssertDatabaseHas("users", db.Values{"name": `HYPERLINK("http://x.io","Ana Lima")`})
	d.client.AssertDatabaseHas("users", db.Values{"name": "Bruno Dias"})
	d.client.AssertDatabaseHas("workspace_members", db.Values{"employee_number": "20999"})
	d.client.AssertDatabaseHas("workspace_members", db.Values{"contact_email": "bruno@x.com"})
}

func TestAnEmployeeLogsInWithTheCodeOnce(t *testing.T) {
	d := newDepot(t)
	code := d.add(t, people.NewEmployee{Name: "Roberto Nunes", EmployeeNumber: "20431"})[0].Code
	roberto := d.member(t, "20431")
	phone := d.client.NewBrowser()

	phone.From("/login/code").PostJSON("/login/code/preview", map[string]string{"code": code[3:]}).
		AssertFlash("preview.workspace", "Atlas").AssertFlash("preview.group", "Motoristas Curitiba")
	phone.WithoutRedirects().PostJSON("/login/code", map[string]string{"code": code}).AssertRedirect("/w/atlas")
	phone.Get("/w/atlas/c/"+itoa(d.rota.ID)).AssertOK().AssertProp("role", "messages_only")

	if d.member(t, "20431").AccessState != models.AccessActive {
		t.Error("the first use didn't mark the employee active")
	}
	d.client.AssertDatabaseMissing("access_codes", db.Values{"user_id": roberto.UserID, "used_at": nil})
	d.client.NewBrowser().From("/login/code").PostJSON("/login/code", map[string]string{"code": code}).
		AssertInvalidMessage("code", codelogins.InvalidMessage).AssertGuest()
}

func TestACodeExpiresAfterSevenDays(t *testing.T) {
	d := newDepot(t)
	code := d.add(t, people.NewEmployee{Name: "Thiago Santos", EmployeeNumber: "21003"})[0].Code

	d.client.Travel(7*24*time.Hour + time.Minute)

	d.client.NewBrowser().From("/login/code").PostJSON("/login/code", map[string]string{"code": code}).
		AssertInvalidMessage("code", codelogins.ExpiredMessage).AssertGuest()
	d.client.ActingAs(&d.owner).Get("/w/atlas/admin/employees").AssertProp("employees.0.access_state", "expirado")
}

func TestANewCodeReplacesTheOldOne(t *testing.T) {
	d := newDepot(t)
	old := d.add(t, people.NewEmployee{Name: "Lucas Araújo", EmployeeNumber: "20902", Email: "lucas@gmail.com"})[0].Code
	lucas := d.member(t, "20902")

	d.client.ActingAs(&d.owner).From("/w/atlas/admin/employees").PostJSON(d.path(lucas, "/codes"), map[string]bool{"send": true}).
		AssertFlash("toast", "Novo código enviado para Lucas Araújo")
	sent := d.emails.Queued[mails.AccessCode]()
	fresh := sent[len(sent)-1].Mailable.Code

	d.client.NewBrowser().From("/login/code").PostJSON("/login/code", map[string]string{"code": old}).
		AssertInvalidMessage("code", codelogins.InvalidMessage)
	d.client.NewBrowser().WithoutRedirects().PostJSON("/login/code", map[string]string{"code": fresh}).AssertRedirect("/w/atlas")

	// "Gerar novo código" shows it instead of e-mailing it.
	res := d.client.ActingAs(&d.owner).From("/w/atlas/admin/employees").PostJSON(d.path(lucas, "/codes"), map[string]bool{})
	if codes := res.Flash[[]people.IssuedCode]("codes"); len(codes) != 1 || codes[0].Emailed {
		t.Errorf("codes = %+v, want one shown, not e-mailed", codes)
	}
}

func TestBlockingEndsTheSessionAtOnceAndUnblockingLetsTheEmployeeBack(t *testing.T) {
	d := newDepot(t)
	code := d.add(t, people.NewEmployee{Name: "Diego Martins", EmployeeNumber: "19554"})[0].Code
	diego := d.member(t, "19554")
	phone := d.client.NewBrowser()
	phone.WithoutRedirects().PostJSON("/login/code", map[string]string{"code": code}).AssertRedirect("/w/atlas")
	phone.Get("/w/atlas").AssertOK()

	d.client.ActingAs(&d.owner).From("/w/atlas/admin/employees").Post(d.path(diego, "/block"), nil).AssertFlash("toast", "Diego Martins bloqueado")

	phone.WithoutRedirects().Get("/w/atlas").AssertRedirect("/login")
	d.client.ActingAs(&d.owner).Get("/w/atlas/admin/employees").AssertProp("employees.0.access_state", "bloqueado")
	d.client.AssertDatabaseHas("audit_log", db.Values{"action": "member.blocked", "target_id": diego.ID})
	// A blocked employee gets no code.
	d.client.ActingAs(&d.owner).From("/w/atlas/admin/employees").PostJSON(d.path(diego, "/codes"), map[string]bool{}).AssertForbidden()

	d.client.ActingAs(&d.owner).From("/w/atlas/admin/employees").Delete(d.path(diego, "/block")).AssertFlash("toast", "Diego Martins desbloqueado")
	res := d.client.ActingAs(&d.owner).From("/w/atlas/admin/employees").PostJSON(d.path(diego, "/codes"), map[string]bool{})
	fresh := res.Flash[[]people.IssuedCode]("codes")[0].Code
	d.client.NewBrowser().WithoutRedirects().PostJSON("/login/code", map[string]string{"code": fresh}).AssertRedirect("/w/atlas")
}

func TestPromotingAnEmployeeTakesThemOffTheList(t *testing.T) {
	d := newDepot(t)
	d.add(t, people.NewEmployee{Name: "Jéssica Lopes", EmployeeNumber: "20990"})
	jessica := d.member(t, "20990")

	d.client.ActingAs(&d.owner).From("/w/atlas/admin/employees").PatchJSON("/w/atlas/admin/members/"+itoa(jessica.ID), map[string]string{"role": "member"}).
		AssertFlash("toast", "Jéssica Lopes agora é membro")
	d.client.ActingAs(&d.owner).Get("/w/atlas/admin/employees").AssertProp("employees", []any{})
}

func TestTheCodeLoginPageTakesTheCode(t *testing.T) {
	client := tests.New(t)
	client.Get("/login/code").AssertOK()
	client.From("/login/code").Post("/login/code", url.Values{"code": {"AT-ZZZZZ"}}).AssertInvalidMessage("code", codelogins.InvalidMessage)
}

func itoa(id int64) string { return strconv.FormatInt(id, 10) }
