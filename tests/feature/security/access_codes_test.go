package security_test

import (
	"fmt"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/handlers/codelogins"
	"app/lang"
	"app/models"
	"app/services/identity"
	"app/services/people"
	"app/tests"
)

func TestAccessCodesCantBeGuessedOverAndOver(t *testing.T) {
	client := tests.New(t)
	ana := client.Create(factories.User)
	tests.Workspace(t, client, &ana, "Atlas")
	code := tests.Employees(t, client, mailtest.New(client), &ana, "atlas", 0, people.NewEmployee{Name: "Roberto Nunes", EmployeeNumber: "20431", Email: "roberto@gmail.com"})[0]
	guesser := client.NewBrowser().From("/login/code")

	for i := range 10 {
		path := "/login/code"
		if i%2 == 0 {
			path = "/login/code/preview"
		}
		guesser.PostJSON(path, map[string]string{"code": fmt.Sprintf("AT-ZZZZZZ%02d", i)}).AssertInvalidMessage("code", lang.In(lang.Portuguese, codelogins.InvalidMessage))
	}

	guesser.PostJSON("/login/code", map[string]string{"code": code}).AssertInvalid("code").AssertGuest()
	client.AssertDatabaseHas("access_codes", db.Values{"used_at": nil})
}

func TestAccessCodesCantBeGuessedFromManyAddresses(t *testing.T) {
	client := tests.New(t)
	for i := range identity.AccessCodeTriesPerHour {
		if err := identity.AttemptAccessCode(client.Context(), fmt.Sprintf("ip-%d", i)); err != nil {
			t.Fatal(err)
		}
	}

	client.From("/login/code").PostJSON("/login/code", map[string]string{"code": "AT-ZZZZZZZZ"}).
		AssertInvalid("code").AssertSee("Muitas tentativas")
}

func TestAPreviewDoesntForgiveTheGuesses(t *testing.T) {
	client := tests.New(t)
	ana := client.Create(factories.User)
	tests.Workspace(t, client, &ana, "Atlas")
	code := tests.Employees(t, client, mailtest.New(client), &ana, "atlas", 0, people.NewEmployee{Name: "Roberto Nunes", EmployeeNumber: "20431", Email: "roberto@gmail.com"})[0]
	guesser := client.NewBrowser().From("/login/code")

	for i := range 9 {
		guesser.PostJSON("/login/code", map[string]string{"code": fmt.Sprintf("AT-ZZZZZZ%02d", i)}).AssertInvalid("code")
	}
	guesser.PostJSON("/login/code/preview", map[string]string{"code": code}).AssertValid()

	guesser.PostJSON("/login/code", map[string]string{"code": code}).AssertInvalid("code").AssertGuest()
}

func TestAnAccessCodeRemovesThePasswordOfAnUnverifiedAccount(t *testing.T) {
	client := tests.New(t)
	ana := client.Create(factories.User)
	tests.Workspace(t, client, &ana, "Atlas")
	squatter := client.Create(factories.User.State(factories.Unverified))
	code := tests.Employees(t, client, mailtest.New(client), &ana, "atlas", 0, people.NewEmployee{Name: "Roberto Nunes", EmployeeNumber: "20431", Email: squatter.Email})[0]

	client.NewBrowser().WithoutRedirects().PostJSON("/login/code", map[string]string{"code": code}).AssertRedirect("/login/code/password")

	client.AssertDatabaseHas("users", db.Values{"id": squatter.ID, "password": nil})
}

func TestABlockedOrRemovedEmployeesCodeLetsNobodyIn(t *testing.T) {
	client := tests.New(t)
	ana := client.Create(factories.User)
	ws := tests.Workspace(t, client, &ana, "Atlas")
	codes := tests.Employees(t, client, mailtest.New(client), &ana, "atlas", 0,
		people.NewEmployee{Name: "Diego Martins", EmployeeNumber: "19554", Email: "diego@gmail.com"},
		people.NewEmployee{Name: "Sandro Reis", EmployeeNumber: "20120", Email: "sandro@gmail.com"})
	if _, err := model.Query[models.WorkspaceMember]().WhereEq("workspace_id", ws.ID).WhereEq("employee_number", "19554").
		Update(client.Context(), db.Values{"access_state": models.AccessBlocked}); err != nil {
		t.Fatal(err)
	}
	if _, err := model.Query[models.WorkspaceMember]().WhereEq("workspace_id", ws.ID).WhereEq("employee_number", "20120").
		Update(client.Context(), db.Values{"removed_at": date.Now(client.Context())}); err != nil {
		t.Fatal(err)
	}

	for _, c := range codes {
		browser := client.NewBrowser().From("/login/code")
		browser.PostJSON("/login/code/preview", map[string]string{"code": c}).AssertInvalidMessage("code", lang.In(lang.Portuguese, codelogins.InvalidMessage))
		browser.PostJSON("/login/code", map[string]string{"code": c}).AssertInvalidMessage("code", lang.In(lang.Portuguese, codelogins.InvalidMessage)).AssertGuest()
	}
}

