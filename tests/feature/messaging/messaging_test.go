package messaging_test

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"go.laravel.com/broadcasttest"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/events"
	"app/models"
	"app/services/messaging"
	"app/tests"
)

type room struct {
	client *laraveltest.Client
	ws     *models.Workspace
	owner  models.User
	carla  models.User
	conv   models.Conversation
}

func newRoom(t *testing.T) room {
	client := tests.New(t)
	owner := client.Create(factories.User)
	ws := tests.Workspace(t, client, &owner, "Atlas")
	carla, _ := tests.Member(t, client, ws, models.RoleMember)
	conv := tests.Channel(t, client, ws, "produto", false, &owner, &carla)

	return room{client, ws, owner, carla, conv}
}

func (r room) send(user *models.User, body map[string]any) {
	r.client.ActingAs(user).From(r.convPath()).PostJSON(r.convPath()+"/messages", body).AssertOK()
}

func (r room) convPath() string {
	return fmt.Sprintf("/w/atlas/c/%d", r.conv.ID)
}

func msgPath(m models.Message, rest string) string {
	return fmt.Sprintf("/w/atlas/messages/%d%s", m.ID, rest)
}

func last(t *testing.T, client *laraveltest.Client) models.Message {
	t.Helper()
	msg, err := model.Query[models.Message]().Latest("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return msg
}

func TestSendingTheSameClientIDTwiceIsOneMessage(t *testing.T) {
	r := newRoom(t)

	r.send(&r.carla, map[string]any{"body": "Bom dia", "client_id": "c-1"})
	r.send(&r.carla, map[string]any{"body": "Bom dia", "client_id": "c-1"})
	r.send(&r.carla, map[string]any{"body": "Bom dia", "client_id": "c-2"})
	r.send(&r.owner, map[string]any{"body": "Bom dia", "client_id": "c-1"})

	n, err := model.Query[models.Message]().Count(r.client.Context())
	if err != nil || n != 3 {
		t.Errorf("messages = %d (%v), want 3", n, err)
	}
}

func TestAConversationPagesByCursor(t *testing.T) {
	r := newRoom(t)
	var first models.Message
	for i := range 55 {
		m := tests.Message(t, r.client, r.conv, &r.owner, nil)
		if i == 0 {
			first = m
		}
	}
	tests.Message(t, r.client, r.conv, &r.carla, &first)

	res := r.client.ActingAs(&r.carla).Get(r.convPath()).AssertOK()
	page := res.Prop[[]map[string]any]("messages")
	older := res.Prop[float64]("older")
	if len(page) != 50 || older == 0 {
		t.Fatalf("first page = %d messages, older = %v", len(page), older)
	}

	res = r.client.ActingAs(&r.carla).Get(fmt.Sprintf("%s?from=%d", r.convPath(), int64(older))).AssertOK()
	page = res.Prop[[]map[string]any]("messages")
	if len(page) != 55 || page[0]["id"] != fmt.Sprint(first.ID) {
		t.Errorf("window = %d messages, want the older ones and the newest", len(page))
	}
	res.AssertProp("older", 0).AssertProp("newer", false).AssertProp("messages.0.thread.replies", 1)
}

func TestRepliesComeInPagesAndOnlyForTheOpenThread(t *testing.T) {
	r := newRoom(t)
	root := tests.Message(t, r.client, r.conv, &r.owner, nil)
	first := tests.Message(t, r.client, r.conv, &r.owner, &root)
	for range 54 {
		tests.Message(t, r.client, r.conv, &r.carla, &root)
	}
	get := func(query string) (*webtest.Response, []map[string]any) {
		res := r.client.ActingAs(&r.carla).Get(r.convPath() + query).AssertOK()
		return res, res.Prop[[]map[string]any]("messages")
	}

	res, page := get("")
	if len(page) != 1 {
		t.Errorf("the channel brought %d messages, want only the root", len(page))
	}
	res.AssertProp("messages.0.thread.replies", 55).
		AssertProp("messages.0.thread.users", []any{fmt.Sprint(r.owner.ID), fmt.Sprint(r.carla.ID)})

	thread := fmt.Sprintf("?panel=thread:%d", root.ID)
	res, page = get(thread)
	if len(page) != 1+messaging.PageSize {
		t.Errorf("the thread brought %d messages", len(page))
	}
	res.AssertProp("olderReplies", first.ID)

	res, page = get(fmt.Sprintf("%s&reply=%d", thread, first.ID))
	if len(page) != 56 || page[1]["id"] != fmt.Sprint(first.ID) {
		t.Errorf("going back brought %d messages", len(page))
	}
	res.AssertProp("olderReplies", 0).AssertProp("newerReplies", false)

	other := tests.Channel(t, r.client, r.ws, "vendas", false, &r.carla)
	res = r.client.ActingAs(&r.carla).Get(fmt.Sprintf("/w/atlas/c/%d%s", other.ID, thread)).AssertOK()
	res.AssertProp("messages", []any{})
}

func TestLinksWithTheOldParametersStillOpen(t *testing.T) {
	r := newRoom(t)
	browser := r.client.ActingAs(&r.carla).WithoutRedirects()

	browser.Get(r.convPath() + "?desde=7&painel=thread:7").AssertRedirect(r.convPath() + "?from=7&panel=thread%3A7")
	browser.Get("/w/atlas/activity?tipo=mencao").AssertRedirect("/w/atlas/activity?type=mention")
	browser.Get(r.convPath() + "?painel=perfil:7").AssertRedirect(r.convPath() + "?panel=profile%3A7")
	browser.Get("/superadmin?status=sem-admin").AssertRedirect("/superadmin?status=no-admin")
	browser.Get("/setup?etapa=servidor").AssertRedirect("/setup?step=server")
}

func TestAConversationOpensAtAnOldMessageEvenFarFromTheNewest(t *testing.T) {
	r := newRoom(t)
	rows := make([]models.Message, messaging.MaxWindow+60)
	for i := range rows {
		rows[i] = models.Message{ConversationID: r.conv.ID, UserID: r.owner.ID, Body: "Rota"}
	}
	if err := model.InsertMany(r.client.Context(), rows); err != nil {
		t.Fatal(err)
	}
	old := last(t, r.client).ID - messaging.MaxWindow - 5

	res := r.client.ActingAs(&r.carla).Get(fmt.Sprintf("%s?from=%d", r.convPath(), old)).AssertOK()
	page := res.Prop[[]map[string]any]("messages")
	if len(page) != messaging.MaxWindow || page[0]["id"] != fmt.Sprint(old) {
		t.Errorf("window = %d messages", len(page))
	}
	res.AssertProp("newer", true).AssertProp("older", old-messaging.PageSize)

	res = r.client.ActingAs(&r.carla).Get(fmt.Sprintf("%s?from=%d", r.convPath(), last(t, r.client).ID)).AssertOK()
	if page := res.Prop[[]map[string]any]("messages"); len(page) != messaging.PageSize {
		t.Errorf("page = %d messages", len(page))
	}
}

func TestEditingAndDeletingOwnMessagesFor15Minutes(t *testing.T) {
	r := newRoom(t)
	r.send(&r.carla, map[string]any{"body": "Reunião às 10h"})
	msg := last(t, r.client)

	r.client.ActingAs(&r.carla).From(r.convPath()).PatchJSON(msgPath(msg, ""), map[string]any{"body": "Reunião às 11h"}).AssertOK()
	r.client.AssertDatabaseHas("messages", db.Values{"id": msg.ID, "body": "Reunião às 11h"})
	r.client.ActingAs(&r.carla).Get(r.convPath()).AssertProp("messages.0.edited", true)

	r.client.ActingAs(&r.owner).PatchJSON(msgPath(msg, ""), map[string]any{"body": "minha"}).AssertForbidden()
	r.client.ActingAs(&r.owner).Delete(msgPath(msg, "")).AssertForbidden()

	r.client.Travel(16 * time.Minute)
	r.client.ActingAs(&r.carla).PatchJSON(msgPath(msg, ""), map[string]any{"body": "tarde demais"}).AssertForbidden()
	r.client.ActingAs(&r.carla).Delete(msgPath(msg, "")).AssertForbidden()
	r.client.AssertDatabaseHas("messages", db.Values{"id": msg.ID, "body": "Reunião às 11h", "deleted_at": nil})
}

func TestEditingTakesEditOwn(t *testing.T) {
	r := newRoom(t)
	roberto, _ := tests.Member(t, r.client, r.ws, models.RoleMessagesOnly)
	tests.Channel(t, r.client, r.ws, "motoristas", false, &roberto)
	if err := model.Create(r.client.Context(), &models.ConversationMember{ConversationID: r.conv.ID, UserID: roberto.ID, JoinedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	r.send(&roberto, map[string]any{"body": "Chegando"})
	msg := last(t, r.client)

	r.client.ActingAs(&roberto).PatchJSON(msgPath(msg, ""), map[string]any{"body": "Atrasado"}).AssertForbidden()
	r.client.ActingAs(&roberto).Delete(msgPath(msg, "")).AssertForbidden()
}

func TestADeleteThatFailsHalfwayKeepsTheMessage(t *testing.T) {
	r := newRoom(t)
	root := tests.Message(t, r.client, r.conv, &r.carla, nil)
	tests.Message(t, r.client, r.conv, &r.owner, &root)
	broadcasts := broadcasttest.New(r.client)
	// Looking for the files comes after deleting the messages, and now fails.
	if _, err := db.Exec(r.client.Context(), "alter table attachments rename to attachments_gone"); err != nil {
		t.Fatal(err)
	}

	r.client.ActingAs(&r.carla).From(r.convPath()).Delete(msgPath(root, "")).AssertStatus(http.StatusInternalServerError)

	if n, err := model.Query[models.Message]().WhereNotNull("deleted_at").Count(r.client.Context()); n != 0 || err != nil {
		t.Errorf("%d messages were deleted (%v)", n, err)
	}
	broadcasts.AssertNotBroadcasted[events.ConversationChanged]()
}

func TestDeletingAMessageAgainChangesNothing(t *testing.T) {
	r := newRoom(t)
	msg := tests.Message(t, r.client, r.conv, &r.carla, nil)
	broadcasts := broadcasttest.New(r.client)
	r.client.ActingAs(&r.carla).From(r.convPath()).Delete(msgPath(msg, "")).AssertOK()
	deleted := last(t, r.client)

	r.client.Travel(time.Minute)
	r.client.ActingAs(&r.carla).From(r.convPath()).Delete(msgPath(msg, "")).AssertNotFound()

	if again := last(t, r.client); !again.DeletedAt.Equal(*deleted.DeletedAt) {
		t.Errorf("deleted at %v, then at %v", deleted.DeletedAt, again.DeletedAt)
	}
	broadcasts.AssertBroadcastedTimes[events.ConversationChanged](1)
}

func TestARetriedSendSucceedsEvenIfTheConversationChanged(t *testing.T) {
	r := newRoom(t)
	root := tests.Message(t, r.client, r.conv, &r.owner, nil)
	reply := map[string]any{"body": "Sim", "parent_id": root.ID, "client_id": "c-1"}
	r.send(&r.carla, reply)

	r.client.ActingAs(&r.owner).From(r.convPath()).Delete(msgPath(root, "")).AssertOK()
	r.send(&r.carla, reply)
	r.client.ActingAs(&r.owner).From(r.convPath()).Post(r.convPath()+"/archive", nil).AssertOK()
	r.send(&r.carla, reply)

	r.client.AssertDatabaseCount("messages", 2)
}

func TestDeletingAMessageTakesItsThread(t *testing.T) {
	r := newRoom(t)
	r.send(&r.carla, map[string]any{"body": "Deploy hoje?"})
	root := last(t, r.client)
	r.send(&r.owner, map[string]any{"body": "Sim", "parent_id": root.ID})
	reply := last(t, r.client)
	other := tests.Message(t, r.client, r.conv, &r.owner, nil)

	r.client.ActingAs(&r.carla).From(r.convPath()).Delete(msgPath(root, "")).AssertOK()

	for _, id := range []int64{root.ID, reply.ID} {
		if n, _ := model.Query[models.Message]().WhereEq("id", id).WhereNotNull("deleted_at").Count(r.client.Context()); n != 1 {
			t.Errorf("message %d wasn't deleted", id)
		}
	}
	r.client.AssertDatabaseHas("messages", db.Values{"id": other.ID, "deleted_at": nil})
	r.client.ActingAs(&r.carla).Get(r.convPath()).AssertProp("messages.0.id", fmt.Sprint(other.ID))
}

func TestReactingTwiceIsOneReaction(t *testing.T) {
	r := newRoom(t)
	msg := tests.Message(t, r.client, r.conv, &r.owner, nil)

	r.client.ActingAs(&r.carla).From(r.convPath()).PostJSON(msgPath(msg, "/reactions"), map[string]any{"emoji": "👍"}).AssertOK()
	r.client.ActingAs(&r.owner).From(r.convPath()).PostJSON(msgPath(msg, "/reactions"), map[string]any{"emoji": "👍"}).AssertOK()
	r.client.ActingAs(&r.carla).Get(r.convPath()).
		AssertProp("messages.0.reactions.0.emoji", "👍").
		AssertProp("messages.0.reactions.0.users", []any{fmt.Sprint(r.carla.ID), fmt.Sprint(r.owner.ID)})

	r.client.ActingAs(&r.carla).From(r.convPath()).PostJSON(msgPath(msg, "/reactions"), map[string]any{"emoji": "👍"}).AssertOK()
	r.client.AssertDatabaseCount("reactions", 2)

	for range 2 {
		r.client.ActingAs(&r.carla).From(r.convPath()).DeleteJSON(msgPath(msg, "/reactions"), map[string]any{"emoji": "👍"}).AssertOK()
	}
	r.client.AssertDatabaseMissing("reactions", db.Values{"message_id": msg.ID, "user_id": r.carla.ID})

	if _, err := model.Query[models.RolePermission]().WhereEq("workspace_id", r.ws.ID).WhereEq("role", models.RoleMember).
		WhereEq("permission", models.PermReact).Update(r.client.Context(), db.Values{"allowed": false}); err != nil {
		t.Fatal(err)
	}
	r.client.ActingAs(&r.carla).PostJSON(msgPath(msg, "/reactions"), map[string]any{"emoji": "🎉"}).AssertForbidden()
}

func TestPinningTakesPermission(t *testing.T) {
	r := newRoom(t)
	roberto, _ := tests.Member(t, r.client, r.ws, models.RoleMessagesOnly)
	if err := model.Create(r.client.Context(), &models.ConversationMember{ConversationID: r.conv.ID, UserID: roberto.ID, JoinedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	msg := tests.Message(t, r.client, r.conv, &r.owner, nil)

	r.client.ActingAs(&roberto).Post(msgPath(msg, "/pin"), nil).AssertForbidden()
	r.client.ActingAs(&r.carla).From(r.convPath()).Post(msgPath(msg, "/pin"), nil).AssertOK()
	r.client.ActingAs(&r.carla).Get(r.convPath()).AssertProp("messages.0.pinned", true)
	r.client.ActingAs(&r.carla).From(r.convPath()).Delete(msgPath(msg, "/pin")).AssertOK()
	r.client.AssertDatabaseHas("messages", db.Values{"id": msg.ID, "pinned_at": nil})
}

func TestSavingAMessage(t *testing.T) {
	r := newRoom(t)
	msg := tests.Message(t, r.client, r.conv, &r.owner, nil)

	r.client.ActingAs(&r.carla).From(r.convPath()).Post(msgPath(msg, "/save"), nil).AssertOK().
		AssertProp("saved", []any{fmt.Sprint(msg.ID)})
	r.client.ActingAs(&r.carla).From(r.convPath()).Delete(msgPath(msg, "/save")).AssertOK().
		AssertProp("saved", []any{})
}

func TestMentionsAreRecordedOnTheServer(t *testing.T) {
	r := newRoom(t)
	if err := model.Update(r.client.Context(), &r.carla, db.Values{"name": "Carla Mendes"}); err != nil {
		t.Fatal(err)
	}
	roberto, _ := tests.Member(t, r.client, r.ws, models.RoleMessagesOnly)
	if err := model.Create(r.client.Context(), &models.ConversationMember{ConversationID: r.conv.ID, UserID: roberto.ID, JoinedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}

	r.send(&r.owner, map[string]any{"body": "@Carla Mendes pode revisar? @canal"})
	msg := last(t, r.client)
	r.client.AssertDatabaseHas("message_mentions", db.Values{"message_id": msg.ID, "kind": "user", "user_id": r.carla.ID})
	r.client.AssertDatabaseHas("message_mentions", db.Values{"message_id": msg.ID, "kind": "channel"})

	r.client.ActingAs(&r.owner).From(r.convPath()).PatchJSON(msgPath(msg, ""), map[string]any{"body": "@Carla Mendes pode revisar?"}).AssertOK()
	r.client.AssertDatabaseMissing("message_mentions", db.Values{"message_id": msg.ID, "kind": "channel"})
	r.client.AssertDatabaseHas("message_mentions", db.Values{"message_id": msg.ID, "kind": "user", "user_id": r.carla.ID})

	r.send(&roberto, map[string]any{"body": "@canal cheguei"})
	r.client.AssertDatabaseMissing("message_mentions", db.Values{"message_id": last(t, r.client).ID})
}

func TestDraftsLiveOnTheServer(t *testing.T) {
	r := newRoom(t)
	root := tests.Message(t, r.client, r.conv, &r.owner, nil)
	key := fmt.Sprint(r.conv.ID)
	thread := fmt.Sprintf("thread:%d", root.ID)

	r.client.ActingAs(&r.carla).From(r.convPath()).PostJSON("/w/atlas/drafts", map[string]any{"conversation_id": r.conv.ID, "body": "Rascunho"}).AssertOK()
	r.client.ActingAs(&r.carla).From(r.convPath()).PostJSON("/w/atlas/drafts", map[string]any{"conversation_id": r.conv.ID, "body": "Rascunho 2"}).AssertOK()
	r.client.ActingAs(&r.carla).From(r.convPath()).PostJSON("/w/atlas/drafts", map[string]any{"conversation_id": r.conv.ID, "parent_id": root.ID, "body": "Na thread"}).
		AssertOK().AssertProp("drafts", map[string]any{key: "Rascunho 2", thread: "Na thread"})

	r.send(&r.carla, map[string]any{"body": "Também no canal", "keep_draft": true})
	r.client.ActingAs(&r.carla).Get(r.convPath()).AssertProp("drafts", map[string]any{key: "Rascunho 2", thread: "Na thread"})
	r.send(&r.carla, map[string]any{"body": "Rascunho 2"})
	r.client.ActingAs(&r.carla).From(r.convPath()).PostJSON("/w/atlas/drafts", map[string]any{"conversation_id": r.conv.ID, "parent_id": root.ID, "body": ""}).
		AssertOK().AssertProp("drafts", map[string]any{})
}

func TestAnArchivedChannelIsReadOnly(t *testing.T) {
	r := newRoom(t)
	msg := tests.Message(t, r.client, r.conv, &r.carla, nil)
	if err := model.Update(r.client.Context(), &r.conv, db.Values{"archived_at": time.Now()}); err != nil {
		t.Fatal(err)
	}

	r.client.ActingAs(&r.carla).PostJSON(r.convPath()+"/messages", map[string]any{"body": "oi"}).AssertForbidden()
	r.client.ActingAs(&r.carla).PatchJSON(msgPath(msg, ""), map[string]any{"body": "editada"}).AssertForbidden()
	r.client.ActingAs(&r.carla).PostJSON(msgPath(msg, "/reactions"), map[string]any{"emoji": "👍"}).AssertForbidden()
	r.client.ActingAs(&r.carla).Get(r.convPath()).AssertProp("messages.0.id", fmt.Sprint(msg.ID))
}

func TestAReplyQuotesAMessageOfTheSameConversation(t *testing.T) {
	r := newRoom(t)
	r.send(&r.carla, map[string]any{"body": "Deploy hoje?"})
	asked := last(t, r.client)
	r.send(&r.owner, map[string]any{"body": "Sim, às 18h", "reply_to_id": asked.ID})

	res := r.client.ActingAs(&r.carla).Get(r.convPath()).AssertOK()
	res.AssertProp("messages.1.replyTo.id", fmt.Sprint(asked.ID))
	res.AssertProp("messages.1.replyTo.userId", fmt.Sprint(r.carla.ID))
	res.AssertProp("messages.1.replyTo.text", "Deploy hoje?")

	r.client.ActingAs(&r.carla).From(r.convPath()).Delete(msgPath(asked, "")).AssertOK()
	r.client.ActingAs(&r.carla).Get(r.convPath()).AssertProp("messages.0.replyTo.text", "")

	elsewhere := tests.Channel(t, r.client, r.ws, "random", false, &r.owner, &r.carla)
	other := tests.Message(t, r.client, elsewhere, &r.owner, nil)
	r.client.ActingAs(&r.carla).From(r.convPath()).
		PostJSON(r.convPath()+"/messages", map[string]any{"body": "Oi", "reply_to_id": other.ID}).AssertNotFound()
}

func TestAMentionCallsOnlyTheWholeName(t *testing.T) {
	r := newRoom(t)
	ana := r.client.Create(factories.User, func(u *models.User) { u.Name = "Ana" })
	anaPaula := r.client.Create(factories.User, func(u *models.User) { u.Name = "Ana Paula" })
	for _, u := range []models.User{ana, anaPaula} {
		if err := model.Create(r.client.Context(), &models.WorkspaceMember{WorkspaceID: r.ws.ID, UserID: u.ID, Role: models.RoleMember}); err != nil {
			t.Fatal(err)
		}
	}

	r.send(&r.owner, map[string]any{"body": "@Ana Paula, pode ver?"})
	msg := last(t, r.client)
	r.client.AssertDatabaseHas("message_mentions", db.Values{"message_id": msg.ID, "user_id": anaPaula.ID})
	r.client.AssertDatabaseMissing("message_mentions", db.Values{"message_id": msg.ID, "user_id": ana.ID})

	r.send(&r.owner, map[string]any{"body": "@Anabela e @Ana"})
	r.client.AssertDatabaseHas("message_mentions", db.Values{"message_id": last(t, r.client).ID, "user_id": ana.ID})
	r.send(&r.owner, map[string]any{"body": "@Anabela"})
	r.client.AssertDatabaseMissing("message_mentions", db.Values{"message_id": last(t, r.client).ID, "user_id": ana.ID})
}
