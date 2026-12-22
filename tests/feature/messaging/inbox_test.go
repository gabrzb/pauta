package messaging_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// inbox is the texts of the mentions Carla's inbox marks as new, and the number on its badge.
func (r room) inbox(t *testing.T, path string) (fresh []string, badge int) {
	t.Helper()
	page := r.client.ActingAs(&r.carla).Get(path).AssertOK()
	badge = page.Prop[int]("newMentions")
	for _, n := range page.ReloadOnly("mentions").Prop[[]map[string]any]("mentions") {
		if n["new"].(bool) {
			fresh = append(fresh, n["text"].(string))
		}
	}

	return fresh, badge
}

func TestTheMentionsInboxReachesEveryWorkspace(t *testing.T) {
	r := newRoom(t)
	bia := r.client.Create(factories.User)
	lume := tests.Workspace(t, r.client, &bia, "Lume")
	join(t, r, lume, &r.carla)
	contratos := tests.Channel(t, r.client, lume, "contratos", false, &bia, &r.carla)
	call := "@" + r.carla.Name

	r.send(&r.owner, map[string]any{"body": call + " em produto"})
	r.client.ActingAs(&bia).From("/w/lume").PostJSON(fmt.Sprintf("/w/lume/c/%d/messages", contratos.ID),
		map[string]any{"body": call + " em contratos", "client_id": "5b0e5c8e-2f3a-4c0e-9a51-0d3f7d0a1b11"})

	page := r.client.ActingAs(&r.carla).Get("/w/atlas/activity?tipo=mencao").AssertOK().
		AssertProp("newMentions", float64(2)).AssertPropMissing("mentions").
		AssertProp("items.0.workspace", "lume").AssertProp("items.0.where", "#contratos").
		AssertProp("items.1.workspace", "atlas").AssertProp("items.1.new", true)
	page.AssertProp("workspaces.0.unread", float64(1)).AssertProp("workspaces.1.unread", float64(1))

	// Reading the channel reads its mention.
	r.client.ActingAs(&r.carla).Get(r.convPath()).AssertProp("newMentions", float64(1)).AssertProp("workspaces.0.unread", float64(0))

	// Whoever leaves a workspace stops seeing it.
	if _, err := db.Table("workspace_members").WhereEq("workspace_id", lume.ID).WhereEq("user_id", r.carla.ID).
		Update(r.client.Context(), db.Values{"removed_at": db.Raw("now()")}); err != nil {
		t.Fatal(err)
	}
	r.client.ActingAs(&r.carla).Get("/w/atlas/activity").
		AssertProp("newMentions", float64(0)).AssertProp("items.0.workspace", "atlas").AssertPropMissing("items.1")
}

func TestAMentionInAThreadStaysNewUntilTheThreadOpens(t *testing.T) {
	r := newRoom(t)
	r.send(&r.owner, map[string]any{"body": "pergunta"})
	root := last(t, r.client)
	r.send(&r.owner, map[string]any{"body": "@" + r.carla.Name + " veja", "parent_id": root.ID})

	if fresh, badge := r.inbox(t, r.convPath()); len(fresh) != 1 || badge != 1 {
		t.Errorf("after the channel alone: new = %v, badge = %d", fresh, badge)
	}
	if fresh, badge := r.inbox(t, fmt.Sprintf("%s?painel=thread:%d", r.convPath(), root.ID)); len(fresh) != 0 || badge != 0 {
		t.Errorf("after the thread: new = %v, badge = %d", fresh, badge)
	}
}

func TestMarkingMentionsReadSparesTheOnesAfter(t *testing.T) {
	r := newRoom(t)
	r.send(&r.owner, map[string]any{"body": "@" + r.carla.Name + " um"})
	seen := last(t, r.client)
	r.send(&r.owner, map[string]any{"body": "@" + r.carla.Name + " dois"})

	r.client.ActingAs(&r.carla).From("/w/atlas/activity").PostJSON("/w/atlas/mentions/read", map[string]any{"until": seen.ID})

	if fresh, badge := r.inbox(t, "/w/atlas/activity"); len(fresh) != 1 || badge != 1 {
		t.Errorf("new = %v, badge = %d", fresh, badge)
	}
	// The channel itself stays unread.
	r.client.ActingAs(&r.carla).Get("/w/atlas/activity").AssertProp("workspaces.0.unread", float64(2))
}

func TestALinkedMessageShowsOnlyToWhoReadsIt(t *testing.T) {
	r := newRoom(t)
	closed := tests.Channel(t, r.client, r.ws, "diretoria", true, &r.owner)
	secret := tests.Message(t, r.client, closed, &r.owner, nil)
	open := tests.Message(t, r.client, r.conv, &r.owner, nil)
	for _, m := range []models.Message{secret, open} {
		r.send(&r.owner, map[string]any{"body": fmt.Sprintf("http://localhost/w/atlas/c/%d?desde=%d#m-%d", m.ConversationID, m.ID, m.ID)})
	}

	r.client.ActingAs(&r.owner).Get(r.convPath()).
		AssertProp("messages.1.links.0.channel", "diretoria").AssertProp("messages.2.links.0.text", "oi")
	r.client.ActingAs(&r.carla).Get(r.convPath()).
		AssertPropMissing("messages.1.links").AssertProp("messages.2.links.0.id", fmt.Sprint(open.ID))
}

func join(t *testing.T, r room, ws *models.Workspace, user *models.User) {
	t.Helper()
	if err := db.Table("workspace_members").Insert(r.client.Context(), db.Values{
		"workspace_id": ws.ID, "user_id": user.ID, "role": models.RoleMember, "created_at": db.Raw("now()"), "updated_at": db.Raw("now()"),
	}); err != nil {
		t.Fatal(err)
	}
}
