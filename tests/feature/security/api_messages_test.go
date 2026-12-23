package security_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/services/identity"
	"app/tests"
)

func TestTheAPIKeepsTheRulesForChangingMessages(t *testing.T) {
	client := tests.New(t)
	ana := client.Create(factories.User)
	ws := tests.Workspace(t, client, &ana, "Atlas")
	bruno, _ := tests.Member(t, client, ws, models.RoleMember)
	carla, _ := tests.Member(t, client, ws, models.RoleMember)
	conv := tests.Channel(t, client, ws, "diretoria", true, &ana, &bruno)
	other := tests.Channel(t, client, ws, "obras", true, &ana)
	as := func(user *models.User) *laraveltest.Client {
		raw, err := identity.IssueToken(client.Context(), user, "Celular")
		if err != nil {
			t.Fatal(err)
		}

		return client.WithToken(raw)
	}
	base := "/api/v1/w/" + ws.Slug
	msg, elsewhere := tests.Message(t, client, conv, &ana, nil), tests.Message(t, client, other, &ana, nil)
	path := fmt.Sprintf("%s/messages/%d", base, msg.ID)
	posts := fmt.Sprintf("%s/c/%d/messages", base, conv.ID)
	edit, thumb := map[string]any{"body": "corrigida"}, map[string]any{"emoji": "👍"}

	// Someone outside the channel is not told that the message exists.
	as(&carla).PatchJSON(path, edit).AssertNotFound()
	as(&carla).DeleteJSON(path).AssertNotFound()
	as(&carla).PostJSON(path+"/reactions", thumb).AssertNotFound()
	as(&carla).PostJSON(posts, map[string]any{"body": "oi", "parent_id": msg.ID}).AssertNotFound()
	// Someone inside changes only their own.
	as(&bruno).PatchJSON(path, edit).AssertForbidden().AssertJSONPath("message", "Só quem escreveu a mensagem pode mudá-la.")
	as(&bruno).DeleteJSON(path).AssertForbidden()
	as(&bruno).PostJSON(posts, map[string]any{"body": "oi", "parent_id": elsewhere.ID}).AssertNotFound()

	as(&bruno).PostJSON(posts, map[string]any{"body": "resposta", "parent_id": msg.ID}).AssertCreated()
	as(&bruno).PostJSON(path+"/reactions", thumb).AssertNoContent()
	as(&ana).PatchJSON(path, map[string]any{"body": ""}).AssertUnprocessable()
	as(&ana).PatchJSON(path, edit).AssertNoContent()
	as(&ana).GetJSON(fmt.Sprintf("%s/c/%d", base, conv.ID)).AssertOK().
		AssertJSONPath("messages.0.text", "corrigida").
		AssertJSONPath("messages.0.reactions.0.emoji", "👍").
		AssertJSONPath("messages.1.parentId", fmt.Sprint(msg.ID))
	as(&bruno).PostJSON(path+"/reactions", thumb).AssertNoContent()
	client.AssertDatabaseEmpty("reactions")

	as(&ana).DeleteJSON(path).AssertNoContent()
	as(&ana).GetJSON(fmt.Sprintf("%s/c/%d", base, conv.ID)).AssertOK().AssertJSONPath("messages", []any{})

	client.Travel(16 * time.Minute)
	as(&ana).DeleteJSON(fmt.Sprintf("%s/messages/%d", base, elsewhere.ID)).AssertForbidden()
}
