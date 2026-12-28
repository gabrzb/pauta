package search_test

import (
	"fmt"
	"net/url"
	"slices"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/services/search"
	"app/tests"
)

type office struct {
	client *laraveltest.Client
	ws     *models.Workspace
	ana    models.User
	carla  models.User
	routes models.Conversation
	board  models.Conversation
}

func newOffice(t *testing.T) office {
	client := tests.New(t)
	ana := client.Create(factories.User)
	ws := tests.Workspace(t, client, &ana, "Atlas")
	carla, _ := tests.Member(t, client, ws, models.RoleMember)
	routes := tests.Channel(t, client, ws, "rotas", false, &ana, &carla)
	board := tests.Channel(t, client, ws, "diretoria", true, &ana)

	return office{client, ws, ana, carla, routes, board}
}

func (o office) say(t *testing.T, conv models.Conversation, user *models.User, body string) models.Message {
	t.Helper()
	msg := models.Message{ConversationID: conv.ID, UserID: user.ID, Body: body}
	if err := model.Create(o.client.Context(), &msg); err != nil {
		t.Fatal(err)
	}

	return msg
}

func (o office) search(t *testing.T, user *models.User, params url.Values) search.Results {
	t.Helper()
	return o.client.ActingAs(user).Get("/w/atlas/search?" + params.Encode()).AssertOK().JSON[search.Results]()
}

func texts(r search.Results) []string {
	out := []string{}
	for _, m := range r.Messages {
		out = append(out, m.Text)
	}

	return out
}

func TestMessagesAreFoundInPortugueseWithinWhatTheActorReads(t *testing.T) {
	o := newOffice(t)
	o.say(t, o.routes, &o.ana, "As entregas de amanhã saem às 6h")
	o.say(t, o.board, &o.ana, "Entrega do balanço trimestral")
	bruno := o.client.Create(factories.User)
	feira := tests.Workspace(t, o.client, &bruno, "Feira")
	sales := tests.Channel(t, o.client, feira, "vendas", false, &bruno)
	o.say(t, sales, &bruno, "entrega da feira")

	if got := texts(o.search(t, &o.carla, url.Values{"q": {"entrega"}})); len(got) != 1 || got[0] != "As entregas de amanhã saem às 6h" {
		t.Errorf("Carla found %q, want only the #rotas message", got)
	}
	if got := texts(o.search(t, &o.ana, url.Values{"q": {"entrega"}})); len(got) != 2 {
		t.Errorf("Ana found %q, want #rotas and #diretoria", got)
	}
}

func TestMessagesAreFoundInEveryLanguage(t *testing.T) {
	o := newOffice(t)
	for body, term := range map[string]string{
		"As entregas saem às 6h":            "entrega",
		"She was running the deliveries":    "delivery",
		"Los camiones llegaron al depósito": "camión",
	} {
		o.say(t, o.routes, &o.ana, body)
		if got := texts(o.search(t, &o.carla, url.Values{"q": {term}})); len(got) != 1 || got[0] != body {
			t.Errorf("%q found %q, want %q", term, got, body)
		}
	}
}

func TestExcludedTermsLeaveMessagesOutInEveryLanguage(t *testing.T) {
	o := newOffice(t)
	const (
		late     = "As entregas atrasaram hoje"
		leaving  = "As entregas saem às 6h"
		arrived  = "As entregas chegaram"
		delayed  = "The deliveries were delayed"
		tomorrow = "The deliveries arrive tomorrow"
		monday   = "Reunião na segunda-feira"
		tuesday  = "Reunião na terça-feira"
	)
	for _, body := range []string{late, leaving, arrived, delayed, tomorrow, monday, tuesday} {
		o.say(t, o.routes, &o.ana, body)
	}

	for _, c := range []struct {
		term string
		want []string
	}{
		{`entrega -atrasou`, []string{leaving, arrived}},
		{`delivery -delay`, []string{tomorrow}},
		{`entrega -atrasou -chegou`, []string{leaving}},
		{`entrega -"saem às"`, []string{late, arrived}},
		{`entrega (-atrasou)`, []string{leaving, arrived}},
		{`entrega <-atrasou`, []string{leaving, arrived}},
		{`-entrega -delivery`, []string{monday, tuesday}},
		{`segunda-feira`, []string{monday}},
		{`reunião -segunda-feira`, []string{tuesday}},
		{`"entregas -atrasaram"`, []string{late}},
		{`entrega - atrasou`, []string{late}},
		{`atrasou or chegou`, []string{late, arrived}},
		{`chegou or -atrasou`, []string{arrived}},
		{`-atrasou or chegou`, []string{arrived}},
		{`saem or -atrasou or chegou`, []string{leaving, arrived}},
		{`-`, []string{}},
		{`-"..."`, []string{}},
	} {
		got := texts(o.search(t, &o.carla, url.Values{"q": {c.term}, "type": {"messages"}}))
		slices.Sort(got)
		slices.Sort(c.want)
		if !slices.Equal(got, c.want) {
			t.Errorf("%s found %q, want %q", c.term, got, c.want)
		}
	}
}

