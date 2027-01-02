package messaging_test

import (
	"fmt"
	"net/url"
	"slices"
	"testing"
	"time"

	"go.laravel.com/broadcast"
	"go.laravel.com/broadcasttest"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/events"
	"app/models"
	"app/services/people"
	"app/tests"
)

func TestSendingAMessageReachesTheConversationAndTheOtherMembers(t *testing.T) {
	r := newRoom(t)
	broadcasts := broadcasttest.New(r.client)
	outsider, _ := tests.Member(t, r.client, r.ws, models.RoleMember)

	r.send(&r.carla, map[string]any{"body": fmt.Sprintf("@%s olha isso, @%s", r.owner.Name, outsider.Name), "client_id": "c-1"})
	msg := last(t, r.client)

	broadcasts.AssertBroadcasted(func(e events.ConversationChanged, b broadcasttest.Broadcast) bool {
		return b.Channels[0] == broadcast.Private(fmt.Sprintf("conversations.%d", r.conv.ID)) &&
			e.What == events.MessageSent && e.MessageID == msg.ID && e.ClientID == "c-1" &&
			b.Payload()["text"] == nil && b.Payload()["body"] == nil
	})
	broadcasts.AssertBroadcasted(func(e events.InboxChanged, b broadcasttest.Broadcast) bool {
		return len(b.Channels) == 1 && b.Channels[0] == broadcast.Private(fmt.Sprintf("users.%d", r.owner.ID)) &&
			len(e.Mentioned) == 1 && e.Mentioned[0] == fmt.Sprint(r.owner.ID)
	})
}

