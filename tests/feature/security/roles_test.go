package security_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/policies"
	"app/tests"
)

func TestRoleEscalation(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	owner := models.WorkspaceMember{WorkspaceID: 1, UserID: 1, Role: models.RoleOwner}
	admin := models.WorkspaceMember{WorkspaceID: 1, UserID: 2, Role: models.RoleAdmin}
	member := models.WorkspaceMember{WorkspaceID: 1, UserID: 3, Role: models.RoleMember}
	elsewhere := models.WorkspaceMember{WorkspaceID: 2, UserID: 4, Role: models.RoleMember}
	actor := func(m models.WorkspaceMember) *models.Actor {
		return &models.Actor{UserID: m.UserID, WorkspaceID: m.WorkspaceID, Role: m.Role}
	}

	cases := []struct {
		name    string
		by      models.WorkspaceMember
		ability auth.Ability[models.Actor]
		allowed bool
	}{
		{"owner promotes a member", owner, policies.ChangeRole(&member, models.RoleAdmin), true},
		{"admin promotes a member", admin, policies.ChangeRole(&member, models.RoleAdmin), true},
		{"admin removes a member", admin, policies.RemoveMember(&member), true},
		{"admin demotes the owner", admin, policies.ChangeRole(&owner, models.RoleMember), false},
		{"admin removes the owner", admin, policies.RemoveMember(&owner), false},
		{"admin makes a second owner", admin, policies.ChangeRole(&member, models.RoleOwner), false},
		{"owner hands over ownership", owner, policies.ChangeRole(&member, models.RoleOwner), false},
		{"admin changes their own role", admin, policies.ChangeRole(&admin, models.RoleOwner), false},
		{"owner changes their own role", owner, policies.ChangeRole(&owner, models.RoleMember), false},
		{"member promotes themselves", member, policies.ChangeRole(&member, models.RoleAdmin), false},
		{"member demotes the admin", member, policies.ChangeRole(&admin, models.RoleGuest), false},
		{"member removes someone", member, policies.RemoveMember(&admin), false},
		{"owner changes another workspace's member", owner, policies.ChangeRole(&elsewhere, models.RoleGuest), false},
		{"owner removes another workspace's member", owner, policies.RemoveMember(&elsewhere), false},
	}
	for _, c := range cases {
		ok, err := auth.Allows(ctx, actor(c.by), c.ability)
		if err != nil {
			t.Fatal(err)
		}
		if ok != c.allowed {
			t.Errorf("%s: allowed = %v, want %v", c.name, ok, c.allowed)
		}
	}
}

func TestRoleAndWorkspaceInFormsAreIgnored(t *testing.T) {
	client := tests.New(t)
	ana := client.Create(factories.User, func(u *models.User) { u.Email = "ana@atlas.com.br" })
	bruno := client.Create(factories.User, func(u *models.User) { u.Email = "bruno@fora.com" })
	other := tests.Workspace(t, client, &bruno, "Outro")

	client.ActingAs(&ana).Post("/onboarding/workspace", url.Values{
		"name": {"Atlas"}, "role": {"guest"}, "workspace_id": {"1"}, "user_id": {"999"}, "domain": {"fora.com"},
	}).AssertOK()
	client.AssertDatabaseHas("workspace_members", db.Values{"user_id": ana.ID, "role": "owner"})
	client.AssertDatabaseHas("workspaces", db.Values{"slug": "atlas", "domain": "atlas.com.br", "created_by": ana.ID})

	carla := client.Create(factories.User, func(u *models.User) { u.Email = "carla@terceira.com" })
	client.ActingAs(&carla).Post("/convite/"+tests.LinkCode(t, client, other), url.Values{
		"role": {"admin"}, "workspace_id": {"1"}, "user_id": {itoa(bruno.ID)},
	}).AssertOK()
	client.AssertDatabaseHas("workspace_members", db.Values{"workspace_id": other.ID, "user_id": carla.ID, "role": "guest"})
	client.AssertDatabaseHas("workspace_members", db.Values{"workspace_id": other.ID, "user_id": bruno.ID, "role": "owner"})
	client.AssertDatabaseCount("workspace_members", 3)
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }
