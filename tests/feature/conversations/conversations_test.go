package conversations_test

import (
	"fmt"
	"slices"
	"testing"

	"go.laravel.com/broadcasttest"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/events"
	"app/models"
	"app/tests"
)

func path(c models.Conversation, rest string) string {
	return fmt.Sprintf("/w/atlas/c/%d%s", c.ID, rest)
}

func TestAMemberCreatesAChannel(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	ws := tests.Workspace(t, client, &owner, "Atlas")
	carla, _ := tests.Member(t, client, ws, models.RoleMember)

	res := client.ActingAs(&carla).WithoutRedirects().PostJSON("/w/atlas/channels",
		map[string]any{"name": "lancamento-3-9", "description": "Lançamento da 3.9", "private": true})

	conv, err := model.Query[models.Conversation]().WhereEq("name", "lancamento-3-9").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	res.AssertRedirect(path(conv, ""))
	if !conv.Private || conv.CreatedBy != carla.ID || conv.Topic != "Lançamento da 3.9" {
		t.Errorf("channel = %+v", conv)
	}
	client.AssertDatabaseHas("conversation_members", db.Values{"conversation_id": conv.ID, "user_id": carla.ID})
}

func TestAChannelNameIsValidatedAndUnique(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	tests.Workspace(t, client, &owner, "Atlas")

	for _, name := range []string{"", "a", "Produto", "com espaço", "geral"} {
		client.ActingAs(&owner).From("/w/atlas/channels").Post("/w/atlas/channels", map[string][]string{"name": {name}}).
			AssertRedirectBackWithErrors("name")
	}

	other := client.Create(factories.User)
	tests.Workspace(t, client, &other, "Lume")
	client.ActingAs(&other).WithoutRedirects().Post("/w/lume/channels", map[string][]string{"name": {"produto"}}).AssertStatus(302)
	client.ActingAs(&owner).WithoutRedirects().Post("/w/atlas/channels", map[string][]string{"name": {"produto"}}).AssertStatus(302)
}

func TestVisibilityForEachRole(t *testing.T) {
	cases := []struct {
		role   models.Role
		access string
		joins  int
	}{
		{models.RoleOwner, "outside", 302},
		{models.RoleAdmin, "outside", 302},
		{models.RoleMember, "outside", 302},
		{models.RoleGuest, "denied", 403},
		{models.RoleMessagesOnly, "denied", 403},
	}
	for _, c := range cases {
		t.Run(string(c.role), func(t *testing.T) {
			client := tests.New(t)
			founder := client.Create(factories.User)
			ws := tests.Workspace(t, client, &founder, "Atlas")
			person := founder
			if c.role != models.RoleOwner {
				person, _ = tests.Member(t, client, ws, c.role)
			}
			public := tests.Channel(t, client, ws, "produto", false)
			private := tests.Channel(t, client, ws, "diretoria", true)
			dm := models.Conversation{WorkspaceID: ws.ID, Kind: models.KindDM, CreatedBy: founder.ID}
			if err := model.Create(client.Context(), &dm); err != nil {
				t.Fatal(err)
			}

			client.ActingAs(&person).Get(path(public, "")).AssertOK().AssertProp("access", c.access)
			client.ActingAs(&person).Get(path(private, "")).AssertNotFound()
			client.ActingAs(&person).Get(path(dm, "")).AssertNotFound()
			client.ActingAs(&person).WithoutRedirects().Post(path(private, "/members"), nil).AssertNotFound()

			others := client.ActingAs(&person).Get("/w/atlas/channels").Prop[[]map[string]any]("otherChannels")
			if visible := len(others) > 0; visible != (c.access == "outside") {
				t.Errorf("otherChannels = %v", others)
			}
			for _, o := range others {
				if o["name"] == "diretoria" {
					t.Error("a private channel is listed to a non-member")
				}
			}

			client.ActingAs(&person).WithoutRedirects().Post(path(public, "/members"), nil).AssertStatus(c.joins)
		})
	}
}

func TestJoiningAChannelPutsItInTheSidebar(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	ws := tests.Workspace(t, client, &owner, "Atlas")
	carla, _ := tests.Member(t, client, ws, models.RoleMember)
	produto := tests.Channel(t, client, ws, "produto", false, &owner)
	tests.Message(t, client, produto, &owner, nil)

	client.ActingAs(&carla).WithoutRedirects().Post(path(produto, "/members"), nil).AssertRedirect(path(produto, ""))

	res := client.ActingAs(&carla).Get("/w/atlas/channels").
		AssertProp("conversations.0.name", "produto").
		AssertProp("conversations.0.unread", 0).
		AssertProp("otherChannels.0.name", "geral")
	if others := res.Prop[[]any]("otherChannels"); len(others) != 1 {
		t.Errorf("otherChannels = %v", others)
	}
}

func TestLeavingAChannel(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	ws := tests.Workspace(t, client, &owner, "Atlas")
	carla, _ := tests.Member(t, client, ws, models.RoleMember)
	produto := tests.Channel(t, client, ws, "produto", true, &owner, &carla)

	client.ActingAs(&carla).WithoutRedirects().Delete(path(produto, "/members")).AssertStatus(302)

	client.AssertDatabaseMissing("conversation_members", db.Values{"conversation_id": produto.ID, "user_id": carla.ID})
	client.ActingAs(&carla).Get(path(produto, "")).AssertNotFound()
}

func TestConfiguringAChannel(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	ws := tests.Workspace(t, client, &owner, "Atlas")
	carla, _ := tests.Member(t, client, ws, models.RoleMember)
	roberto, _ := tests.Member(t, client, ws, models.RoleMessagesOnly)
	produto := tests.Channel(t, client, ws, "produto", false, &carla, &roberto)

	client.ActingAs(&carla).Get(path(produto, "/settings")).AssertOK().
		AssertInertia("Conversations/Settings").AssertProp("conversation.name", "produto")
	client.ActingAs(&carla).From(path(produto, "/settings")).
		PutJSON(path(produto, ""), map[string]any{"name": "produto-3", "topic": "Roadmap", "description": "Tudo de produto"}).
		AssertFlash("success", "Canal atualizado")
	client.AssertDatabaseHas("conversations", db.Values{"id": produto.ID, "name": "produto-3", "topic": "Roadmap", "description": "Tudo de produto"})

	client.ActingAs(&roberto).PutJSON(path(produto, ""), map[string]any{"name": "meu-canal"}).AssertForbidden()
}

func TestMutingAChannelHidesItsUnreadCount(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	ws := tests.Workspace(t, client, &owner, "Atlas")
	carla, _ := tests.Member(t, client, ws, models.RoleMember)
	produto := tests.Channel(t, client, ws, "produto", false, &owner, &carla)
	tests.Message(t, client, produto, &owner, nil)

	client.ActingAs(&carla).Get("/w/atlas/channels").AssertProp("conversations.0.unread", 1)
	client.ActingAs(&carla).From(path(produto, "/settings")).Post(path(produto, "/mute"), nil).AssertOK()
	client.ActingAs(&carla).Get("/w/atlas/channels").AssertProp("conversations.0.unread", 0).AssertProp("conversations.0.muted", true)
	client.ActingAs(&carla).From(path(produto, "/settings")).Delete(path(produto, "/mute")).AssertOK()
	client.ActingAs(&carla).Get("/w/atlas/channels").AssertProp("conversations.0.unread", 1)
}

func TestUnreadCountsLikeThePrototype(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	ws := tests.Workspace(t, client, &owner, "Atlas")
	carla, _ := tests.Member(t, client, ws, models.RoleMember)
	produto := tests.Channel(t, client, ws, "produto", false, &owner, &carla)

	first := tests.Message(t, client, produto, &owner, nil)
	tests.Message(t, client, produto, &carla, nil)
	tests.Message(t, client, produto, &owner, &first)
	deleted := tests.Message(t, client, produto, &owner, nil)
	if _, err := model.Query[models.Message]().WhereEq("id", deleted.ID).Update(client.Context(), db.Values{"deleted_at": db.Raw("now()")}); err != nil {
		t.Fatal(err)
	}
	tests.Message(t, client, produto, &owner, nil)

	client.ActingAs(&carla).Get("/w/atlas/channels").AssertProp("conversations.0.unread", 2)
	client.ActingAs(&carla).Get(path(produto, "")).AssertProp("access", "member").AssertProp("conversations.0.unread", 0)
	client.ActingAs(&carla).Get("/w/atlas/channels").AssertProp("conversations.0.unread", 0)
	tests.Message(t, client, produto, &owner, nil)
	client.ActingAs(&carla).Get("/w/atlas/channels").AssertProp("conversations.0.unread", 1)
}

