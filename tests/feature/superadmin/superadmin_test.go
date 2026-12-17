package superadmin_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/mails"
	"app/models"
	"app/services/people"
	"app/services/workspaces"
	"app/tests"
)

func TestTheCommandGrantsAndRevokesSuperadmin(t *testing.T) {
	client := tests.New(t)
	ana := client.Create(factories.User, func(u *models.User) { u.Email = "ana@pauta.app" })

	client.Command("superadmin ANA@pauta.app").AssertSuccessful()
	client.AssertDatabaseHas("users", db.Values{"id": ana.ID, "superadmin": true})

	client.Command("superadmin ana@pauta.app --revoke").AssertSuccessful()
	client.AssertDatabaseHas("users", db.Values{"id": ana.ID, "superadmin": false})
}

func TestTheCommandRefusesAnAccountThatCannotBeSuperadmin(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	ws := tests.Workspace(t, client, &owner, "Atlas")
	unverified := client.Create(factories.User.State(factories.Unverified))
	member, _ := tests.Member(t, client, ws, models.RoleMember)
	waiting, membership := tests.Member(t, client, ws, models.RoleMessagesOnly)
	if err := model.Update(client.Context(), &membership, db.Values{"access_state": models.AccessWaiting}); err != nil {
		t.Fatal(err)
	}

	for email, reason := range map[string]string{
		"ninguem@pauta.app": "no account",
		unverified.Email:    "confirmed",
		member.Email:        "workspace",
		waiting.Email:       "workspace",
	} {
		client.Command("superadmin " + email).AssertFailed().AssertErrorOutputContains(reason)
	}
	client.AssertDatabaseMissing("users", db.Values{"superadmin": true})
}

func TestASuperadminCannotBeAddedAsAnEmployee(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	tests.Workspace(t, client, &owner, "Atlas")
	root := newSuperadmin(t, client)

	client.ActingAs(&owner).From("/w/atlas/admin/employees").PostJSON("/w/atlas/admin/employees", map[string]any{
		"lines": []people.NewEmployee{{Name: "Rui Costa", EmployeeNumber: "1234", Email: root.Email}},
	}).AssertOK()

	client.AssertDatabaseMissing("workspace_members", db.Values{"user_id": root.ID})
}

func newSuperadmin(t *testing.T, client *laraveltest.Client) models.User {
	t.Helper()

	return client.Create(factories.User.State(factories.Superadmin))
}

const createPath = "/superadmin/workspaces"

func create(client *laraveltest.Client, user *models.User, form map[string]any) *webtest.Response {
	return client.ActingAs(user).From("/superadmin").PostJSON(createPath, form)
}

func TestOnlyASuperadminReachesTheSuperadminArea(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	ws := tests.Workspace(t, client, &owner, "Atlas")
	outsider := client.Create(factories.User)

	for _, user := range []*models.User{&owner, &outsider} {
		for _, page := range []string{"", "/settings", "/mail", "/history", "/history/export", "/workspaces/export"} {
			client.ActingAs(user).Get("/superadmin" + page).AssertForbidden()
		}
		create(client, user, map[string]any{"name": "Feira", "admin_email": "ana@feira.com.br"}).AssertForbidden()
		client.ActingAs(user).PostJSON(adminsPath(ws.ID), map[string]any{"email": "ana@feira.com.br"}).AssertForbidden()
		client.ActingAs(user).DeleteJSON(adminsPath(ws.ID), map[string]any{"email": "ana@feira.com.br"}).AssertForbidden()
		client.ActingAs(user).PostJSON(suspensionPath(ws.ID), nil).AssertForbidden()
		client.ActingAs(user).DeleteJSON(suspensionPath(ws.ID), nil).AssertForbidden()
	}

	client.AssertDatabaseCount("workspaces", 1)
	client.AssertDatabaseCount("invites", 1)
}

