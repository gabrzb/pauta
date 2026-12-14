package security_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestConversationActionsDontReachAnotherWorkspace(t *testing.T) {
	client := tests.New(t)
	ana := client.Create(factories.User)
	tests.Workspace(t, client, &ana, "Atlas")
	lumeOwner := client.Create(factories.User)
	lume := tests.Workspace(t, client, &lumeOwner, "Lume")
	theirs := tests.Channel(t, client, lume, "produto", false, &lumeOwner)

	c := fmt.Sprintf("/w/atlas/c/%d", theirs.ID)
	client.ActingAs(&ana).Get(c).AssertNotFound()
	client.ActingAs(&ana).Get(c + "/configuracoes").AssertNotFound()
	client.ActingAs(&ana).PutJSON(c, map[string]any{"name": "tomado"}).AssertNotFound()
	client.ActingAs(&ana).Post(c+"/membros", nil).AssertNotFound()
	client.ActingAs(&ana).Delete(c + "/membros").AssertNotFound()
	client.ActingAs(&ana).Post(c+"/silencio", nil).AssertNotFound()
	client.ActingAs(&ana).Post(c+"/arquivo", nil).AssertNotFound()
	client.ActingAs(&ana).Delete(c + "/arquivo").AssertNotFound()
	client.ActingAs(&ana).PostJSON("/w/atlas/dms", map[string]any{"user_ids": []int64{lumeOwner.ID}}).AssertNotFound()

	client.AssertDatabaseHas("conversations", db.Values{"id": theirs.ID, "name": "produto", "archived_at": nil})
	client.AssertDatabaseMissing("conversation_members", db.Values{"conversation_id": theirs.ID, "user_id": ana.ID})
}

func TestMessagesOnlyCantReachChannelsThroughTheAPI(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	ws := tests.Workspace(t, client, &owner, "Atlas")
	roberto, _ := tests.Member(t, client, ws, models.RoleMessagesOnly)
	carla, _ := tests.Member(t, client, ws, models.RoleMember)
	public := tests.Channel(t, client, ws, "produto", false, &carla)
	group := tests.Channel(t, client, ws, "motoristas", false, &roberto)

	client.ActingAs(&roberto).Get("/w/atlas/canais").AssertProp("otherChannels", []any{})
	client.ActingAs(&roberto).PostJSON("/w/atlas/canais", map[string]any{"name": "meu-canal"}).AssertForbidden()
	client.ActingAs(&roberto).Post(fmt.Sprintf("/w/atlas/c/%d/membros", public.ID), nil).AssertForbidden()
	client.ActingAs(&roberto).PostJSON("/w/atlas/dms", map[string]any{"user_ids": []int64{carla.ID}}).AssertForbidden()
	client.ActingAs(&roberto).PutJSON(fmt.Sprintf("/w/atlas/c/%d", group.ID), map[string]any{"name": "outro"}).AssertForbidden()
	client.ActingAs(&roberto).Post(fmt.Sprintf("/w/atlas/c/%d/arquivo", group.ID), nil).AssertForbidden()

	client.AssertDatabaseMissing("conversations", db.Values{"name": "meu-canal"})
	client.AssertDatabaseMissing("conversation_members", db.Values{"conversation_id": public.ID, "user_id": roberto.ID})
}

func TestChannelFormsIgnoreMassAssignedFields(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	ws := tests.Workspace(t, client, &owner, "Atlas")
	carla, _ := tests.Member(t, client, ws, models.RoleMember)
	other := client.Create(factories.User)
	lume := tests.Workspace(t, client, &other, "Lume")

	client.ActingAs(&carla).PostJSON("/w/atlas/canais", map[string]any{
		"name": "produto", "workspace_id": lume.ID, "created_by": owner.ID, "archived_at": "2026-01-01T00:00:00Z", "kind": "dm",
	})
	conv, err := model.Query[models.Conversation]().WhereEq("name", "produto").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if conv.WorkspaceID != ws.ID || conv.CreatedBy != carla.ID || conv.ArchivedAt != nil || conv.Kind != models.KindChannel {
		t.Errorf("mass-assigned fields reached the channel: %+v", conv)
	}

	client.ActingAs(&carla).PutJSON(fmt.Sprintf("/w/atlas/c/%d", conv.ID), map[string]any{
		"name": "produto", "private": true, "workspace_id": lume.ID, "created_by": owner.ID, "archived_at": "2026-01-01T00:00:00Z",
	})
	client.AssertDatabaseHas("conversations", db.Values{
		"id": conv.ID, "private": false, "workspace_id": ws.ID, "created_by": carla.ID, "archived_at": nil,
	})
}
