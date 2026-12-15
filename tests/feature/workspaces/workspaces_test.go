package workspaces_test

import (
	"fmt"
	"net/url"
	"regexp"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/mails"
	"app/models"
	"app/services/workspaces"
	"app/tests"
)

var landsOnGeneral = regexp.MustCompile(`^/w/atlas-logistica/c/\d+$`)

func TestOnboardingCreatesTheWorkspaceItsChannelsAndInvites(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	ana := client.Create(factories.User, func(u *models.User) { u.Email = "ana@atlaslog.com.br" })

	res := client.ActingAs(&ana).WithoutRedirects().Post("/onboarding/workspace", url.Values{
		"name":       {"  Atlas   Logística "},
		"channels[]": {"projetos", "random", "geral"},
		"emails[]":   {"Carla@atlaslog.com.br"},
	})

	res.AssertValid().AssertStatus(302)
	if location := res.Header.Get("Location"); !landsOnGeneral.MatchString(location) {
		t.Fatalf("landed on %q, want #geral", location)
	}
	client.AssertDatabaseHas("workspaces", db.Values{"slug": "atlas-logistica", "name": "Atlas Logística", "domain": "atlaslog.com.br"})
	client.AssertDatabaseHas("workspace_members", db.Values{"user_id": ana.ID, "role": "owner"})
	client.AssertDatabaseCount("role_permissions", 3*len(models.Permissions))
	client.AssertDatabaseHas("role_permissions", db.Values{"role": "guest", "permission": "browse_channels", "allowed": false})
	client.AssertDatabaseHas("role_permissions", db.Values{"role": "messages_only", "permission": "react", "allowed": true})
	for _, name := range []string{"geral", "projetos", "random"} {
		client.AssertDatabaseHas("conversations", db.Values{"name": name, "kind": "canal"})
	}
	client.AssertDatabaseCount("conversation_members", 3)
	client.AssertDatabaseCount("invites", 2)
	emails.AssertQueued(func(m mails.Invite, email mail.QueuedEmail) bool {
		return email.HasTo("carla@atlaslog.com.br") && m.Workspace == "Atlas Logística"
	})

	client.ActingAs(&ana).Get("/w/atlas-logistica").AssertOK().AssertProp("workspace", map[string]any{
		"id": "atlas-logistica", "name": "Atlas Logística", "initials": "AL", "domain": "atlaslog.com.br", "unread": 0,
	})
}

func TestOnboardingValidatesChannelsAndEmails(t *testing.T) {
	client := tests.New(t)
	ana := client.Create(factories.User)

	client.ActingAs(&ana).Post("/onboarding/workspace", url.Values{
		"name":       {"Atlas"},
		"channels[]": {"canal com espaço", "x"},
		"emails[]":   {"carla"},
	}).
		AssertInvalidMessage("channels.0", "Use de 2 a 40 letras minúsculas, números ou hífens.").
		AssertInvalidMessage("channels.1", "Use de 2 a 40 letras minúsculas, números ou hífens.").
		AssertInvalidMessage("emails.0", "E-mail inválido.")
	client.ActingAs(&ana).Post("/onboarding/workspace", url.Values{"name": {"!!"}}).
		AssertInvalidMessage("name", "Use ao menos uma letra ou número no nome.")
	client.AssertDatabaseCount("workspaces", 0)
}

func TestTakenSlugsGetANumber(t *testing.T) {
	client := tests.New(t)
	ana := client.Create(factories.User)
	tests.Workspace(t, client, &ana, "Atlas Logística")

	if ws := tests.Workspace(t, client, &ana, "Atlas Logistica"); ws.Slug != "atlas-logistica-2" {
		t.Fatalf("slug %q, want atlas-logistica-2", ws.Slug)
	}
}

func TestAnInviteeAcceptsAndLandsInGeneral(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	ana := client.Create(factories.User, func(u *models.User) { u.Name = "Ana Souza"; u.Email = "ana@atlaslog.com.br" })
	carla := client.Create(factories.User, func(u *models.User) { u.Email = "carla@atlaslog.com.br" })
	tests.Workspace(t, client, &ana, "Atlas Logística", carla.Email)
	code := tests.LastInvite(t, emails)

	client.ActingAs(&carla).Get("/invite/"+code).AssertOK().AssertInertia("Workspaces/Invite").
		AssertProp("invite.inviter", "Ana Souza").
		AssertProp("invite.workspace.name", "Atlas Logística").
		AssertProp("invite.members", 1).
		AssertProp("invite.channels", 1).
		AssertProp("invite.role", "member")

	res := client.ActingAs(&carla).WithoutRedirects().Post("/invite/"+code, nil)
	if location := res.Header.Get("Location"); !landsOnGeneral.MatchString(location) {
		t.Fatalf("landed on %q, want #geral", location)
	}
	client.AssertDatabaseHas("workspace_members", db.Values{"user_id": carla.ID, "role": "member"})
	client.AssertDatabaseHas("conversation_members", db.Values{"user_id": carla.ID})
	client.ActingAs(&carla).Get(res.Header.Get("Location")).AssertOK().AssertInertia("Conversations/Show")
}

