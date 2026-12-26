package security_test

import (
	"net/http"
	"regexp"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestEveryWorkspaceRouteIsNotFoundForNonMembers(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	stranger := client.Create(factories.User)
	tests.Workspace(t, client, &owner, "Atlas")
	tests.Workspace(t, client, &stranger, "Outro")

	checked := 0
	for _, r := range registeredRoutes(t) {
		if !strings.HasPrefix(r.URI, "/w/{ws}") {
			continue
		}
		for _, method := range r.Methods {
			if method == http.MethodHead {
				continue
			}
			for _, slug := range []string{"atlas", "nao-existe"} {
				req := request(t, method, strings.Replace(r.URI, "{ws}", slug, 1))
				if res := client.ActingAs(&stranger).WithoutRedirects().Do(req); res.Status != http.StatusNotFound {
					t.Errorf("%s %s answered a non-member with %d", method, req.URL.Path, res.Status)
				}
			}
			checked++
		}
	}
	if checked == 0 {
		t.Fatal("no /w/{ws} route was checked")
	}
}

func TestAnEmailInviteWorksOnce(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	owner := client.Create(factories.User)
	carla := client.Create(factories.User)
	ws := tests.Workspace(t, client, &owner, "Atlas", carla.Email)
	code := tests.LastInvite(t, emails)

	client.ActingAs(&carla).Post("/invite/"+code, nil).AssertOK()
	client.ActingAs(&carla).WithoutRedirects().Post("/invite/"+code, nil).AssertRedirect("/invite/" + code)
	client.ActingAs(&carla).Get("/invite/"+code).AssertOK().AssertProp("invite", nil)

	client.AssertDatabaseCount("workspace_members", 2)
	client.AssertDatabaseHas("workspace_members", db.Values{"workspace_id": ws.ID, "user_id": carla.ID})
}

func TestAnEmailInviteServesOnlyItsEmail(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	owner := client.Create(factories.User)
	intruder := client.Create(factories.User)
	tests.Workspace(t, client, &owner, "Atlas", "carla@atlaslog.com.br")
	code := tests.LastInvite(t, emails)

	client.ActingAs(&intruder).Get("/invite/"+code).AssertOK().AssertProp("invite", nil)
	client.ActingAs(&intruder).WithoutRedirects().Post("/invite/"+code, nil).AssertRedirect("/invite/" + code)

	client.AssertDatabaseMissing("workspace_members", db.Values{"user_id": intruder.ID})
}

func TestAnInviteGrantsOnlyItsOwnWorkspace(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	carla := client.Create(factories.User)
	atlas := tests.Workspace(t, client, &owner, "Atlas")
	tests.Workspace(t, client, &owner, "Diretoria")

	client.ActingAs(&carla).Post("/invite/"+tests.LinkCode(t, client, atlas), nil).AssertOK()

	client.ActingAs(&carla).Get("/w/atlas").AssertOK()
	client.ActingAs(&carla).Get("/w/diretoria").AssertNotFound()
	client.AssertDatabaseCount("workspace_members", 3)
}

func TestAcceptingAgainChangesNothing(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	carla := client.Create(factories.User)
	code := tests.LinkCode(t, client, tests.Workspace(t, client, &owner, "Atlas"))

	client.ActingAs(&carla).Post("/invite/"+code, nil).AssertOK()
	client.ActingAs(&carla).Post("/invite/"+code, nil).AssertOK()
	client.ActingAs(&owner).Post("/invite/"+code, nil).AssertOK()

	client.AssertDatabaseCount("workspace_members", 2)
	client.AssertDatabaseHas("workspace_members", db.Values{"user_id": owner.ID, "role": string(models.RoleOwner)})
	client.AssertDatabaseCount("conversation_members", 2)
}

func TestInviteCodesAreTooLongToGuess(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	owner := client.Create(factories.User)
	ws := tests.Workspace(t, client, &owner, "Atlas", "carla@atlas.com.br")

	for _, code := range []string{tests.LinkCode(t, client, ws), tests.LastInvite(t, emails)} {
		if !regexp.MustCompile(`^[A-Z]{2,}-[A-Z2-9]{10}$`).MatchString(code) {
			t.Errorf("code = %q, want 10 characters after the prefix", code)
		}
	}
}
