package workspaces_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestALoggedInUserWithAWorkspaceNeverLandsOnTheOnboarding(t *testing.T) {
	client := tests.New(t)
	ana := client.Create(factories.User)
	tests.Workspace(t, client, &ana, "Atlas Logística")

	for _, page := range []string{"/", "/login", "/signup", "/home"} {
		res := client.ActingAs(&ana).Get(page).AssertOK()
		if path := res.Request.URL.Path; path != "/w/atlas-logistica" {
			t.Errorf("%s landed on %s, want the workspace", page, path)
		}
	}
}

func TestWithoutAWorkspaceTheHomeOffersAChoiceInsteadOfTheOnboarding(t *testing.T) {
	client := tests.New(t)
	ana := client.Create(factories.User)

	client.ActingAs(&ana).Get("/login").AssertOK().AssertInertia("Workspaces/None").AssertProp("employee", false)
	// The onboarding is still there for whoever chooses it.
	client.ActingAs(&ana).Get("/onboarding/workspace").AssertOK().AssertInertia("Workspaces/Create")
}

func TestAnEmployeeWithoutAnActiveWorkspaceIsToldToAskForACode(t *testing.T) {
	client := tests.New(t)
	ana := client.Create(factories.User)
	ws := tests.Workspace(t, client, &ana, "Atlas Logística")
	roberto, member := tests.Member(t, client, ws, models.RoleMessagesOnly)
	if err := model.Update(client.Context(), &member, db.Values{"access_state": models.AccessBlocked}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&roberto).Get("/home").AssertOK().AssertInertia("Workspaces/None").AssertProp("employee", true)
}
