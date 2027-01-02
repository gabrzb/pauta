package messaging_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestActivityShowsMentionsAndRepliesToMyThreads(t *testing.T) {
	r := newRoom(t)
	r.send(&r.carla, map[string]any{"body": "@" + r.owner.Name + " pode revisar?"})
	r.send(&r.owner, map[string]any{"body": "minha pergunta"})
	question := last(t, r.client)
	r.send(&r.carla, map[string]any{"body": "respondido", "parent_id": question.ID})
	r.send(&r.carla, map[string]any{"body": "conversa solta"})
	r.send(&r.owner, map[string]any{"body": "@" + r.owner.Name + " nota para mim"})

	r.client.ActingAs(&r.owner).Get("/w/atlas/activity").AssertOK().
		AssertProp("items.0.text", "respondido").AssertProp("items.0.kind", "reply").
		AssertProp("items.1.kind", "mention").
		AssertPropMissing("items.2")
	r.client.ActingAs(&r.carla).Get("/w/atlas/activity").AssertOK().AssertProp("items", []any{})
}

func TestThreadsListsWhatIStartedOrAnswered(t *testing.T) {
	r := newRoom(t)
	r.send(&r.owner, map[string]any{"body": "da dona"})
	mine := last(t, r.client)
	r.send(&r.carla, map[string]any{"body": "re", "parent_id": mine.ID})
	r.send(&r.carla, map[string]any{"body": "re 2", "parent_id": mine.ID})
	r.send(&r.carla, map[string]any{"body": "sem resposta"})

	r.client.ActingAs(&r.carla).Get("/w/atlas/threads").AssertOK().
		AssertProp("items.0.text", "da dona").AssertProp("items.0.replies", float64(2)).AssertPropMissing("items.1")
	r.client.ActingAs(&r.owner).Get("/w/atlas/threads").AssertProp("items.0.text", "da dona").AssertPropMissing("items.1")
}

func TestThreadsStartWithTheLatestReply(t *testing.T) {
	r := newRoom(t)
	old := tests.Message(t, r.client, r.conv, &r.carla, nil)
	for range 51 {
		root := tests.Message(t, r.client, r.conv, &r.carla, nil)
		tests.Message(t, r.client, r.conv, &r.owner, &root)
	}
	tests.Message(t, r.client, r.conv, &r.owner, &old)

	r.client.ActingAs(&r.carla).Get("/w/atlas/threads").AssertOK().
		AssertProp("items.0.id", fmt.Sprint(old.ID)).AssertProp("items.0.replies", 1)
}

func TestSavedAndDraftsShowOnlyWhatIStillRead(t *testing.T) {
	r := newRoom(t)
	other := tests.Channel(t, r.client, r.ws, "vendas", false, &r.owner, &r.carla)
	msg := tests.Message(t, r.client, r.conv, &r.owner, nil)
	gone := tests.Message(t, r.client, other, &r.owner, nil)
	for _, m := range []models.Message{msg, gone} {
		r.client.ActingAs(&r.carla).From("/w/atlas").Post(msgPath(m, "/save"), nil)
	}
	for _, c := range []models.Conversation{r.conv, other} {
		r.client.ActingAs(&r.carla).From("/w/atlas").PostJSON("/w/atlas/drafts", map[string]any{"conversation_id": c.ID, "body": "pela metade"})
	}
	r.client.ActingAs(&r.carla).From(fmt.Sprintf("/w/atlas/c/%d", other.ID)).Delete(fmt.Sprintf("/w/atlas/c/%d/members", other.ID))

	r.client.ActingAs(&r.carla).Get("/w/atlas/saved").AssertOK().
		AssertProp("items.data.0.id", fmt.Sprint(msg.ID)).AssertProp("items.total", 1)
	r.client.ActingAs(&r.carla).Get("/w/atlas/drafts").AssertOK().
		AssertProp("items.0.convId", fmt.Sprint(r.conv.ID)).AssertProp("items.0.text", "pela metade").AssertPropMissing("items.1")

	r.client.ActingAs(&r.carla).Get("/w/atlas/activity").
		AssertProp("saved", []any{fmt.Sprint(msg.ID)}).AssertProp("drafts", map[string]any{fmt.Sprint(r.conv.ID): "pela metade"})

	r.client.ActingAs(&r.carla).From("/w/atlas/drafts").PostJSON("/w/atlas/drafts", map[string]any{"conversation_id": r.conv.ID, "body": ""})
	r.client.ActingAs(&r.carla).Get("/w/atlas/drafts").AssertProp("items", []any{})
}

