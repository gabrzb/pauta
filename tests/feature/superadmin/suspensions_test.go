package superadmin_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/services/identity"
	"app/services/workspaces"
	"app/tests"
)

func TestASuspendedWorkspaceIsClosedToEveryoneUntilReactivated(t *testing.T) {
	client := tests.New(t)
	root := newSuperadmin(t, client)
	owner := client.Create(factories.User)
	ws := tests.Workspace(t, client, &owner, "Atlas")
	stranger := client.Create(factories.User)
	link, err := workspaces.LinkCode(client.Context(), ws.ID)
	if err != nil {
		t.Fatal(err)
	}
	employee, membership := tests.Member(t, client, ws, models.RoleMessagesOnly)
	if err := model.Update(client.Context(), &membership, db.Values{"access_state": models.AccessWaiting}); err != nil {
		t.Fatal(err)
	}
	code, err := identity.IssueAccessCode(client.Context(), ws.ID, employee.ID)
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&root).From("/superadmin").PostJSON(suspensionPath(ws.ID), nil).AssertOK().
		AssertFlash("success", "Workspace Atlas suspenso").AssertProp("workspaces.data.0.suspended", true)
	client.ActingAs(&root).From("/superadmin").PostJSON(suspensionPath(ws.ID), nil).AssertOK()
	client.AssertDatabaseCount("audit_log", 1)

	client.ActingAs(&owner).WithoutRedirects().Get("/w/atlas/people").AssertRedirect("/home")
	client.ActingAs(&owner).Get("/home").AssertOK().AssertInertia("Workspaces/None").AssertProp("suspended", []any{"Atlas"})
	client.ActingAs(&stranger).Get("/w/atlas").AssertNotFound()
	client.ActingAs(&stranger).Get("/home").AssertOK().AssertProp("suspended", []any{})
	if _, err := workspaces.Accept(client.Context(), &stranger, link); err != workspaces.ErrInvalidInvite {
		t.Errorf("an invite to a suspended workspace: want ErrInvalidInvite, got %v", err)
	}
	if _, err := identity.FindAccessCode(client.Context(), code); err != identity.ErrInvalidCode {
		t.Errorf("an access code of a suspended workspace: want ErrInvalidCode, got %v", err)
	}
	client.ActingAs(&root).From("/superadmin").PostJSON(adminsPath(ws.ID), map[string]any{"email": "ana@atlas.com.br"}).
		AssertInvalidMessage("email", "Este workspace está suspenso. Reative-o antes de convidar.")

	client.ActingAs(&root).From("/superadmin").DeleteJSON(suspensionPath(ws.ID), nil).AssertOK().
		AssertFlash("success", "Workspace Atlas reativado")
	client.ActingAs(&owner).Get("/w/atlas/people").AssertOK()
	if _, err := identity.FindAccessCode(client.Context(), code); err != nil {
		t.Errorf("the access code should work again, got %v", err)
	}
	if _, err := workspaces.Accept(client.Context(), &stranger, link); err != nil {
		t.Errorf("the invite should work again, got %v", err)
	}
	client.ActingAs(&root).PostJSON(suspensionPath(0), nil).AssertNotFound()
}

func TestACanceledInviteStopsWorking(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	root := newSuperadmin(t, client)
	ana := client.Create(factories.User, func(u *models.User) { u.Email = "ana@atlas.com.br" })
	ws, err := workspaces.Create(client.Context(), &root, "Atlas", ana.Email)
	if err != nil {
		t.Fatal(err)
	}
	code := tests.LastInvite(t, emails)
	cancel := func() {
		t.Helper()
		client.ActingAs(&root).From("/superadmin").DeleteJSON(adminsPath(ws.ID), map[string]any{"email": ana.Email}).AssertOK().
			AssertProp("workspaces.data.0.pending_admins", []any{})
	}

	cancel()
	cancel()
	client.AssertDatabaseHas("audit_log", db.Values{"workspace_id": ws.ID, "action": "admin.invite_canceled"})
	// The workspace, its invite and one cancellation.
	client.AssertDatabaseCount("audit_log", 3)
	if _, err := workspaces.Accept(client.Context(), &ana, code); err != workspaces.ErrInvalidInvite {
		t.Errorf("want ErrInvalidInvite, got %v", err)
	}

	// One already accepted stays, and so does its admin.
	if err := workspaces.InviteAdmin(client.Context(), ws, &root, ana.Email); err != nil {
		t.Fatal(err)
	}
	if _, err := workspaces.Accept(client.Context(), &ana, tests.LastInvite(t, emails)); err != nil {
		t.Fatal(err)
	}
	cancel()
	client.AssertDatabaseHas("workspace_members", db.Values{"workspace_id": ws.ID, "user_id": ana.ID, "role": "admin"})
	client.AssertDatabaseHas("invites", db.Values{"workspace_id": ws.ID, "email": ana.Email})
}

func suspensionPath(id int64) string { return fmt.Sprintf("/superadmin/workspaces/%d/suspension", id) }
