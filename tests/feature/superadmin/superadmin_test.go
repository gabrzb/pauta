package superadmin_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/services/people"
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
