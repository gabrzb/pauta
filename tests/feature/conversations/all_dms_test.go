package conversations_test

import (
	"fmt"
	"strings"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheDMsOfEveryWorkspaceComeTogether(t *testing.T) {
	client := tests.New(t)
	ana, bia := client.Create(factories.User), client.Create(factories.User)
	atlas, lume := tests.Workspace(t, client, &ana, "Atlas"), tests.Workspace(t, client, &bia, "Lume")
	carla, _ := tests.Member(t, client, atlas, models.RoleMember)
	for _, m := range []models.WorkspaceMember{
		{WorkspaceID: lume.ID, UserID: carla.ID, Role: models.RoleMember},
		{WorkspaceID: lume.ID, UserID: ana.ID, Role: models.RoleMember},
	} {
		if err := model.Create(client.Context(), &m); err != nil {
			t.Fatal(err)
		}
	}
	// open starts from's DM with to in ws and says something there.
	open := func(from *models.User, ws string, to *models.User, body string) string {
		dm := client.ActingAs(from).WithoutRedirects().PostJSON("/w/"+ws+"/dms", map[string]any{"user_ids": []int64{to.ID}}).
			AssertStatus(302).Header.Get("Location")
		client.ActingAs(from).From(dm).PostJSON(dm+"/messages", map[string]any{"body": body, "client_id": fmt.Sprintf("5b0e5c8e-2f3a-4c0e-9a51-0d3f7d0a%04d", len(body))})
		return dm
	}
	withAna := open(&ana, "atlas", &carla, "o ajuste do contrato")
	open(&carla, "lume", &bia, "valeu, Bia!")
	open(&ana, "lume", &bia, "só entre nós, sobre o contrato")

	page := client.ActingAs(&carla).Get("/w/atlas/dms").AssertOK()
	last := map[string]any{}
	for _, g := range page.Prop[[]map[string]any]("dms") {
		convs := g["conversations"].([]any)
		if len(convs) != 1 {
			t.Fatalf("%s lists %d DMs, want Carla's own", g["workspace"], len(convs))
		}
		last[g["workspace"].(string)] = convs[0].(map[string]any)["last"]
	}
	if last["atlas"] != "o ajuste do contrato" || last["lume"] != "Você: valeu, Bia!" {
		t.Errorf("last = %v", last)
	}
	page.AssertProp("workspaces.0.unreadDms", float64(1))

	// Opening one reads it, and tells the workspaces they share.
	client.ActingAs(&carla).Get(withAna).AssertProp("workspaces.0.unreadDms", float64(0)).
		AssertProp("common", []any{"atlas", "lume"}).AssertProp("files", []any{})

	found := client.ActingAs(&carla).GetJSON("/w/lume/dms/search?q=contrato").AssertOK().Body
	if !strings.Contains(found, "o ajuste") || strings.Contains(found, "entre nós") {
		t.Errorf("found = %s", found)
	}
}

func TestAnEmployeeSeesNoOtherDMsBesideTheirs(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	ws := tests.Workspace(t, client, &owner, "Atlas")
	roberto, _ := tests.Member(t, client, ws, models.RoleMessagesOnly)
	dm := client.ActingAs(&owner).WithoutRedirects().PostJSON("/w/atlas/dms", map[string]any{"user_ids": []int64{roberto.ID}}).Header.Get("Location")

	client.ActingAs(&roberto).Get(dm).AssertOK().AssertPropMissing("dms")
	client.ActingAs(&owner).Get(dm).AssertProp("dms.0.workspace", "atlas")
}
