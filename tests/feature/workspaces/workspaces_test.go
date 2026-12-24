package workspaces_test

import (
	"fmt"
	"net/url"
	"regexp"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

var landsOnGeneral = regexp.MustCompile(`^/w/atlas-logistica/c/\d+$`)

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
	guest.Post("/verify", url.Values{"code": {tests.LastCode(t, emails)}}).AssertRedirect("/home")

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

	client.Travel(7*24*time.Hour + time.Minute)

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

func TestInvitesWorkAfterTheGeneralChannelIsRenamed(t *testing.T) {
	client := tests.New(t)
	ana := client.Create(factories.User)
	ws := tests.Workspace(t, client, &ana, "Atlas")
	carla := client.Create(factories.User)
	general, err := model.Query[models.Conversation]().WhereEq("workspace_id", ws.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/w/atlas/c/%d", general.ID)
	client.ActingAs(&ana).PutJSON(path, map[string]any{"name": "todos", "topic": "", "description": ""}).AssertValid()

	client.ActingAs(&carla).WithoutRedirects().Post("/invite/"+tests.LinkCode(t, client, ws), nil).AssertRedirect(path)
}
