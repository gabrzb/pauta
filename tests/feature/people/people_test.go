package people_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/mails"
	"app/models"
	"app/services/people"
	"app/tests"
)

func memberPath(m models.WorkspaceMember) string {
	return fmt.Sprintf("/w/atlas/admin/members/%d", m.ID)
}

func TestTheAdminListsTheMembers(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User, func(u *models.User) { u.Name = "Ana Prado" })
	ws := tests.Workspace(t, client, &owner, "Atlas", "carla@atlas.com.br")
	bruno, _ := tests.Member(t, client, ws, models.RoleGuest)
	client.ActingAs(&bruno).Get("/w/atlas/activity").AssertOK()
	tests.Message(t, client, tests.Channel(t, client, ws, "produto", false, &owner, &bruno), &bruno, nil)
	elsewhere := tests.Workspace(t, client, &owner, "Feira")
	tests.Message(t, client, tests.Channel(t, client, elsewhere, "caixa", false, &owner, &bruno), &bruno, nil)

	res := client.ActingAs(&owner).Get("/w/atlas/admin").AssertOK().
		AssertInertia("People/Members").
		AssertProp("pendingInvites", 1).
		AssertProp("people.data.0.name", "Ana Prado").
		AssertProp("people.data.0.role", models.RoleOwner).
		AssertProp("people.data.1.email", bruno.Email).
		AssertProp("people.data.0.messages", 0).
		AssertProp("people.data.1.messages", 1)

	if seen := res.Prop[*string]("people.data.1.last_seen_at"); seen == nil {
		t.Error("the member's last access wasn't recorded")
	}
	if link := res.Prop[string]("inviteLink"); !strings.Contains(link, "/invite/"+tests.LinkCode(t, client, ws)) {
		t.Errorf("invite link = %q", link)
	}
}

func TestTheMembersComeInPagesAndTheSearchLooksAtAll(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User, func(u *models.User) { u.Name = "Ana Prado" })
	ws := tests.Workspace(t, client, &owner, "Atlas")
	for i := range 21 {
		user := client.Create(factories.User, func(u *models.User) {
			u.Name, u.Email = "Pessoa", fmt.Sprintf("pessoa-%02d@atlas.com.br", i)
		})
		if err := model.Create(client.Context(), &models.WorkspaceMember{WorkspaceID: ws.ID, UserID: user.ID, Role: models.RoleMember}); err != nil {
			t.Fatal(err)
		}
	}
	as := client.ActingAs(&owner)

	first := as.Get("/w/atlas/admin").AssertProp("total", 22).AssertProp("people.total", 22)
	if n := len(first.Prop[[]people.Member]("people.data")); n != 20 {
		t.Errorf("the first page has %d people, want 20", n)
	}
	as.Get("/w/atlas/admin?page=2").AssertProp("people.data.1.email", "pessoa-20@atlas.com.br").AssertPropMissing("people.data.2")
	as.Get("/w/atlas/admin?q=PESSOA-20").AssertProp("total", 22).AssertProp("people.total", 1).AssertProp("filters.q", "PESSOA-20")
	as.Get("/w/atlas/admin?q=%25").AssertProp("people.total", 0).AssertProp("people.data", []any{})
}

func TestTheAdminAlwaysSeesAnInviteLinkThatWorks(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	carla := client.Create(factories.User)
	tests.Workspace(t, client, &owner, "Atlas")
	link := func() string {
		_, code, _ := strings.Cut(client.ActingAs(&owner).Get("/w/atlas/admin").AssertOK().Prop[string]("inviteLink"), "/invite/")
		return code
	}

	expired := link()
	client.Travel(7*24*time.Hour + time.Minute)
	fresh := link()
	if fresh == expired || link() != fresh {
		t.Errorf("link = %q after %q expired, want one new link that stays", fresh, expired)
	}
	client.ActingAs(&carla).WithoutRedirects().Post("/invite/"+fresh, nil).AssertRedirectContains("/w/atlas/c/")
}

func TestTheAdminChangesARole(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	ws := tests.Workspace(t, client, &owner, "Atlas")
	bruno, member := tests.Member(t, client, ws, models.RoleMember)

	for range 2 {
		client.ActingAs(&owner).From("/w/atlas/admin").Patch(memberPath(member), url.Values{"role": {"messages_only"}}).
			AssertOK().AssertFlash("toast", bruno.Name+" agora é só mensagens")
	}

	client.AssertDatabaseCount("audit_log", 1)
	client.AssertDatabaseHas("workspace_members", db.Values{"id": member.ID, "role": "messages_only"})
	client.AssertDatabaseHas("audit_log", db.Values{"actor_id": owner.ID, "action": "role.changed", "target_id": member.ID})
	client.ActingAs(&bruno).Get("/w/atlas/activity").AssertProp("role", models.RoleMessagesOnly).AssertProp("can.directory", false)
}

func TestARoleMustBeOneAnAdminMayGive(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	ws := tests.Workspace(t, client, &owner, "Atlas")
	_, member := tests.Member(t, client, ws, models.RoleMember)

	for _, role := range []string{"owner", "chefe", ""} {
		client.ActingAs(&owner).From("/w/atlas/admin").Patch(memberPath(member), url.Values{"role": {role}}).
			AssertRedirectBackWithErrors("role")
	}
	client.AssertDatabaseHas("workspace_members", db.Values{"id": member.ID, "role": "member"})
}