func TestASuperadminCreatesAWorkspaceForItsAdmin(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	root := newSuperadmin(t, client)
	carla := client.Create(factories.User, func(u *models.User) { u.Name = "Carla Mendes"; u.Email = "carla@atlaslog.com.br" })

	create(client, &root, map[string]any{
		"name": "  Atlas   Logística ", "admin_email": " Carla@Atlaslog.com.br ",
		// Fields the form doesn't have change nothing.
		"domain": "fora.com", "created_by": carla.ID, "role": "owner", "user_id": root.ID,
	}).AssertOK().AssertInertia("Superadmin/Workspaces").
		AssertFlash("success", "Workspace Atlas Logística criado. Convite enviado a carla@atlaslog.com.br").
		AssertProp("workspaces.data.0.name", "Atlas Logística").
		AssertProp("workspaces.data.0.admins", []any{}).
		AssertProp("workspaces.data.0.pending_admins", []any{"carla@atlaslog.com.br"})
	client.AssertDatabaseHas("workspaces", db.Values{"slug": "atlas-logistica", "name": "Atlas Logística", "domain": "atlaslog.com.br", "created_by": root.ID})
	client.AssertDatabaseCount("workspace_members", 0)

	code := tests.LastInvite(t, emails)
	client.ActingAs(&root).Get("/superadmin").AssertDontSee(code)
	ws, err := model.Query[models.Workspace]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	// The same invite sent twice is answered once.
	if err := workspaces.InviteAdmin(client.Context(), &ws, &root, carla.Email); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&carla).Post("/invite/"+code, nil).AssertOK()

	link, err := model.Query[models.Invite]().WhereNull("email").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&root).Get("/superadmin").AssertOK().AssertDontSee(link.Code).
		AssertProp("workspaces.data.0.admins", []any{"Carla Mendes"}).
		AssertProp("workspaces.data.0.pending_admins", []any{})
}

func TestCreatingAWorkspaceValidatesTheForm(t *testing.T) {
	client := tests.New(t)
	root := newSuperadmin(t, client)
	bruno := client.Create(factories.User, func(u *models.User) { u.Name = "Bruno Lima" })
	tests.Workspace(t, client, &bruno, "Feira")

	for _, c := range []struct{ name, email, field, message string }{
		{"", "ana@atlas.com.br", "name", "Dê um nome ao workspace."},
		{"!!", "ana@atlas.com.br", "name", "Use ao menos uma letra ou número no nome."},
		{"Atlas", "", "admin_email", "Informe o e-mail do administrador."},
		{"Atlas", "ana", "admin_email", "E-mail inválido."},
		{"Atlas", bruno.Email, "admin_email", "Bruno Lima já administra outro workspace."},
		{"Atlas", root.Email, "admin_email", "Esta conta é de superadmin e não participa de workspaces."},
	} {
		create(client, &root, map[string]any{"name": c.name, "admin_email": c.email}).AssertInvalidMessage(c.field, c.message)
	}
	client.AssertDatabaseCount("workspaces", 1)
}

func TestASuperadminInvitesAnotherAdmin(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	root := newSuperadmin(t, client)
	owner := client.Create(factories.User)
	ws := tests.Workspace(t, client, &owner, "Atlas")
	bruno := client.Create(factories.User, func(u *models.User) { u.Name = "Bruno Lima" })
	tests.Workspace(t, client, &bruno, "Feira")
	invite := func(id int64, email string) *webtest.Response {
		return client.ActingAs(&root).From("/superadmin").PostJSON(adminsPath(id), map[string]any{"email": email})
	}

	invite(ws.ID, " Ana@atlas.com.br").AssertOK().AssertFlash("success", "Convite enviado a ana@atlas.com.br")
	emails.AssertQueued(func(_ mails.Invite, email mail.QueuedEmail) bool { return email.HasTo("ana@atlas.com.br") })
	client.AssertDatabaseHas("invites", db.Values{"workspace_id": ws.ID, "email": "ana@atlas.com.br", "role": "admin"})

	// Both invites still work, so both show; one sent twice shows once.
	invite(ws.ID, "errado@atlas.com.br").AssertOK()
	invite(ws.ID, "ana@atlas.com.br").AssertOK().
		AssertProp("workspaces.data.0.pending_admins", []any{"ana@atlas.com.br", "errado@atlas.com.br"})

	invite(ws.ID, "").AssertInvalidMessage("email", "Informe o e-mail do administrador.")
	invite(ws.ID, bruno.Email).AssertInvalidMessage("email", "Bruno Lima já administra outro workspace.")
	invite(ws.ID, root.Email).AssertInvalidMessage("email", "Esta conta é de superadmin e não participa de workspaces.")
	invite(0, "ana@atlas.com.br").AssertNotFound()
}

func TestASuperadminSeesNoWorkspace(t *testing.T) {
	client := tests.New(t)
	root := newSuperadmin(t, client)
	if _, err := workspaces.Create(client.Context(), &root, "Atlas", "ana@atlas.com.br"); err != nil {
		t.Fatal(err)
	}

	for _, path := range []string{"/w/atlas", "/w/atlas/admin", "/w/atlas/files"} {
		client.ActingAs(&root).Get(path).AssertNotFound()
	}
	client.ActingAs(&root).WithoutRedirects().Get("/home").AssertRedirect("/superadmin")
}

func adminsPath(id int64) string { return fmt.Sprintf("/superadmin/workspaces/%d/admins", id) }
