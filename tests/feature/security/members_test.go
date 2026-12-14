package security_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func memberPath(m models.WorkspaceMember) string {
	return fmt.Sprintf("/w/atlas/admin/membros/%d", m.ID)
}

// memberActions sends each of the admin's actions on the member at path.
func memberActions(client *laraveltest.Client, path string) []*webtest.Response {
	return []*webtest.Response{
		client.Patch(path, url.Values{"role": {"guest"}}),
		client.Post(path+"/senha", nil),
		client.Delete(path),
	}
}

func TestMemberActionsDontReachAnotherWorkspace(t *testing.T) {
	client := tests.New(t)
	ana := client.Create(factories.User)
	tests.Workspace(t, client, &ana, "Atlas")
	bruno := client.Create(factories.User)
	feira := tests.Workspace(t, client, &bruno, "Feira")
	_, stranger := tests.Member(t, client, feira, models.RoleMember)

	for _, res := range memberActions(client.ActingAs(&ana), memberPath(stranger)) {
		res.AssertNotFound()
	}
	client.AssertDatabaseHas("workspace_members", db.Values{"id": stranger.ID, "role": "member", "removed_at": nil})
	client.AssertDatabaseCount("audit_log", 0)
}

func TestTheOwnerCantBeDemotedOrRemoved(t *testing.T) {
	client := tests.New(t)
	ana := client.Create(factories.User)
	ws := tests.Workspace(t, client, &ana, "Atlas")
	admin, _ := tests.Member(t, client, ws, models.RoleAdmin)
	owner, err := models.ActiveMembers().WhereEq("user_id", ana.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	for _, res := range memberActions(client.ActingAs(&admin), memberPath(owner)) {
		res.AssertForbidden()
	}
	client.AssertDatabaseHas("workspace_members", db.Values{"user_id": ana.ID, "role": "owner", "removed_at": nil})
}

func TestNobodyChangesTheirOwnAccess(t *testing.T) {
	client := tests.New(t)
	ana := client.Create(factories.User)
	ws := tests.Workspace(t, client, &ana, "Atlas")
	admin, member := tests.Member(t, client, ws, models.RoleAdmin)

	for _, res := range memberActions(client.ActingAs(&admin), memberPath(member)) {
		res.AssertForbidden()
	}
	client.AssertDatabaseHas("workspace_members", db.Values{"id": member.ID, "role": "admin", "removed_at": nil})
}

func TestNonAdminsCantCallTheAdminActions(t *testing.T) {
	client := tests.New(t)
	ana := client.Create(factories.User)
	ws := tests.Workspace(t, client, &ana, "Atlas")
	_, target := tests.Member(t, client, ws, models.RoleGuest)

	for _, role := range []models.Role{models.RoleMember, models.RoleGuest, models.RoleMessagesOnly} {
		user, _ := tests.Member(t, client, ws, role)
		as := client.ActingAs(&user)
		for _, res := range memberActions(as, memberPath(target)) {
			res.AssertForbidden()
		}
		as.Post("/w/atlas/admin/convites", url.Values{"emails[]": {"x@fora.com"}}).AssertForbidden()
		as.PutJSON("/w/atlas/admin/perfis/member", map[string]any{"permissions": map[string]bool{}}).AssertForbidden()
		as.Get("/w/atlas/admin").AssertForbidden().
			AssertInertia("Error").AssertProp("error.message", "Só administradores acessam esta parte do workspace.")
	}
	client.AssertDatabaseHas("role_permissions", db.Values{"role": "member", "permission": "directory", "allowed": true})
	client.AssertDatabaseCount("invites", 1)
}

func TestARemovedMemberLosesTheOpenSession(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	ana := client.Create(factories.User)
	ws := tests.Workspace(t, client, &ana, "Atlas")
	bruno, member := tests.Member(t, client, ws, models.RoleMember)
	browser := client.NewBrowser()
	remember := tests.LogIn(t, browser, emails, &bruno).Cookie("remember_web").Value
	browser.Get("/w/atlas").AssertOK()

	client.ActingAs(&ana).Delete(memberPath(member)).AssertOK()

	browser.WithoutRedirects().Get("/w/atlas").AssertRedirect("/entrar")
	client.NewBrowser().WithCookie("remember_web", remember).WithoutRedirects().Get("/w/atlas").AssertRedirect("/entrar")
}

// shortcut: messages arrive in Task 7, which should add one here and check it survives the removal.
func TestARemovalKeepsThePersonForTheirMessages(t *testing.T) {
	client := tests.New(t)
	ana := client.Create(factories.User)
	ws := tests.Workspace(t, client, &ana, "Atlas")
	bruno, member := tests.Member(t, client, ws, models.RoleMember)

	client.ActingAs(&ana).Delete(memberPath(member)).AssertOK()

	client.AssertDatabaseHas("users", db.Values{"id": bruno.ID, "name": bruno.Name})
	client.AssertDatabaseHas("workspace_members", db.Values{"id": member.ID, "user_id": bruno.ID})
}

func TestARemovedMemberCantComeBackWithAnOldInvite(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	ana := client.Create(factories.User)
	ws := tests.Workspace(t, client, &ana, "Atlas")
	bruno, member := tests.Member(t, client, ws, models.RoleMember)
	client.ActingAs(&ana).Post("/w/atlas/admin/convites", url.Values{"emails[]": {bruno.Email}}).AssertOK()
	before := tests.LastInvite(t, emails)

	client.ActingAs(&ana).Delete(memberPath(member)).AssertOK()

	for _, code := range []string{tests.LinkCode(t, client, ws), before} {
		client.ActingAs(&bruno).Get("/convite/"+code).AssertProp("invite", nil)
		client.ActingAs(&bruno).WithoutRedirects().Post("/convite/"+code, nil).AssertRedirect("/convite/" + code)
	}
	client.AssertDatabaseMissing("workspace_members", db.Values{"id": member.ID, "removed_at": nil})
}