func TestExcludedTermsLeaveDirectMessagesOut(t *testing.T) {
	o := newOffice(t)
	dm := tests.Channel(t, o.client, o.ws, "", true, &o.ana, &o.carla)
	if err := model.Update(o.client.Context(), &dm, db.Values{"kind": models.KindDM}); err != nil {
		t.Fatal(err)
	}
	o.say(t, dm, &o.ana, "As entregas saem às 6h")
	o.say(t, dm, &o.ana, "As entregas atrasaram hoje")

	for term, want := range map[string]string{
		"entrega":          "As entregas atrasaram hoje",
		"entrega -atrasou": "As entregas saem às 6h",
		"-atrasou":         "As entregas saem às 6h",
	} {
		got := o.client.ActingAs(&o.carla).GetJSON("/w/atlas/dms/search?" + url.Values{"q": {term}}.Encode()).AssertOK().JSON[[]search.DMMatch]()
		if len(got) != 1 || got[0].Text != want {
			t.Errorf("%s found %+v, want %q", term, got, want)
		}
	}
}

func TestEditingAMessageUpdatesWhatTheSearchFinds(t *testing.T) {
	o := newOffice(t)
	msg := o.say(t, o.routes, &o.ana, "As entregas saem às 6h")
	o.client.ActingAs(&o.ana).PatchJSON(fmt.Sprintf("/w/atlas/messages/%d", msg.ID), map[string]any{"body": "Os motoristas saem às 6h"}).AssertSuccessful()

	if got := texts(o.search(t, &o.carla, url.Values{"q": {"entrega"}})); len(got) != 0 {
		t.Errorf("the old text still finds %q", got)
	}
	if got := texts(o.search(t, &o.carla, url.Values{"q": {"motorista"}})); len(got) != 1 {
		t.Errorf("the new text found %q, want the edited message", got)
	}
}

func TestTheFiltersNarrowMessages(t *testing.T) {
	o := newOffice(t)
	general := tests.Channel(t, o.client, o.ws, "avisos", false, &o.ana, &o.carla)
	o.say(t, o.routes, &o.ana, "rota nova da Ana")
	o.say(t, o.routes, &o.carla, "rota nova da Carla")
	o.say(t, general, &o.ana, "rota nova em avisos")
	o.client.Travel(10 * 24 * time.Hour)
	o.say(t, o.routes, &o.ana, "rota recente")

	cases := []struct {
		params url.Values
		want   int
	}{
		{url.Values{"q": {"rota"}}, 4},
		{url.Values{"q": {"rota"}, "from": {fmt.Sprint(o.carla.ID)}}, 1},
		{url.Values{"q": {"rota"}, "in": {fmt.Sprint(general.ID)}}, 1},
		{url.Values{"q": {"rota"}, "since": {"7d"}}, 1},
		{url.Values{"q": {"rota"}, "since": {"30d"}}, 4},
		{url.Values{"q": {"rota"}, "type": {"people"}}, 0},
		{url.Values{"from": {fmt.Sprint(o.ana.ID)}}, 3},
	}
	for _, c := range cases {
		if got := texts(o.search(t, &o.carla, c.params)); len(got) != c.want {
			t.Errorf("%s found %q, want %d", c.params.Encode(), got, c.want)
		}
	}
}

