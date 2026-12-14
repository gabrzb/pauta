package access_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/services/access"
	"app/tests"
)

func allowed(perms ...models.Permission) map[models.Permission]bool {
	can := map[models.Permission]bool{}
	for _, perm := range models.Permissions {
		can[perm] = false
	}
	for _, perm := range perms {
		can[perm] = true
	}

	return can
}

// The RBAC matrix with the prototype's default profiles.
var matrix = map[models.Role]map[models.Permission]bool{
	models.RoleOwner:        allowed(models.Permissions...),
	models.RoleAdmin:        allowed(models.Permissions...),
	models.RoleMember:       allowed(models.Permissions...),
	models.RoleGuest:        allowed(models.PermAttachments, models.PermReact, models.PermEditOwn, models.PermDMAny),
	models.RoleMessagesOnly: allowed(models.PermAttachments, models.PermReact),
}

var adminPages = []string{"/admin", "/admin/grupos", "/admin/grupos/novo", "/admin/grupos/1", "/admin/funcionarios", "/admin/perfis"}

func TestEachRoleGetsItsPermissions(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	ws := tests.Workspace(t, client, &owner, "Atlas")

	for role, want := range matrix {
		t.Run(string(role), func(t *testing.T) {
			user := owner
			if role != models.RoleOwner {
				user, _ = tests.Member(t, client, ws, role)
			}

			client.ActingAs(&user).Get("/w/atlas/atividade").AssertOK().
				AssertProp("role", role).
				AssertProp("can", want)
		})
	}
}

func TestOnlyOwnerAndAdminsReachTheAdminArea(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	ws := tests.Workspace(t, client, &owner, "Atlas")

	for role := range matrix {
		t.Run(string(role), func(t *testing.T) {
			user := owner
			if role != models.RoleOwner {
				user, _ = tests.Member(t, client, ws, role)
			}
			for _, page := range adminPages {
				res := client.ActingAs(&user).Get("/w/atlas" + page)
				if role.Administers() {
					res.AssertOK()
				} else {
					res.AssertForbidden()
				}
			}
		})
	}
}

func TestAProfileChangeAppliesOnTheNextRequest(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	ws := tests.Workspace(t, client, &owner, "Atlas")
	user, member := tests.Member(t, client, ws, models.RoleMember)
	client.ActingAs(&user).Get("/w/atlas/atividade").AssertProp("can.directory", true)

	_, err := model.Query[models.RolePermission]().
		WhereEq("workspace_id", ws.ID).WhereEq("role", models.RoleMember).WhereEq("permission", models.PermDirectory).
		Update(client.Context(), db.Values{"allowed": false})
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&user).Get("/w/atlas/atividade").AssertProp("can.directory", false)
	client.ActingAs(&user).Get("/w/atlas/admin").AssertForbidden()

	if err := model.Update(client.Context(), &member, db.Values{"role": models.RoleAdmin}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&user).Get("/w/atlas/atividade").AssertProp("role", models.RoleAdmin).AssertProp("can.directory", true)
	client.ActingAs(&user).Get("/w/atlas/admin").AssertOK()
}

func TestProfilesBelongToTheirWorkspace(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	atlas := tests.Workspace(t, client, &owner, "Atlas")
	tests.Workspace(t, client, &owner, "Feira")
	user, _ := tests.Member(t, client, atlas, models.RoleMember)

	_, err := model.Query[models.RolePermission]().
		WhereNe("workspace_id", atlas.ID).WhereEq("permission", models.PermDirectory).
		Update(client.Context(), db.Values{"allowed": false})
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).Get("/w/atlas/atividade").AssertProp("can.directory", true)
}

func TestAuditRecordsTheActorAndTarget(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	ws := tests.Workspace(t, client, &owner, "Atlas")
	_, member := tests.Member(t, client, ws, models.RoleMember)
	actor := &models.Actor{UserID: owner.ID, WorkspaceID: ws.ID, Role: models.RoleOwner}

	if err := access.Audit(client.Context(), actor, "role.changed", "workspace_member", member.ID, map[string]any{"to": "admin"}); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseHas("audit_log", db.Values{"workspace_id": ws.ID, "actor_id": owner.ID, "action": "role.changed", "target_id": member.ID})
}