func TestTheAdminSendsAPasswordResetLink(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	owner := client.Create(factories.User)
	ws := tests.Workspace(t, client, &owner, "Atlas")
	bruno, member := tests.Member(t, client, ws, models.RoleMember)

	client.ActingAs(&owner).From("/w/atlas/admin").Post(memberPath(member)+"/password", nil).
		AssertOK().AssertFlash("toast", "Link para "+bruno.Name+" criar uma senha nova enviado por e-mail")

	emails.AssertQueued(func(m mails.ResetPassword, email mail.QueuedEmail) bool {
		return email.HasTo(bruno.Email) && strings.Contains(m.Link, "/reset-password/")
	})
	client.AssertDatabaseHas("audit_log", db.Values{"actor_id": owner.ID, "action": "password_link.sent", "target_id": member.ID})
}

func TestTheAdminRemovesAMember(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	ws := tests.Workspace(t, client, &owner, "Atlas")
	bruno, member := tests.Member(t, client, ws, models.RoleMember)

	res := client.ActingAs(&owner).From("/w/atlas/admin").Delete(memberPath(member)).
		AssertOK().AssertFlash("toast", bruno.Name+" removido")

	if listed := res.Prop[[]people.Member]("people.data"); len(listed) != 1 || listed[0].UserID != owner.ID {
		t.Errorf("members = %+v, want only the owner", listed)
	}

	client.AssertDatabaseMissing("workspace_members", db.Values{"id": member.ID, "removed_at": nil})
	client.AssertDatabaseHas("audit_log", db.Values{"actor_id": owner.ID, "action": "member.removed", "target_id": member.ID})
	client.ActingAs(&bruno).Get("/w/atlas").AssertNotFound()
}

func TestARemovedMemberComesBackWithANewInvite(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	owner := client.Create(factories.User, func(u *models.User) { u.Email = "ana@atlas.com.br" })
	ws := tests.Workspace(t, client, &owner, "Atlas")
	bruno, member := tests.Member(t, client, ws, models.RoleAdmin)
	client.ActingAs(&owner).Delete(memberPath(member)).AssertOK()

	client.ActingAs(&owner).Post("/w/atlas/admin/invites", url.Values{"emails[]": {bruno.Email}}).AssertOK()
	client.ActingAs(&bruno).Post("/invite/"+tests.LastInvite(t, emails), nil).AssertOK()

	client.AssertDatabaseHas("workspace_members", db.Values{"id": member.ID, "role": "guest", "removed_at": nil})
	client.ActingAs(&bruno).Get("/w/atlas").AssertOK()
}

func TestTheAdminInvitesByEmail(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	owner := client.Create(factories.User)
	tests.Workspace(t, client, &owner, "Atlas")

	client.ActingAs(&owner).From("/w/atlas/admin").Post("/w/atlas/admin/invites", url.Values{
		"emails[]": {"carla@atlas.com.br", "davi@fora.com"},
	}).AssertOK().AssertFlash("success", "2 convites enviados").AssertProp("pendingInvites", 2)
	emails.AssertQueuedTimes[mails.Invite](2)

	client.ActingAs(&owner).From("/w/atlas/admin").Post("/w/atlas/admin/invites", url.Values{"emails[]": {"eva@atlas.com.br"}}).
		AssertFlash("success", "1 convite enviado")

	client.ActingAs(&owner).From("/w/atlas/admin").Post("/w/atlas/admin/invites", url.Values{"emails[]": {"não-é-email"}}).
		AssertRedirectBackWithErrors("emails.0")
	emails.AssertQueuedTimes[mails.Invite](3)
}

func TestAPersonEditsTheirProfile(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	ws := tests.Workspace(t, client, &owner, "Atlas")
	bruno, member := tests.Member(t, client, ws, models.RoleMember)

	client.ActingAs(&bruno).Get("/w/atlas/profile").AssertOK().AssertInertia("People/Profile").
		AssertProp("profile", map[string]any{"name": bruno.Name, "email": bruno.Email, "title": "", "status": "", "avatar": ""})

	client.ActingAs(&bruno).From("/w/atlas/profile").Patch("/w/atlas/profile", url.Values{
		"name": {"  Bruno   Lima "}, "title": {"Analista de frota"}, "status": {"Em reunião"},
		"email": {"outro@fora.com"}, "role": {"admin"}, "workspace_id": {"99"}, "user_id": {"1"},
	}).AssertOK().AssertFlash("success", "Perfil salvo").
		AssertProp("profile", map[string]any{"name": "Bruno Lima", "email": bruno.Email, "title": "Analista de frota", "status": "Em reunião", "avatar": ""})

	client.AssertDatabaseHas("users", db.Values{"id": bruno.ID, "name": "Bruno Lima", "email": bruno.Email})
	client.AssertDatabaseHas("workspace_members", db.Values{"id": member.ID, "role": "member", "workspace_id": ws.ID})
	client.AssertDatabaseHas("users", db.Values{"id": owner.ID, "name": owner.Name})

	client.ActingAs(&bruno).From("/w/atlas/profile").Patch("/w/atlas/profile", url.Values{"name": {"  "}}).
		AssertRedirectBackWithErrors("name")
}

func TestTheProfileBelongsToTheWorkspace(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	tests.Workspace(t, client, &owner, "Atlas")
	tests.Workspace(t, client, &owner, "Feira")

	client.ActingAs(&owner).Patch("/w/atlas/profile", url.Values{"name": {owner.Name}, "title": {"Diretora"}}).AssertOK()

	client.ActingAs(&owner).Get("/w/feira/profile").AssertProp("profile.title", "")
}