func TestArchivingAndRestoringAChannel(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	ws := tests.Workspace(t, client, &owner, "Atlas")
	carla, _ := tests.Member(t, client, ws, models.RoleMember)
	bruno, _ := tests.Member(t, client, ws, models.RoleMember)
	produto := tests.Channel(t, client, ws, "produto", false, &owner, &carla, &bruno)
	if err := model.Update(client.Context(), &produto, db.Values{"created_by": carla.ID}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&bruno).Post(path(produto, "/archive"), nil).AssertForbidden()
	client.ActingAs(&carla).Post(path(produto, "/archive"), nil).AssertFlash("toast", "#produto arquivado")
	client.ActingAs(&carla).Get("/w/atlas/channels").AssertProp("conversations", []any{})
	client.ActingAs(&carla).Get(path(produto, "")).AssertProp("conversation.archived", true)

	stranger, _ := tests.Member(t, client, ws, models.RoleMember)
	client.ActingAs(&stranger).Post(path(produto, "/members"), nil).AssertForbidden()

	client.ActingAs(&carla).Delete(path(produto, "/archive")).AssertForbidden()
	client.ActingAs(&owner).From(path(produto, "")).Delete(path(produto, "/archive")).AssertFlash("success", "#produto restaurado")
	client.AssertDatabaseHas("conversations", db.Values{"id": produto.ID, "archived_at": nil})
}

func TestNewMessageOpensTheExistingDM(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User, func(u *models.User) { u.Name = "Juliana Prado" })
	ws := tests.Workspace(t, client, &owner, "Atlas")
	carla, _ := tests.Member(t, client, ws, models.RoleMember)
	rafael, _ := tests.Member(t, client, ws, models.RoleMember)

	open := func(ids ...int64) string {
		return client.ActingAs(&carla).WithoutRedirects().PostJSON("/w/atlas/dms", map[string]any{"user_ids": ids}).
			AssertStatus(302).Header.Get("Location")
	}
	dm := open(owner.ID)
	if again := open(owner.ID, carla.ID); again != dm {
		t.Errorf("a second DM opened: %s, then %s", dm, again)
	}
	group := open(owner.ID, rafael.ID)
	if group == dm || open(rafael.ID, owner.ID) != group {
		t.Error("the group DM isn't one conversation")
	}

	client.ActingAs(&owner).Get("/w/atlas/dms").
		AssertProp("conversations.1.kind", "dm").
		AssertProp("conversations.1.name", carla.Name)
}

func TestWithoutDMAnyOnlyPeopleSharingAChannel(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	ws := tests.Workspace(t, client, &owner, "Atlas")
	roberto, _ := tests.Member(t, client, ws, models.RoleMessagesOnly)
	marcos, _ := tests.Member(t, client, ws, models.RoleMember)
	carla, _ := tests.Member(t, client, ws, models.RoleMember)
	tests.Channel(t, client, ws, "motoristas", false, &roberto, &marcos)

	client.ActingAs(&roberto).PostJSON("/w/atlas/dms", map[string]any{"user_ids": []int64{carla.ID}}).AssertForbidden()
	client.ActingAs(&roberto).WithoutRedirects().PostJSON("/w/atlas/dms", map[string]any{"user_ids": []int64{marcos.ID}}).AssertStatus(302)
}

func TestUnreadMentionsCountUntilRead(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	ws := tests.Workspace(t, client, &owner, "Atlas")
	carla, _ := tests.Member(t, client, ws, models.RoleMember)
	produto := tests.Channel(t, client, ws, "produto", false, &owner, &carla)
	send := func(body string) {
		client.ActingAs(&owner).From(path(produto, "")).PostJSON(path(produto, "/messages"), map[string]any{"body": body}).AssertOK()
	}

	send("Bom dia")
	send("@" + carla.Name + " revisa?")
	send("@canal deploy às 18h")
	client.ActingAs(&carla).Get("/w/atlas/channels").
		AssertProp("conversations.0.unread", 3).AssertProp("conversations.0.mentions", 2)

	client.ActingAs(&carla).Get(path(produto, "")).AssertOK()
	client.ActingAs(&carla).Get("/w/atlas/channels").AssertProp("conversations.0.mentions", 0)
}

