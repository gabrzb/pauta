package security_test

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// withReverb signs subscriptions: the log and discard connections refuse them all.
var withReverb = laraveltest.Env(map[string]string{
	"BROADCAST_CONNECTION": "reverb",
	"REVERB_APP_ID":        "pauta",
	"REVERB_APP_KEY":       "key",
	"REVERB_APP_SECRET":    "secret",
})

func subscribe(client *laraveltest.Client, user *models.User, channel string) *webtest.Response {
	return client.ActingAs(user).Post("/broadcasting/auth", url.Values{"socket_id": {"1234.5678"}, "channel_name": {channel}})
}

func TestConversationChannelsAdmitOnlyTheirMembers(t *testing.T) {
	client := tests.New(t, withReverb)
	ana := client.Create(factories.User)
	ws := tests.Workspace(t, client, &ana, "Atlas")
	carla, _ := tests.Member(t, client, ws, models.RoleMember)
	public := tests.Channel(t, client, ws, "produto", false, &ana)
	private := tests.Channel(t, client, ws, "diretoria", true, &ana)
	bruno := client.Create(factories.User)
	feira := tests.Workspace(t, client, &bruno, "Feira")
	other := tests.Channel(t, client, feira, "vendas", false, &bruno)

	subscribe(client, &ana, fmt.Sprintf("private-conversations.%d", private.ID)).AssertOK()
	subscribe(client, &carla, fmt.Sprintf("private-conversations.%d", private.ID)).AssertForbidden()
	// Outside a public channel, the messages aren't hers to read yet.
	subscribe(client, &carla, fmt.Sprintf("private-conversations.%d", public.ID)).AssertForbidden()
	subscribe(client, &ana, fmt.Sprintf("private-conversations.%d", other.ID)).AssertForbidden()
	subscribe(client, &ana, "private-conversations.999999").AssertForbidden()
}

func TestUserChannelsAdmitOnlyTheirUser(t *testing.T) {
	client := tests.New(t, withReverb)
	ana := client.Create(factories.User)
	carla := client.Create(factories.User)

	subscribe(client, &ana, fmt.Sprintf("private-users.%d", ana.ID)).AssertOK()
	subscribe(client, &carla, fmt.Sprintf("private-users.%d", ana.ID)).AssertForbidden()
}

func TestWorkspacePresenceAdmitsOnlyActiveMembers(t *testing.T) {
	client := tests.New(t, withReverb)
	ana := client.Create(factories.User)
	tests.Workspace(t, client, &ana, "Atlas")
	stranger := client.Create(factories.User)

	subscribe(client, &ana, "presence-workspaces.atlas").AssertOK()
	subscribe(client, &stranger, "presence-workspaces.atlas").AssertForbidden()
}

func TestARemovedMemberLosesEveryChannelAtOnce(t *testing.T) {
	client := tests.New(t, withReverb)
	ana := client.Create(factories.User)
	ws := tests.Workspace(t, client, &ana, "Atlas")
	carla, member := tests.Member(t, client, ws, models.RoleMember)
	conv := tests.Channel(t, client, ws, "produto", false, &ana, &carla)
	channel := fmt.Sprintf("private-conversations.%d", conv.ID)
	subscribe(client, &carla, channel).AssertOK()

	client.ActingAs(&ana).Delete(fmt.Sprintf("/w/atlas/admin/members/%d", member.ID)).AssertStatus(http.StatusOK)

	subscribe(client, &carla, channel).AssertForbidden()
	subscribe(client, &carla, "presence-workspaces.atlas").AssertForbidden()
}
