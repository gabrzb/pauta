package workspaces_test

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/mails"
	"app/models"
	"app/services/access"
	"app/services/workspaces"
	"app/tests"
)

func person(client *laraveltest.Client, name, email string) models.User {
	return client.Create(factories.User, func(u *models.User) { u.Name = name; u.Email = email })
}

func superadmin(client *laraveltest.Client) models.User {
	return client.Create(factories.User.State(factories.Superadmin))
}

func TestAnAdminInviteMakesAnAdmin(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	root := superadmin(client)
	carla := person(client, "Carla Mendes", "carla@atlaslog.com.br")

	ws, err := workspaces.Create(client.Context(), &root, "Atlas", " Carla@AtlasLog.com.br ")
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("workspaces", db.Values{"id": ws.ID, "domain": "atlaslog.com.br", "created_by": root.ID})
	client.AssertDatabaseCount("workspace_members", 0)
	client.AssertDatabaseCount("role_permissions", 3*len(models.Permissions))
	client.AssertDatabaseHas("role_permissions", db.Values{"role": "guest", "permission": "browse_channels", "allowed": false})
	client.AssertDatabaseHas("role_permissions", db.Values{"role": "messages_only", "permission": "react", "allowed": true})
	client.AssertDatabaseCount("invites", 1)
	client.AssertDatabaseHas("audit_log", db.Values{"workspace_id": ws.ID, "actor_id": root.ID, "action": "admin.invited"})
	emails.AssertQueued(func(m mails.Invite, email mail.QueuedEmail) bool {
		return email.HasTo("carla@atlaslog.com.br") && m.Workspace == "Atlas"
	})
	code := tests.LastInvite(t, emails)
	client.ActingAs(&carla).Get("/invite/"+code).AssertOK().AssertProp("invite.role", "admin")

	client.ActingAs(&carla).Post("/invite/"+code, nil).AssertOK().AssertInertia("Conversations/Show")

	client.AssertDatabaseHas("workspace_members", db.Values{"user_id": carla.ID, "role": "admin"})
	client.AssertDatabaseHas("conversation_members", db.Values{"user_id": carla.ID})
	client.AssertDatabaseHas("conversations", db.Values{"name": "geral", "created_by": carla.ID})
	client.AssertDatabaseHas("invites", db.Values{"email": nil, "invited_by": carla.ID})
	client.ActingAs(&carla).Get("/w/atlas/admin").AssertOK()
}

func TestAnAdminInvitePromotesAMemberAndNeverDemotesTheOwner(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	root := superadmin(client)
	owner := client.Create(factories.User)
	ws := tests.Workspace(t, client, &owner, "Atlas")
	carla, _ := tests.Member(t, client, ws, models.RoleMember)
	blocked, member := tests.Member(t, client, ws, models.RoleMessagesOnly)
	if err := model.Update(client.Context(), &member, db.Values{"access_state": models.AccessBlocked}); err != nil {
		t.Fatal(err)
	}

	for _, c := range []struct {
		user models.User
		want models.Role
	}{{carla, models.RoleAdmin}, {blocked, models.RoleAdmin}, {owner, models.RoleOwner}} {
		if err := workspaces.InviteAdmin(client.Context(), ws, &root, c.user.Email); err != nil {
			t.Fatal(err)
		}
		client.ActingAs(&c.user).Post("/invite/"+tests.LastInvite(t, emails), nil).AssertOK()
		client.AssertDatabaseHas("workspace_members", db.Values{"user_id": c.user.ID, "role": c.want, "access_state": "ativo"})
	}
	// The workspace already had its link and its #geral.
	client.AssertDatabaseMissing("invites", db.Values{"email": nil, "invited_by": carla.ID})
	client.AssertDatabaseHas("conversations", db.Values{"name": "geral", "created_by": owner.ID})
}

func TestAnAdminInviteIsRefusedOnceTheyAdministerAnotherWorkspace(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	root := superadmin(client)
	carla := person(client, "Carla Mendes", "carla@atlaslog.com.br")
	var codes []string
	for _, name := range []string{"Atlas", "Feira"} {
		if _, err := workspaces.Create(client.Context(), &root, name, carla.Email); err != nil {
			t.Fatal(err)
		}
		codes = append(codes, tests.LastInvite(t, emails))
	}

	client.ActingAs(&carla).Post("/invite/"+codes[0], nil).AssertOK()
	client.ActingAs(&carla).From("/invite/"+codes[1]).Post("/invite/"+codes[1], nil).
		AssertInvalidMessage("invite", "Carla Mendes já administra outro workspace.")

	client.AssertDatabaseCount("workspace_members", 1)
}

func TestInvitingAnAdminRefusesWhoAdministersElsewhereOrIsSuperadmin(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	root := superadmin(client)
	bruno := person(client, "Bruno Lima", "bruno@feira.com.br")
	tests.Workspace(t, client, &bruno, "Feira")

	_, err := workspaces.Create(client.Context(), &root, "Atlas", "BRUNO@feira.com.br")
	if elsewhere, ok := errors.AsType[*access.AdministersElsewhere](err); !ok || elsewhere.Names[0] != "Bruno Lima" {
		t.Errorf("err = %v, want AdministersElsewhere", err)
	}
	if _, err := workspaces.Create(client.Context(), &root, "Atlas", root.Email); !errors.Is(err, workspaces.ErrSuperadmin) {
		t.Errorf("err = %v, want ErrSuperadmin", err)
	}

	client.AssertDatabaseCount("workspaces", 1)
	emails.AssertNothingSent()
}

func TestASuperadminCannotUseAnInvite(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	owner := client.Create(factories.User)
	root := superadmin(client)
	ws := tests.Workspace(t, client, &owner, "Atlas", root.Email)

	for _, code := range []string{tests.LinkCode(t, client, ws), tests.LastInvite(t, emails)} {
		client.ActingAs(&root).Get("/invite/"+code).AssertOK().AssertProp("invite", nil)
		client.ActingAs(&root).WithoutRedirects().Post("/invite/"+code, nil).AssertRedirect("/invite/" + code)
	}

	client.AssertDatabaseMissing("workspace_members", db.Values{"user_id": root.ID})
}

func TestAnAdminInviteDoesNotUndoALaterBlock(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	root := superadmin(client)
	owner := client.Create(factories.User)
	ws := tests.Workspace(t, client, &owner, "Atlas")
	rui, member := tests.Member(t, client, ws, models.RoleMessagesOnly)
	if err := workspaces.InviteAdmin(client.Context(), ws, &root, rui.Email); err != nil {
		t.Fatal(err)
	}
	code := tests.LastInvite(t, emails)
	client.Travel(time.Minute)
	client.ActingAs(&owner).Post(fmt.Sprintf("/w/atlas/admin/employees/%d/block", member.ID), nil).AssertOK()

	client.ActingAs(&rui).WithoutRedirects().Post("/invite/"+code, nil).AssertRedirect("/invite/" + code)

	client.AssertDatabaseHas("workspace_members", db.Values{"id": member.ID, "role": "messages_only", "access_state": "bloqueado"})
}