func TestFilesChannelsAndPeopleAreFound(t *testing.T) {
	o := newOffice(t)
	msg := o.say(t, o.routes, &o.ana, "segue a escala")
	secret := o.say(t, o.board, &o.ana, "segue o balanço")
	for _, a := range []models.Attachment{
		{WorkspaceID: o.ws.ID, MessageID: &msg.ID, ConversationID: o.routes.ID, UploaderID: o.ana.ID, DiskPath: "x/escala_março.pdf", Name: "escala_março.pdf", Size: 10, Mime: "application/pdf", Status: models.AttachmentReady},
		{WorkspaceID: o.ws.ID, MessageID: &secret.ID, ConversationID: o.board.ID, UploaderID: o.ana.ID, DiskPath: "x/escala_diretoria.pdf", Name: "escala_diretoria.pdf", Size: 10, Mime: "application/pdf", Status: models.AttachmentReady},
	} {
		if err := model.Create(o.client.Context(), &a); err != nil {
			t.Fatal(err)
		}
	}
	tests.Channel(t, o.client, o.ws, "rotas-sul", false, &o.ana)

	r := o.search(t, &o.carla, url.Values{"q": {"escala"}})
	if len(r.Files) != 1 || r.Files[0].Name != "escala_março.pdf" {
		t.Errorf("files = %+v, want only the #rotas one", r.Files)
	}
	if r := o.search(t, &o.carla, url.Values{"q": {"s_a"}}); len(r.Files) != 0 {
		t.Errorf("s_a found %+v", r.Files)
	}

	r = o.search(t, &o.carla, url.Values{"q": {"rota"}})
	if len(r.Channels) != 2 {
		t.Errorf("channels = %+v, want #rotas and the public #rotas-sul", r.Channels)
	}
	if r := o.search(t, &o.carla, url.Values{"q": {"diretoria"}}); len(r.Channels) != 0 {
		t.Errorf("Carla found the private channel: %+v", r.Channels)
	}

	if r := o.search(t, &o.carla, url.Values{"q": {o.ana.Name}}); len(r.People) != 1 {
		t.Errorf("people = %+v, want Ana", r.People)
	}
}

func TestGuestsAndPeopleWithoutTheDirectorySeeLess(t *testing.T) {
	o := newOffice(t)
	guest, _ := tests.Member(t, o.client, o.ws, models.RoleGuest)
	stranger, _ := tests.Member(t, o.client, o.ws, models.RoleMember)
	tests.Channel(t, o.client, o.ws, "projetos", false, &o.ana)
	if err := model.Create(o.client.Context(), &models.ConversationMember{ConversationID: o.routes.ID, UserID: guest.ID, JoinedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Table("role_permissions").WhereEq("workspace_id", o.ws.ID).WhereEq("role", models.RoleGuest).
		WhereEq("permission", models.PermDirectory).Update(o.client.Context(), db.Values{"allowed": false}); err != nil {
		t.Fatal(err)
	}

	r := o.search(t, &guest, url.Values{"q": {"o"}})
	for _, c := range r.Channels {
		if c.Name != "rotas" {
			t.Errorf("the guest found #%s", c.Name)
		}
	}
	for _, p := range r.People {
		if p.Name == stranger.Name {
			t.Errorf("the guest, without the directory, found %s", p.Name)
		}
	}
}

func TestOddFiltersAreHarmless(t *testing.T) {
	o := newOffice(t)
	o.say(t, o.routes, &o.ana, "nada demais")

	for _, params := range []url.Values{
		{"q": {"'; drop table messages; --"}},
		{"q": {`"aberto`}, "type": {"messages"}},
		{"q": {"x"}, "in": {"1 or 1=1"}, "from": {"abc"}, "since": {"ontem'"}, "type": {"tudo; --"}},
		{"q": {"100%"}},
	} {
		o.search(t, &o.carla, params)
	}
	o.client.AssertDatabaseHas("messages", db.Values{"body": "nada demais"})
}

func TestSearchIsOnlyForTheWorkspacesMembers(t *testing.T) {
	o := newOffice(t)
	outsider := o.client.Create(factories.User)
	o.client.ActingAs(&outsider).Get("/w/atlas/search?q=rota").AssertNotFound()
}

func TestTodayStartsAtThePersonsMidnight(t *testing.T) {
	o := newOffice(t)
	prefs := models.DefaultPreferences
	prefs.Timezone = "Asia/Tokyo"
	if err := model.Update(o.client.Context(), &o.carla, db.Values{"preferences": db.NewJSON(prefs)}); err != nil {
		t.Fatal(err)
	}
	o.client.TravelTo(time.Date(2027, 1, 10, 14, 0, 0, 0, time.UTC))
	o.say(t, o.routes, &o.ana, "rota de ontem às 23h")
	o.client.TravelTo(time.Date(2027, 1, 10, 23, 0, 0, 0, time.UTC))

	if got := texts(o.search(t, &o.carla, url.Values{"q": {"rota"}, "since": {"today"}})); len(got) != 0 {
		t.Errorf("found %q, sent the day before in Tokyo", got)
	}
}
