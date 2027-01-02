package groups_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"go.laravel.com/broadcasttest"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/events"
	"app/jobs"
	"app/models"
	"app/tests"
)

type team struct {
	client *laraveltest.Client
	ws     *models.Workspace
	owner  models.User
	routes models.Conversation
	fleet  models.Conversation
}

func newTeam(t *testing.T) team {
	client := tests.New(t)
	owner := client.Create(factories.User)
	ws := tests.Workspace(t, client, &owner, "Atlas")
	routes := tests.Channel(t, client, ws, "rotas", false, &owner)
	fleet := tests.Channel(t, client, ws, "avisos-frota", false, &owner)

	return team{client, ws, owner, routes, fleet}
}

func (tm team) create(t *testing.T, name string, profile models.Role, people []int64, channels ...int64) models.Group {
	t.Helper()
	tm.client.ActingAs(&tm.owner).From("/w/atlas/admin/groups/new").PostJSON("/w/atlas/admin/groups", map[string]any{
		"name": name, "profile": profile, "user_ids": people, "channel_ids": channels, "unit": "CD Curitiba",
	}).AssertRedirectContains("/w/atlas/admin/groups/")
	g, err := model.Query[models.Group]().Latest("id").First(tm.client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return g
}

func (tm team) path(g models.Group, rest string) string {
	return fmt.Sprintf("/w/atlas/admin/groups/%d%s", g.ID, rest)
}

func (tm team) inChannel(t *testing.T, user models.User, conv models.Conversation) bool {
	t.Helper()
	in, err := model.Query[models.ConversationMember]().WhereEq("conversation_id", conv.ID).WhereEq("user_id", user.ID).Exists(tm.client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return in
}

func (tm team) assertRole(user models.User, want models.Role) {
	tm.client.ActingAs(&user).Get("/w/atlas/activity").AssertOK().AssertProp("role", string(want))
}

func TestCreatingAGroupPutsItsPeopleInItsChannels(t *testing.T) {
	tm := newTeam(t)
	rafa, _ := tests.Member(t, tm.client, tm.ws, models.RoleMessagesOnly)

	tm.client.ActingAs(&tm.owner).From("/w/atlas/admin/groups/new").PostJSON("/w/atlas/admin/groups", map[string]any{
		"name": "Motoristas Curitiba", "profile": "messages_only", "user_ids": []int64{rafa.ID},
		"channel_ids": []int64{tm.routes.ID}, "own_channel": true,
	}).AssertRedirectContains("/w/atlas/admin/groups/")

	g, err := model.Query[models.Group]().First(tm.client.Context())
	if err != nil || g.Handle != "motoristas-curitiba" {
		t.Fatalf("group = %+v (%v), want handle motoristas-curitiba", g, err)
	}
	own, err := model.Query[models.Conversation]().WhereEq("name", "motoristas-curitiba").First(tm.client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !tm.inChannel(t, rafa, tm.routes) || !tm.inChannel(t, rafa, own) || tm.inChannel(t, rafa, tm.fleet) {
		t.Error("rafa should be in #rotas and #motoristas-curitiba only")
	}
	tm.client.AssertDatabaseHas("audit_log", db.Values{"action": "group.created", "target_id": g.ID})
	tm.client.AssertDatabaseHas("messages", db.Values{
		"user_id": tm.owner.ID, "body": "Você entrou no grupo Motoristas Curitiba. Use @motoristas-curitiba para falar com todo o grupo.",
	})
	tm.client.ActingAs(&tm.owner).Get(tm.path(g, "")).AssertOK().
		AssertProp("group.handle", "motoristas-curitiba").
		AssertProp("group.members", []any{fmt.Sprint(rafa.ID)})
}

func TestAHandleIsUniqueInTheWorkspace(t *testing.T) {
	tm := newTeam(t)
	rafa, _ := tests.Member(t, tm.client, tm.ws, models.RoleMember)
	tm.create(t, "Motoristas", models.RoleMessagesOnly, []int64{rafa.ID})

	tm.client.ActingAs(&tm.owner).PostJSON("/w/atlas/admin/groups", map[string]any{
		"name": "Motoristas", "profile": "messages_only", "user_ids": []int64{rafa.ID},
	}).AssertInvalidMessage("handle", "Já existe um grupo com esse identificador.")
}

func TestTheBroadestProfileWinsAndLeavingAGroupDropsIt(t *testing.T) {
	tm := newTeam(t)
	rafa, _ := tests.Member(t, tm.client, tm.ws, models.RoleMessagesOnly)
	tm.create(t, "Motoristas", models.RoleMessagesOnly, []int64{rafa.ID}, tm.routes.ID)
	office := tm.create(t, "Escritório", models.RoleMember, []int64{rafa.ID}, tm.routes.ID, tm.fleet.ID)

	tm.assertRole(rafa, models.RoleMember)

	tm.client.ActingAs(&tm.owner).From(tm.path(office, "")).
		DeleteJSON(tm.path(office, "/members"), map[string]any{"user_ids": []int64{rafa.ID}}).AssertOK()

	tm.assertRole(rafa, models.RoleMessagesOnly)
	if !tm.inChannel(t, rafa, tm.routes) || tm.inChannel(t, rafa, tm.fleet) {
		t.Error("rafa should keep #rotas and lose #avisos-frota")
	}
	tm.client.ActingAs(&rafa).PostJSON(fmt.Sprintf("/w/atlas/c/%d/members", tm.fleet.ID), nil).AssertForbidden()
}

func TestAnIndividualAdminIsNeverDemotedByAGroup(t *testing.T) {
	tm := newTeam(t)
	ana, _ := tests.Member(t, tm.client, tm.ws, models.RoleAdmin)
	tm.create(t, "Motoristas", models.RoleMessagesOnly, []int64{ana.ID})

	tm.assertRole(ana, models.RoleAdmin)
}

func TestTheHistoryTellsWhoAdministersThroughAGroup(t *testing.T) {
	tm := newTeam(t)
	ana, anaMember := tests.Member(t, tm.client, tm.ws, models.RoleMember)
	rafa, rafaMember := tests.Member(t, tm.client, tm.ws, models.RoleMember)
	lead := tm.create(t, "Chefia", models.RoleAdmin, []int64{ana.ID})
	drivers := tm.create(t, "Motoristas", models.RoleMember, []int64{rafa.ID})
	as := tm.client.ActingAs(&tm.owner).From(tm.path(lead, ""))
	logged := func(action string, member models.WorkspaceMember) int {
		n, err := db.Table("audit_log").WhereEq("action", action).WhereEq("target_id", member.ID).Count(tm.client.Context())
		if err != nil {
			t.Fatal(err)
		}

		return n
	}

	for range 2 {
		as.PostJSON(tm.path(lead, "/members"), map[string]any{"user_ids": []int64{ana.ID, rafa.ID}}).AssertOK()
	}
	as.PostJSON(tm.path(lead, "/moves"), map[string]any{"user_ids": []int64{rafa.ID}, "to": drivers.ID}).AssertOK()
	as.DeleteJSON(tm.path(lead, "/members"), map[string]any{"user_ids": []int64{ana.ID}}).AssertOK()

	for _, member := range []models.WorkspaceMember{anaMember, rafaMember} {
		if in, out := logged("admin_group.joined", member), logged("admin_group.left", member); in != 1 || out != 1 {
			t.Errorf("logged %d joins and %d leaves, want 1 of each", in, out)
		}
	}
	root := tm.client.Create(factories.User)
	tm.client.Command("superadmin " + root.Email).AssertSuccessful()
	if err := model.Refresh(tm.client.Context(), &root); err != nil {
		t.Fatal(err)
	}
	tm.client.ActingAs(&root).Get("/superadmin/history?action=admin_group.joined").
		AssertProp("lines.data.1.description", fmt.Sprintf("Tornou %s administrador pelo grupo @chefia", ana.Name))
}

func TestMovingPeopleBetweenGroups(t *testing.T) {
	tm := newTeam(t)
	rafa, _ := tests.Member(t, tm.client, tm.ws, models.RoleMessagesOnly)
	both := tests.Channel(t, tm.client, tm.ws, "todos-os-turnos", false, &tm.owner)
	from := tm.create(t, "Turno A", models.RoleMessagesOnly, []int64{rafa.ID}, tm.routes.ID, both.ID)
	to := tm.create(t, "Turno B", models.RoleMessagesOnly, []int64{tm.owner.ID}, tm.fleet.ID, both.ID)

	tm.client.ActingAs(&tm.owner).From(tm.path(from, "")).
		PostJSON(tm.path(from, "/moves"), map[string]any{"user_ids": []int64{rafa.ID}, "to": to.ID}).AssertOK()

	tm.client.AssertDatabaseMissing("group_members", db.Values{"group_id": from.ID, "user_id": rafa.ID})
	tm.client.AssertDatabaseHas("group_members", db.Values{"group_id": to.ID, "user_id": rafa.ID})
	if tm.inChannel(t, rafa, tm.routes) || !tm.inChannel(t, rafa, tm.fleet) {
		t.Error("rafa should have moved from #rotas to #avisos-frota")
	}
	if !tm.inChannel(t, rafa, both) {
		t.Error("the new group should keep rafa in #todos-os-turnos")
	}
}

func TestRemovingWithANoticeSendsEachPersonADM(t *testing.T) {
	tm := newTeam(t)
	rafa, _ := tests.Member(t, tm.client, tm.ws, models.RoleMessagesOnly)
	edu, _ := tests.Member(t, tm.client, tm.ws, models.RoleMessagesOnly)
	g := tm.create(t, "Motoristas", models.RoleMessagesOnly, []int64{rafa.ID, edu.ID})

	tm.client.ActingAs(&tm.owner).From(tm.path(g, "")).
		DeleteJSON(tm.path(g, "/members"), map[string]any{"user_ids": []int64{rafa.ID}, "notify": true}).AssertOK()

	tm.client.AssertDatabaseHas("messages", db.Values{"user_id": tm.owner.ID, "body": "Você saiu do grupo Motoristas."})
	tm.client.AssertDatabaseMissing("messages", db.Values{"body": "Você saiu do grupo Motoristas.", "conversation_id": dmWith(t, tm, edu)})
	tm.client.AssertDatabaseHas("group_members", db.Values{"group_id": g.ID, "user_id": edu.ID})
}

func TestABulkMessageGoesAsADMToEachSelectedMember(t *testing.T) {
	tm := newTeam(t)
	rafa, _ := tests.Member(t, tm.client, tm.ws, models.RoleMessagesOnly)
	edu, _ := tests.Member(t, tm.client, tm.ws, models.RoleMessagesOnly)
	outsider, _ := tests.Member(t, tm.client, tm.ws, models.RoleMember)
	g := tm.create(t, "Motoristas", models.RoleMessagesOnly, []int64{rafa.ID, edu.ID})

	// The second is a double click or a retry of the same dialog.
	for range 2 {
		tm.client.ActingAs(&tm.owner).From(tm.path(g, "")).PostJSON(tm.path(g, "/messages"), map[string]any{
			"user_ids": []int64{rafa.ID, edu.ID, outsider.ID}, "body": "Chuva forte na BR-277, reduzam a velocidade.", "key": "k1",
		}).AssertOK()
	}

	dms, err := model.Query[models.Message]().WhereEq("body", "Chuva forte na BR-277, reduzam a velocidade.").Get(tm.client.Context())
	if err != nil || len(dms) != 2 || dms[0].ConversationID == dms[1].ConversationID {
		t.Fatalf("want 2 messages in 2 DMs, got %v (%v)", dms, err)
	}
	for _, m := range dms {
		members, _ := db.Table("conversation_members").WhereEq("conversation_id", m.ConversationID).Pluck[int64](tm.client.Context(), "user_id")
		if slices.Contains(members, outsider.ID) {
			t.Error("someone outside the group got the message")
		}
	}
}

func TestDeletingAGroupKeepsItsPeopleWithoutItsProfile(t *testing.T) {
	tm := newTeam(t)
	rafa, _ := tests.Member(t, tm.client, tm.ws, models.RoleMessagesOnly)
	g := tm.create(t, "Escritório", models.RoleMember, []int64{rafa.ID}, tm.routes.ID)

	tm.client.ActingAs(&tm.owner).Delete(tm.path(g, "")).AssertOK()

	tm.client.AssertDatabaseMissing("groups", db.Values{"id": g.ID})
	tm.client.AssertDatabaseHas("audit_log", db.Values{"action": "group.deleted", "target_id": g.ID})
	if !tm.inChannel(t, rafa, tm.routes) {
		t.Error("rafa should stay in #rotas")
	}
	tm.assertRole(rafa, models.RoleMessagesOnly)
	tm.client.ActingAs(&tm.owner).Get("/w/atlas/admin/groups").
		AssertProp("ungrouped.total", 1).AssertProp("ungrouped.data.0.user_id", rafa.ID)
}

func TestMentioningAGroupNotifiesItsCurrentMembers(t *testing.T) {
	tm := newTeam(t)
	rafa, _ := tests.Member(t, tm.client, tm.ws, models.RoleMessagesOnly)
	edu, _ := tests.Member(t, tm.client, tm.ws, models.RoleMessagesOnly)
	g := tm.create(t, "Motoristas", models.RoleMessagesOnly, []int64{rafa.ID, edu.ID}, tm.routes.ID)
	tm.client.ActingAs(&tm.owner).From(tm.path(g, "")).
		DeleteJSON(tm.path(g, "/members"), map[string]any{"user_ids": []int64{edu.ID}}).AssertOK()
	if err := model.Create(tm.client.Context(), &models.ConversationMember{ConversationID: tm.routes.ID, UserID: edu.ID}); err != nil {
		t.Fatal(err)
	}
	broadcasts := broadcasttest.New(tm.client)
	convPath := fmt.Sprintf("/w/atlas/c/%d", tm.routes.ID)

	tm.client.ActingAs(&tm.owner).From(convPath).PostJSON(convPath+"/messages", map[string]any{"body": "@motoristas atenção à rota 12"}).AssertOK()

	tm.client.AssertDatabaseHas("message_mentions", db.Values{"kind": "group", "group_id": g.ID})
	broadcasts.AssertBroadcasted(func(e events.InboxChanged, _ broadcasttest.Broadcast) bool {
		return slices.Equal(e.Mentioned, []string{fmt.Sprint(rafa.ID)})
	})
}

func TestGroupsDontReachAnotherWorkspace(t *testing.T) {
	tm := newTeam(t)
	rafa, _ := tests.Member(t, tm.client, tm.ws, models.RoleMessagesOnly)
	mine := tm.create(t, "Motoristas", models.RoleMessagesOnly, []int64{rafa.ID})
	bruno := tm.client.Create(factories.User)
	feira := tests.Workspace(t, tm.client, &bruno, "Feira")
	stranger, _ := tests.Member(t, tm.client, feira, models.RoleMember)
	as := tm.client.ActingAs(&bruno)
	other := fmt.Sprintf("/w/feira/admin/groups/%d", mine.ID)
	pick := map[string]any{"user_ids": []int64{rafa.ID}}

	as.Get(other).AssertNotFound()
	as.Delete(other).AssertNotFound()
	as.PostJSON(other+"/members", pick).AssertNotFound()
	as.DeleteJSON(other+"/members", pick).AssertNotFound()
	as.PostJSON(other+"/moves", map[string]any{"user_ids": []int64{rafa.ID}, "to": mine.ID}).AssertNotFound()
	as.PostJSON(other+"/messages", map[string]any{"user_ids": []int64{rafa.ID}, "body": "oi", "key": "k1"}).AssertNotFound()
	tm.client.ActingAs(&tm.owner).PostJSON(tm.path(mine, "/members"), map[string]any{"user_ids": []int64{stranger.ID}}).AssertNotFound()

	tm.client.AssertDatabaseHas("groups", db.Values{"id": mine.ID})
	tm.client.AssertDatabaseCount("group_members", 1)
	tm.client.AssertDatabaseMissing("messages", db.Values{"body": "oi"})
}

func TestOnlyAdminsManageGroups(t *testing.T) {
	tm := newTeam(t)
	carla, _ := tests.Member(t, tm.client, tm.ws, models.RoleMember)
	g := tm.create(t, "Motoristas", models.RoleMessagesOnly, []int64{carla.ID})

	tm.client.ActingAs(&carla).PostJSON("/w/atlas/admin/groups", map[string]any{
		"name": "Nosso", "profile": "admin", "user_ids": []int64{carla.ID},
	}).AssertForbidden()
	tm.client.ActingAs(&carla).Delete(tm.path(g, "")).AssertForbidden()
	tm.client.AssertDatabaseCount("groups", 1)
}

func dmWith(t *testing.T, tm team, user models.User) int64 {
	t.Helper()
	ids, err := db.Table("conversation_members AS a").Join("conversation_members AS b", "b.conversation_id", "=", "a.conversation_id").
		Join("conversations", "conversations.id", "=", "a.conversation_id").WhereEq("conversations.kind", models.KindDM).
		WhereEq("a.user_id", tm.owner.ID).WhereEq("b.user_id", user.ID).Pluck[int64](tm.client.Context(), "a.conversation_id")
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) == 0 {
		return 0
	}

	return ids[0]
}

func TestADirectMessageSkipsWhoLeftAndIsSentOnceOnRetry(t *testing.T) {
	tm := newTeam(t)
	rafa, _ := tests.Member(t, tm.client, tm.ws, models.RoleMessagesOnly)
	gone, membership := tests.Member(t, tm.client, tm.ws, models.RoleMessagesOnly)
	ctx := tm.client.Context()
	if _, err := db.Table("workspace_members").WhereEq("id", membership.ID).Update(ctx, db.Values{"removed_at": time.Now()}); err != nil {
		t.Fatal(err)
	}
	job := func(user models.User) jobs.DirectMessage {
		return jobs.DirectMessage{WorkspaceID: tm.ws.ID, SenderID: tm.owner.ID, UserID: user.ID, Body: "Escala nova no mural.", Key: "k1"}
	}

	if err := job(gone).Handle(ctx); err != nil {
		t.Fatalf("someone who left should be skipped, got %v", err)
	}
	for range 2 {
		if err := job(rafa).Handle(ctx); err != nil {
			t.Fatal(err)
		}
	}

	tm.client.AssertDatabaseCount("messages", 1)
	tm.client.AssertDatabaseHas("messages", db.Values{"conversation_id": dmWith(t, tm, rafa), "body": "Escala nova no mural."})
}