func TestAddingPeopleToAPrivateChannel(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	owner := client.Create(factories.User)
	ws := tests.Workspace(t, client, &owner, "Atlas")
	carla, _ := tests.Member(t, client, ws, models.RoleMember)
	rafael, _ := tests.Member(t, client, ws, models.RoleMember)
	guest, _ := tests.Member(t, client, ws, models.RoleGuest)
	roberto, _ := tests.Member(t, client, ws, models.RoleMessagesOnly)
	stranger := client.Create(factories.User)
	diretoria := tests.Channel(t, client, ws, "diretoria", true, &owner, &guest)
	people := path(diretoria, "/people")
	add := func(ids ...int64) map[string]any { return map[string]any{"user_ids": ids} }

	client.ActingAs(&rafael).PostJSON(people, add(rafael.ID)).AssertNotFound()
	client.ActingAs(&guest).PostJSON(people, add(carla.ID)).AssertForbidden()
	client.ActingAs(&owner).PostJSON(people, add(carla.ID, stranger.ID)).AssertNotFound()
	client.ActingAs(&owner).PostJSON(people, add(roberto.ID)).AssertNotFound()
	client.AssertDatabaseMissing("conversation_members", db.Values{"conversation_id": diretoria.ID, "user_id": carla.ID})

	client.ActingAs(&owner).From(path(diretoria, "")).PostJSON(people, add(carla.ID, guest.ID)).AssertOK()
	client.ActingAs(&carla).Get(path(diretoria, "")).AssertProp("access", "member")
	broadcasts.AssertBroadcasted(func(e events.InboxChanged, _ broadcasttest.Broadcast) bool {
		return e.Joined && slices.Equal(e.UserIDs, []int64{carla.ID})
	})
}

func TestTheConversationTellsWhereTheUnreadStart(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	ws := tests.Workspace(t, client, &owner, "Atlas")
	carla, _ := tests.Member(t, client, ws, models.RoleMember)
	produto := tests.Channel(t, client, ws, "produto", false, &owner, &carla)
	tests.Message(t, client, produto, &owner, nil)
	client.ActingAs(&carla).Get(path(produto, "")).AssertOK()

	tests.Message(t, client, produto, &carla, nil)
	first := tests.Message(t, client, produto, &owner, nil)
	tests.Message(t, client, produto, &owner, nil)

	client.ActingAs(&carla).Get(path(produto, "")).AssertProp("unread", first.ID)
	client.ActingAs(&carla).Get(path(produto, "")).AssertProp("unread", 0)
}

func TestThePeoplePickerAndGroupHandlesFollowTheDirectory(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	ws := tests.Workspace(t, client, &owner, "Atlas")
	carla, _ := tests.Member(t, client, ws, models.RoleMember)
	roberto, _ := tests.Member(t, client, ws, models.RoleMessagesOnly)
	for handle, user := range map[string]models.User{"lideranca": carla, "motoristas": roberto} {
		client.ActingAs(&owner).PostJSON("/w/atlas/admin/groups", map[string]any{
			"name": handle, "handle": handle, "profile": models.RoleMessagesOnly, "user_ids": []int64{user.ID},
		})
	}

	page := client.ActingAs(&owner).Get("/w/atlas/channels").AssertPropMissing("findable")
	if all := page.Prop[[]any]("groupHandles"); len(all) != 2 {
		t.Errorf("groupHandles = %v", all)
	}
	if found := page.ReloadOnly("findable").Prop[[]any]("findable"); len(found) != 3 {
		t.Errorf("findable = %v", found)
	}

	page = client.ActingAs(&roberto).Get("/w/atlas/channels")
	if own := page.Prop[[]map[string]any]("groupHandles"); len(own) != 1 || own[0]["handle"] != "motoristas" {
		t.Errorf("groupHandles = %v", own)
	}
}