func TestTheInboxTellsDirectMessagesAndMutedConversationsApart(t *testing.T) {
	r := newRoom(t)
	r.client.ActingAs(&r.owner).From(r.convPath()).Post(r.convPath()+"/mute", nil).AssertOK()
	rafael, _ := tests.Member(t, r.client, r.ws, models.RoleMember)
	if err := model.Create(r.client.Context(), &models.ConversationMember{ConversationID: r.conv.ID, UserID: rafael.ID, JoinedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	broadcasts := broadcasttest.New(r.client)

	r.send(&r.carla, map[string]any{"body": "Bom dia"})
	for userID, muted := range map[int64]bool{r.owner.ID: true, rafael.ID: false} {
		broadcasts.AssertBroadcasted(func(e events.InboxChanged, _ broadcasttest.Broadcast) bool {
			return slices.Equal(e.UserIDs, []int64{userID}) && e.Muted == muted && !e.Direct && !e.Opened
		})
	}

	r.client.ActingAs(&r.carla).WithoutRedirects().PostJSON("/w/atlas/dms", map[string]any{"user_ids": []int64{r.owner.ID}})
	dm, err := model.Query[models.Conversation]().Latest("id").First(r.client.Context())
	if err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/w/atlas/c/%d", dm.ID)
	r.client.ActingAs(&r.carla).From(path).PostJSON(path+"/messages", map[string]any{"body": "Oi"}).AssertOK()
	for _, opened := range []bool{true, false} {
		broadcasts.AssertBroadcasted(func(e events.InboxChanged, _ broadcasttest.Broadcast) bool {
			return e.ConversationID == dm.ID && e.Opened == opened && e.Direct == !opened
		})
	}
}

func TestARetriedSendBroadcastsOnce(t *testing.T) {
	r := newRoom(t)
	broadcasts := broadcasttest.New(r.client)

	r.send(&r.carla, map[string]any{"body": "Bom dia", "client_id": "c-1"})
	r.send(&r.carla, map[string]any{"body": "Bom dia", "client_id": "c-1"})

	broadcasts.AssertBroadcastedTimes[events.ConversationChanged](1)
}

func TestChangesToAMessageReachTheConversation(t *testing.T) {
	r := newRoom(t)
	msg := tests.Message(t, r.client, r.conv, &r.carla, nil)
	broadcasts := broadcasttest.New(r.client)
	as := r.client.ActingAs(&r.carla).From(r.convPath())

	as.PatchJSON(msgPath(msg, ""), map[string]any{"body": "editada"}).AssertOK()
	as.PostJSON(msgPath(msg, "/reactions"), map[string]any{"emoji": "👍"}).AssertOK()
	as.Post(msgPath(msg, "/pin"), nil).AssertOK()
	as.Delete(msgPath(msg, "")).AssertOK()

	for _, what := range []string{events.MessageEdited, events.MessageReacted, events.MessagePinned, events.MessageDeleted} {
		broadcasts.AssertBroadcasted(func(e events.ConversationChanged, _ broadcasttest.Broadcast) bool {
			return e.What == what && e.MessageID == msg.ID
		})
	}
	broadcasts.AssertNotBroadcasted[events.InboxChanged]()
}

func TestANewDMReachesTheOtherPerson(t *testing.T) {
	r := newRoom(t)
	broadcasts := broadcasttest.New(r.client)

	r.client.ActingAs(&r.carla).WithoutRedirects().PostJSON("/w/atlas/dms", map[string]any{"user_ids": []int64{r.owner.ID}})
	r.client.ActingAs(&r.carla).WithoutRedirects().PostJSON("/w/atlas/dms", map[string]any{"user_ids": []int64{r.owner.ID}})

	broadcasts.AssertBroadcastedTimes[events.InboxChanged](1)
	broadcasts.AssertBroadcasted(func(_ events.InboxChanged, b broadcasttest.Broadcast) bool {
		return b.Channels[0] == broadcast.Private(fmt.Sprintf("users.%d", r.owner.ID))
	})
}

func TestRemovingAMemberLogsTheirTabsOut(t *testing.T) {
	r := newRoom(t)
	broadcasts := broadcasttest.New(r.client)
	member, err := models.ActiveMembers().WhereEq("user_id", r.carla.ID).First(r.client.Context())
	if err != nil {
		t.Fatal(err)
	}

	r.client.ActingAs(&r.owner).Delete(fmt.Sprintf("/w/atlas/admin/members/%d", member.ID)).AssertOK()

	broadcasts.AssertBroadcasted(func(_ events.AccessRevoked, b broadcasttest.Broadcast) bool {
		return b.Channels[0] == broadcast.Private(fmt.Sprintf("users.%d", r.carla.ID))
	})
}

func TestAProfileChangeReachesTheWorkspace(t *testing.T) {
	r := newRoom(t)
	broadcasts := broadcasttest.New(r.client)

	r.client.ActingAs(&r.carla).From("/w/atlas/profile").
		Patch("/w/atlas/profile", url.Values{"name": {"Carla Dias"}, "title": {""}, "status": {"Em reunião"}}).AssertOK()

	broadcasts.AssertBroadcasted(func(e events.MemberChanged, b broadcasttest.Broadcast) bool {
		return b.Channels[0] == broadcast.Presence("workspaces.atlas") && e.UserID == r.carla.ID
	})
}

func TestSomeoneNewReachesTheOpenScreens(t *testing.T) {
	r := newRoom(t)
	emails := mailtest.New(r.client)
	broadcasts := broadcasttest.New(r.client)
	newcomer := r.client.Create(factories.User)
	announced := func(userID int64) {
		t.Helper()
		broadcasts.AssertBroadcasted(func(e events.MemberChanged, b broadcasttest.Broadcast) bool {
			return b.Channels[0] == broadcast.Presence("workspaces.atlas") && e.UserID == userID
		})
	}

	link := "/invite/" + tests.LinkCode(t, r.client, r.ws)
	r.client.ActingAs(&newcomer).Post(link, nil).AssertOK()
	announced(newcomer.ID)

	r.client.ActingAs(&newcomer).Post(link, nil).AssertOK()
	broadcasts.AssertBroadcastedTimes[events.MemberChanged](1)

	tests.Employees(t, r.client, emails, &r.owner, "atlas", 0,
		people.NewEmployee{Name: "Rui Prado", EmployeeNumber: "1001", Email: "rui@empresa.com.br"},
		people.NewEmployee{Name: "Lia Prado", EmployeeNumber: "1002", Email: "lia@empresa.com.br"})
	announced(0)
	broadcasts.AssertBroadcastedTimes[events.MemberChanged](2)
}