func TestABlockedEmployeeLosesTheirChannelsAtOnce(t *testing.T) {
	client := tests.New(t, withReverb)
	ana := client.Create(factories.User)
	ws := tests.Workspace(t, client, &ana, "Atlas")
	code := tests.Employees(t, client, mailtest.New(client), &ana, "atlas", 0, people.NewEmployee{Name: "Diego Martins", EmployeeNumber: "19554", Email: "diego@gmail.com"})[0]
	client.NewBrowser().PostJSON("/login/code", map[string]string{"code": code})
	member, err := model.Query[models.WorkspaceMember]().WhereEq("employee_number", "19554").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	diego, err := model.Find[models.User](client.Context(), member.UserID)
	if err != nil {
		t.Fatal(err)
	}
	routes := tests.Channel(t, client, ws, "rotas", false, &ana, &diego)
	subscribe(client, &diego, fmt.Sprintf("private-conversations.%d", routes.ID)).AssertOK()

	client.ActingAs(&ana).From("/w/atlas/admin/employees").Post(fmt.Sprintf("/w/atlas/admin/employees/%d/block", member.ID), nil).AssertOK()

	subscribe(client, &diego, fmt.Sprintf("private-conversations.%d", routes.ID)).AssertForbidden()
	subscribe(client, &diego, "presence-workspaces.atlas").AssertForbidden()
	client.ActingAs(&diego).Get("/w/atlas").AssertNotFound()
}

func TestEmployeeActionsStayInTheAdminsWorkspace(t *testing.T) {
	client := tests.New(t)
	ana := client.Create(factories.User)
	ws := tests.Workspace(t, client, &ana, "Atlas")
	carla, carlaMember := tests.Member(t, client, ws, models.RoleMember)
	bruno := client.Create(factories.User)
	tests.Workspace(t, client, &bruno, "Feira")
	emails := mailtest.New(client)
	tests.Employees(t, client, emails, &bruno, "feira", 0, people.NewEmployee{Name: "Lucas Araújo", EmployeeNumber: "20902", Email: "lucas@gmail.com"})
	other, err := model.Query[models.WorkspaceMember]().WhereEq("employee_number", "20902").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	tests.Employees(t, client, emails, &ana, "atlas", 0, people.NewEmployee{Name: "Aline Costa", EmployeeNumber: "20311", Email: "aline@gmail.com"})
	mine, err := model.Query[models.WorkspaceMember]().WhereEq("employee_number", "20311").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	admin := client.ActingAs(&ana).From("/w/atlas/admin/employees")
	for _, id := range []int64{other.ID, carlaMember.ID} {
		path := fmt.Sprintf("/w/atlas/admin/employees/%d", id)
		admin.PostJSON(path+"/codes", map[string]bool{}).AssertNotFound()
		admin.Post(path+"/block", nil).AssertNotFound()
		admin.Delete(path + "/block").AssertNotFound()
	}
	feira, err := model.Query[models.Workspace]().WhereEq("slug", "feira").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	group := models.Group{WorkspaceID: feira.ID, Name: "Vendas", Handle: "vendas", Profile: models.RoleMessagesOnly, Color: "#000"}
	if err := model.Create(client.Context(), &group); err != nil {
		t.Fatal(err)
	}
	admin.PostJSON("/w/atlas/admin/employees", map[string]any{"group_id": group.ID, "lines": []people.NewEmployee{{Name: "Paulo Souza", EmployeeNumber: "30001", Email: "paulo@gmail.com"}}}).AssertNotFound()
	client.AssertDatabaseMissing("workspace_members", db.Values{"employee_number": "30001"})

	member := client.ActingAs(&carla).From("/w/atlas")
	path := fmt.Sprintf("/w/atlas/admin/employees/%d", mine.ID)
	member.Get("/w/atlas/admin/employees").AssertForbidden()
	member.PostJSON("/w/atlas/admin/employees", map[string]any{"lines": []people.NewEmployee{{Name: "Paulo Souza", EmployeeNumber: "30001", Email: "paulo@gmail.com"}}}).AssertForbidden()
	member.PostJSON(path+"/codes", map[string]bool{}).AssertForbidden()
	member.Post(path+"/block", nil).AssertForbidden()
}