func TestTheEmptyListsAreEmpty(t *testing.T) {
	r := newRoom(t)
	for page, prop := range map[string]string{"activity": "items", "threads": "items", "saved": "items.data", "drafts": "items"} {
		r.client.ActingAs(&r.carla).Get("/w/atlas/"+page).AssertOK().AssertProp(prop, []any{})
	}
}

func TestPeopleFollowTheDirectoryPermission(t *testing.T) {
	r := newRoom(t)
	stranger, _ := tests.Member(t, r.client, r.ws, models.RoleMember)
	guest, _ := tests.Member(t, r.client, r.ws, models.RoleGuest)
	if err := db.Table("conversation_members").Insert(r.client.Context(), db.Values{"conversation_id": r.conv.ID, "user_id": guest.ID, "joined_at": db.Raw("now()")}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Table("role_permissions").WhereEq("workspace_id", r.ws.ID).WhereEq("role", models.RoleGuest).
		WhereEq("permission", models.PermDirectory).Update(r.client.Context(), db.Values{"allowed": false}); err != nil {
		t.Fatal(err)
	}

	names := func(user *models.User) map[string]bool {
		got := map[string]bool{}
		for _, p := range r.client.ActingAs(user).Get("/w/atlas/people").AssertOK().Prop[[]map[string]any]("members") {
			got[p["name"].(string)] = true
		}
		return got
	}
	if !names(&r.carla)[stranger.Name] {
		t.Error("with the directory, Carla doesn't find someone she shares no channel with")
	}
	if got := names(&guest); got[stranger.Name] || !got[r.carla.Name] {
		t.Errorf("without the directory, the guest sees %v", got)
	}
}

func TestTheConversationPageSendsItsPinnedMessages(t *testing.T) {
	r := newRoom(t)
	msg := tests.Message(t, r.client, r.conv, &r.owner, nil)
	r.client.ActingAs(&r.owner).From(r.convPath()).Post(msgPath(msg, "/pin"), nil)

	r.client.ActingAs(&r.carla).Get(r.convPath()).AssertOK().AssertProp("pinned.data.0.id", fmt.Sprint(msg.ID))
}

func TestPinnedAndSavedMessagesComeInPages(t *testing.T) {
	r := newRoom(t)
	var first models.Message
	for i := range 21 {
		msg := tests.Message(t, r.client, r.conv, &r.owner, nil)
		if i == 0 {
			first = msg
		}
		at := time.Date(2027, 1, 1, 0, 0, i, 0, time.UTC)
		if err := model.Update(r.client.Context(), &msg, db.Values{"pinned_at": at}); err != nil {
			t.Fatal(err)
		}
		if err := db.Table("saved_messages").Insert(r.client.Context(), db.Values{"message_id": msg.ID, "user_id": r.carla.ID, "created_at": at}); err != nil {
			t.Fatal(err)
		}
	}

	r.client.ActingAs(&r.carla).Get(r.convPath()+"?page=2").
		AssertProp("pinned.total", 21).AssertProp("pinned.data.0.id", fmt.Sprint(first.ID)).AssertPropMissing("pinned.data.1")
	r.client.ActingAs(&r.carla).Get("/w/atlas/saved?page=2").
		AssertProp("items.total", 21).AssertProp("items.data.0.id", fmt.Sprint(first.ID)).AssertPropMissing("items.data.1")
}