func TestSomeoneWithoutAnAccountSignsUpFromTheInviteAndLandsInGeneral(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	ana := client.Create(factories.User, func(u *models.User) { u.Name = "Ana Souza"; u.Email = "ana@atlaslog.com.br" })
	tests.Workspace(t, client, &ana, "Atlas Logística", "carla@atlaslog.com.br")
	code := tests.LastInvite(t, emails)
	guest := client.WithoutRedirects()

	client.Get("/signup?invite="+code).AssertOK().AssertInertia("Auth/Signup").
		AssertProp("invite.workspace", "Atlas Logística").AssertProp("invite.inviter", "Ana Souza").
		AssertProp("invite.email", "carla@atlaslog.com.br")
	guest.Post("/signup", url.Values{"name": {"Carla Mendes"}, "email": {"carla@atlaslog.com.br"}, "password": {"segredo-forte1"}, "invite": {code}}).
		AssertRedirect("/verify")

	res := guest.Post("/verify", url.Values{"code": {tests.LastCode(t, emails)}})
	if location := res.Header.Get("Location"); !landsOnGeneral.MatchString(location) {
		t.Fatalf("landed on %q, want #geral", location)
	}
	client.AssertDatabaseHas("workspace_members", db.Values{"role": "member"})
	client.AssertDatabaseCount("workspace_members", 2)
}

func TestAnInviteForAnotherEmailDoesntLetASignUpIn(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	ana := client.Create(factories.User, func(u *models.User) { u.Email = "ana@atlaslog.com.br" })
	tests.Workspace(t, client, &ana, "Atlas Logística", "carla@atlaslog.com.br")
	code := tests.LastInvite(t, emails)
	guest := client.WithoutRedirects()

	guest.Post("/signup", url.Values{"name": {"Outra Pessoa"}, "email": {"outra@atlaslog.com.br"}, "password": {"segredo-forte1"}, "invite": {code}}).
		AssertRedirect("/verify")
	guest.Post("/verify", url.Values{"code": {tests.LastCode(t, emails)}}).AssertRedirect("/onboarding/workspace")

	client.AssertDatabaseCount("workspace_members", 1)
}

func TestOtherDomainsJoinAsGuests(t *testing.T) {
	client := tests.New(t)
	ana := client.Create(factories.User, func(u *models.User) { u.Email = "ana@atlaslog.com.br" })
	bruno := client.Create(factories.User, func(u *models.User) { u.Email = "bruno@fornecedor.com" })
	ws := tests.Workspace(t, client, &ana, "Atlas")

	client.ActingAs(&bruno).Post("/invite/"+tests.LinkCode(t, client, ws), nil).AssertOK()

	client.AssertDatabaseHas("workspace_members", db.Values{"user_id": bruno.ID, "role": "guest"})
}

func TestAFreeMailDomainMakesNobodyAMember(t *testing.T) {
	client := tests.New(t)
	ana := client.Create(factories.User, func(u *models.User) { u.Email = "ana@gmail.com" })
	bia := client.Create(factories.User, func(u *models.User) { u.Email = "bia@gmail.com" })
	ws := tests.Workspace(t, client, &ana, "Atlas")

	client.ActingAs(&bia).Post("/invite/"+tests.LinkCode(t, client, ws), nil).AssertOK()

	client.AssertDatabaseHas("workspaces", db.Values{"id": ws.ID, "domain": ""})
	client.AssertDatabaseHas("workspace_members", db.Values{"user_id": bia.ID, "role": "guest"})
}

func TestAGuestOpeningAnInviteLogsInAndComesBack(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	ana := client.Create(factories.User)
	carla := client.Create(factories.User)
	code := tests.LinkCode(t, client, tests.Workspace(t, client, &ana, "Atlas"))

	client.Get("/invite/"+code).AssertOK().AssertProp("invite.workspace.name", "Atlas").AssertPropMissing("invite.role")

	tests.LogIn(t, client, emails, &carla).AssertRedirect("/invite/" + code)
}

func TestAnExpiredInviteIsInvalid(t *testing.T) {
	client := tests.New(t)
	ana := client.Create(factories.User)
	carla := client.Create(factories.User)
	code := tests.LinkCode(t, client, tests.Workspace(t, client, &ana, "Atlas"))

	client.Travel(workspaces.InviteLifetime + time.Minute)

	client.Get("/invite/"+code).AssertOK().AssertProp("invite", nil)
	client.ActingAs(&carla).WithoutRedirects().Post("/invite/"+code, nil).AssertRedirect("/invite/" + code)
	client.AssertDatabaseMissing("workspace_members", db.Values{"user_id": carla.ID})
}

func TestLoginLandsInTheFirstWorkspace(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	ana := client.Create(factories.User)
	tests.Workspace(t, client, &ana, "Atlas")
	tests.Workspace(t, client, &ana, "Feira Viva")

	tests.LogIn(t, client, emails, &ana).AssertRedirect("/w/atlas")
}

func TestTheSwitcherListsEveryWorkspaceOfTheUser(t *testing.T) {
	client := tests.New(t)
	ana := client.Create(factories.User)
	bruno := client.Create(factories.User)
	tests.Workspace(t, client, &ana, "Atlas")
	tests.Workspace(t, client, &ana, "Feira Viva")
	tests.Workspace(t, client, &bruno, "Coletivo Lume")

	for _, slug := range []string{"atlas", "feira-viva"} {
		client.ActingAs(&ana).Get(fmt.Sprintf("/w/%s/activity", slug)).AssertOK().
			AssertProp("workspace.id", slug).
			AssertProp("workspaces.0.id", "atlas").
			AssertProp("workspaces.1.id", "feira-viva").
			AssertProp("workspaces.1.initials", "FV").
			AssertPropMissing("workspaces.2")
	}
}
