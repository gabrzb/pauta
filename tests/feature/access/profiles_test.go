package access_test

import (
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheAdminSeesEachProfile(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	ws := tests.Workspace(t, client, &owner, "Atlas")
	tests.Member(t, client, ws, models.RoleMessagesOnly)
	tests.Member(t, client, ws, models.RoleMessagesOnly)

	client.ActingAs(&owner).Get("/w/atlas/admin/perfis").AssertOK().
		AssertInertia("Access/Profiles").
		AssertProp("profiles.messages_only", matrix[models.RoleMessagesOnly]).
		AssertProp("profiles.guest", matrix[models.RoleGuest]).
		AssertProp("profiles.member", matrix[models.RoleMember]).
		AssertPropMissing("profiles.admin").
		AssertProp("counts", map[string]int{"owner": 1, "messages_only": 2}).
		AssertProp("groups", []any{})
}

func TestTheAdminSavesAProfile(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	ws := tests.Workspace(t, client, &owner, "Atlas")
	user, _ := tests.Member(t, client, ws, models.RoleMessagesOnly)
	want := allowed(models.PermReact, models.PermDirectory)

	client.ActingAs(&owner).From("/w/atlas/admin/perfis").
		PutJSON("/w/atlas/admin/perfis/messages_only", map[string]any{"permissions": want}).
		AssertOK().AssertFlash("success", "Perfil Só mensagens salvo").
		AssertProp("profiles.messages_only", want)

	client.AssertDatabaseHas("audit_log", db.Values{"actor_id": owner.ID, "action": "profile.updated"})
	client.ActingAs(&user).Get("/w/atlas/atividade").AssertProp("can", want)
	client.AssertDatabaseHas("role_permissions", db.Values{"role": "member", "permission": "attachments", "allowed": true})
}

func TestOnlyConfigurableRolesHaveAProfile(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	tests.Workspace(t, client, &owner, "Atlas")

	for _, role := range []string{"owner", "admin", "chefe"} {
		client.ActingAs(&owner).PutJSON("/w/atlas/admin/perfis/"+role, map[string]any{"permissions": allowed()}).AssertNotFound()
	}
	client.AssertDatabaseCount("audit_log", 0)
}
