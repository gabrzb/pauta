package access_test

import (
	"fmt"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheAdminSeesEachProfile(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	ws := tests.Workspace(t, client, &owner, "Atlas")
	driver, _ := tests.Member(t, client, ws, models.RoleMessagesOnly)
	leader, _ := tests.Member(t, client, ws, models.RoleMessagesOnly)
	client.ActingAs(&owner).PostJSON("/w/atlas/admin/groups", map[string]any{
		"name": "Motoristas", "handle": "motoristas", "profile": models.RoleMessagesOnly, "user_ids": []int64{driver.ID},
	})
	client.ActingAs(&owner).PostJSON("/w/atlas/admin/groups", map[string]any{
		"name": "Turno", "handle": "turno", "profile": models.RoleMember, "user_ids": []int64{leader.ID},
	})

	client.ActingAs(&owner).Get("/w/atlas/admin/roles").AssertOK().
		AssertInertia("Access/Profiles").
		AssertProp("profiles.messages_only", matrix[models.RoleMessagesOnly]).
		AssertProp("profiles.guest", matrix[models.RoleGuest]).
		AssertProp("profiles.member", matrix[models.RoleMember]).
		AssertPropMissing("profiles.admin").
		AssertProp("counts", map[string]int{"owner": 1, "member": 1, "messages_only": 1}).
		AssertProp("groups.0.name", "Motoristas").
		AssertProp("groups.0.profile", models.RoleMessagesOnly).
		AssertProp("groups.0.members", []string{strconv.FormatInt(driver.ID, 10)})
}

func TestTheAdminSavesAProfile(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	ws := tests.Workspace(t, client, &owner, "Atlas")
	user, _ := tests.Member(t, client, ws, models.RoleMessagesOnly)
	want := allowed(models.PermReact, models.PermDirectory)

	client.ActingAs(&owner).From("/w/atlas/admin/roles").
		PutJSON("/w/atlas/admin/roles/messages_only", map[string]any{"permissions": want}).
		AssertOK().AssertFlash("success", "Perfil Só mensagens salvo").
		AssertProp("profiles.messages_only", want)

	client.AssertDatabaseHas("audit_log", db.Values{"actor_id": owner.ID, "action": "profile.updated"})
	client.ActingAs(&user).Get("/w/atlas/activity").AssertProp("can", want)
	client.AssertDatabaseHas("role_permissions", db.Values{"role": "member", "permission": "attachments", "allowed": true})
}

func TestAPermissionTheWorkspaceNeverHadIsSaved(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	tests.Workspace(t, client, &owner, "Atlas")
	if _, err := db.Table("role_permissions").WhereEq("permission", models.PermDirectory).Delete(client.Context()); err != nil {
		t.Fatal(err)
	}
	want := allowed(models.PermAttachments, models.PermReact, models.PermDirectory)

	for range 2 {
		client.ActingAs(&owner).From("/w/atlas/admin/roles").
			PutJSON("/w/atlas/admin/roles/messages_only", map[string]any{"permissions": want}).AssertOK().
			AssertProp("profiles.messages_only", want)
	}
	client.AssertDatabaseCount("audit_log", 1)
	log, err := model.Query[models.AuditLog]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if changes := fmt.Sprint(log.Data.V["changes"]); changes != "map[directory:true]" {
		t.Errorf("changes = %s, want only the directory", changes)
	}
}

func TestOnlyConfigurableRolesHaveAProfile(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	tests.Workspace(t, client, &owner, "Atlas")

	for _, role := range []string{"owner", "admin", "chefe"} {
		client.ActingAs(&owner).PutJSON("/w/atlas/admin/roles/"+role, map[string]any{"permissions": allowed()}).AssertNotFound()
	}
	client.AssertDatabaseCount("audit_log", 0)
}
