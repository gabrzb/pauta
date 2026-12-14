package security_test

import (
	"fmt"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestMessageActionsDontReachAnotherWorkspace(t *testing.T) {
	client := tests.New(t)
	ana := client.Create(factories.User)
	tests.Workspace(t, client, &ana, "Atlas")
	lumeOwner := client.Create(factories.User)
	lume := tests.Workspace(t, client, &lumeOwner, "Lume")
	theirs := tests.Channel(t, client, lume, "produto", false, &lumeOwner)
	msg := tests.Message(t, client, theirs, &lumeOwner, nil)

	m := fmt.Sprintf("/w/atlas/mensagens/%d", msg.ID)
	client.ActingAs(&ana).PostJSON(fmt.Sprintf("/w/atlas/c/%d/mensagens", theirs.ID), map[string]any{"body": "oi"}).AssertNotFound()
	client.ActingAs(&ana).PatchJSON(m, map[string]any{"body": "editada"}).AssertNotFound()
	client.ActingAs(&ana).Delete(m).AssertNotFound()
	client.ActingAs(&ana).PostJSON(m+"/reacoes", map[string]any{"emoji": "👍"}).AssertNotFound()
	client.ActingAs(&ana).Post(m+"/fixada", nil).AssertNotFound()
	client.ActingAs(&ana).Post(m+"/salva", nil).AssertNotFound()
	client.ActingAs(&ana).PostJSON("/w/atlas/rascunhos", map[string]any{"conversation_id": theirs.ID, "body": "x"}).AssertNotFound()

	client.AssertDatabaseHas("messages", db.Values{"id": msg.ID, "body": "oi", "deleted_at": nil, "pinned_at": nil})
	client.AssertDatabaseMissing("reactions", db.Values{"message_id": msg.ID})
	client.AssertDatabaseMissing("saved_messages", db.Values{"message_id": msg.ID})
}

func TestMessagesOfAPrivateChannelStayWithItsMembers(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	ws := tests.Workspace(t, client, &owner, "Atlas")
	carla, _ := tests.Member(t, client, ws, models.RoleMember)
	diretoria := tests.Channel(t, client, ws, "diretoria", true, &owner)
	produto := tests.Channel(t, client, ws, "produto", false, &owner, &carla)
	secret := tests.Message(t, client, diretoria, &owner, nil)

	client.ActingAs(&carla).PostJSON(fmt.Sprintf("/w/atlas/c/%d/mensagens", diretoria.ID), map[string]any{"body": "oi"}).AssertNotFound()
	client.ActingAs(&carla).PostJSON(fmt.Sprintf("/w/atlas/mensagens/%d/reacoes", secret.ID), map[string]any{"emoji": "👀"}).AssertNotFound()
	client.ActingAs(&carla).Post(fmt.Sprintf("/w/atlas/mensagens/%d/salva", secret.ID), nil).AssertNotFound()
	// A thread reply can't hang from a message of another conversation.
	client.ActingAs(&carla).PostJSON(fmt.Sprintf("/w/atlas/c/%d/mensagens", produto.ID), map[string]any{"body": "oi", "parent_id": secret.ID}).AssertNotFound()
	client.AssertDatabaseMissing("messages", db.Values{"user_id": carla.ID})
}

func TestMessageBodiesComeBackEscaped(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	ws := tests.Workspace(t, client, &owner, "Atlas")
	produto := tests.Channel(t, client, ws, "produto", false, &owner)
	evil := `<script>alert(1)</script><img src=x onerror=alert(2)> [x](javascript:alert(3))`

	client.ActingAs(&owner).From(fmt.Sprintf("/w/atlas/c/%d", produto.ID)).
		PostJSON(fmt.Sprintf("/w/atlas/c/%d/mensagens", produto.ID), map[string]any{"body": evil}).AssertOK()

	res := client.ActingAs(&owner).Get(fmt.Sprintf("/w/atlas/c/%d", produto.ID)).AssertProp("messages.0.text", evil)
	if strings.Contains(res.Body, "<script>alert(1)") || strings.Contains(res.Body, "<img src=x") {
		t.Error("the page carries the message body as live HTML")
	}
}

func TestMessageFormsIgnoreMassAssignedFields(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	ws := tests.Workspace(t, client, &owner, "Atlas")
	carla, _ := tests.Member(t, client, ws, models.RoleMember)
	produto := tests.Channel(t, client, ws, "produto", false, &owner, &carla)
	path := fmt.Sprintf("/w/atlas/c/%d", produto.ID)

	client.ActingAs(&carla).From(path).PostJSON(path+"/mensagens", map[string]any{
		"body": "oi", "user_id": owner.ID, "pinned_at": "2026-01-01T00:00:00Z", "pinned": true,
		"edited_at": "2026-01-01T00:00:00Z", "conversation_id": 999, "deleted_at": "2026-01-01T00:00:00Z",
	}).AssertOK()
	msg, err := model.Query[models.Message]().Latest("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if msg.UserID != carla.ID || msg.PinnedAt != nil || msg.EditedAt != nil || msg.DeletedAt != nil || msg.ConversationID != produto.ID {
		t.Errorf("mass-assigned fields reached the message: %+v", msg)
	}

	client.ActingAs(&carla).From(path).PatchJSON(fmt.Sprintf("/w/atlas/mensagens/%d", msg.ID), map[string]any{
		"body": "olá", "user_id": owner.ID, "pinned_at": "2026-01-01T00:00:00Z", "conversation_id": 999,
	}).AssertOK()
	client.AssertDatabaseHas("messages", db.Values{"id": msg.ID, "body": "olá", "user_id": carla.ID, "pinned_at": nil, "conversation_id": produto.ID})
}
