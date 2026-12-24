package notifications_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/mails"
	"app/models"
	"app/services/notifications"
	"app/tests"
)

type room struct {
	client       *laraveltest.Client
	emails       *mailtest.Fake
	ws           *models.Workspace
	owner, carla models.User
	conv         models.Conversation
}

func newRoom(t *testing.T) room {
	client := tests.New(t)
	emails := mailtest.New(client)
	owner := client.Create(factories.User)
	ws := tests.Workspace(t, client, &owner, "Atlas")
	carla, _ := tests.Member(t, client, ws, models.RoleMember)
	conv := tests.Channel(t, client, ws, "produto", false, &owner, &carla)

	return room{client, emails, ws, owner, carla, conv}
}

func (r room) mention(conv models.Conversation, body string) {
	path := fmt.Sprintf("/w/atlas/c/%d", conv.ID)
	r.client.ActingAs(&r.owner).From(path).PostJSON(path+"/messages", map[string]any{"body": "@" + r.carla.Name + " " + body}).AssertOK()
}

func (r room) wantDigest(from, to string) {
	prefs := models.DefaultPreferences
	prefs.Email, prefs.QuietFrom, prefs.QuietTo, prefs.Timezone = true, from, to, "UTC"
	r.client.ActingAs(&r.carla).From("/w/atlas/preferences").PutJSON("/w/atlas/preferences", prefs).AssertRedirect("/w/atlas/preferences")
}

func (r room) digest(t *testing.T) []mails.Digest {
	t.Helper()
	if err := (notifications.SendDigests{}).Handle(r.client.Context()); err != nil {
		t.Fatal(err)
	}
	var list []mails.Digest
	for _, m := range r.emails.Queued[mails.Digest]() {
		list = append(list, m.Mailable)
	}

	return list
}

func TestPreferencesAreSavedAndPaintedBeforeTheScripts(t *testing.T) {
	r := newRoom(t)
	r.client.ActingAs(&r.carla).Get("/w/atlas/preferences").AssertOK().
		AssertProp("prefs.theme", "sistema").AssertSee(`data-theme="sistema"`)

	prefs := models.DefaultPreferences
	prefs.Theme, prefs.Density, prefs.EnterSends = "escuro", "confortavel", false
	r.client.ActingAs(&r.carla).From("/w/atlas/preferences").PutJSON("/w/atlas/preferences", prefs).AssertRedirect("/w/atlas/preferences")

	r.client.AssertDatabaseHas("users", db.Values{"id": r.carla.ID, "preferences->theme": "escuro"})
	carla, err := model.Find[models.User](r.client.Context(), r.carla.ID)
	if err != nil {
		t.Fatal(err)
	}
	r.client.ActingAs(&carla).Get("/w/atlas").AssertOK().
		AssertProp("prefs.theme", "escuro").AssertProp("prefs.enterSends", false).
		AssertSee(`data-theme="escuro"`).AssertSee(`data-density="confortavel"`)
	r.client.ActingAs(&r.owner).Get("/w/atlas").AssertProp("prefs.theme", "sistema")
}

func TestPreferencesRejectWhatThePageNeverSends(t *testing.T) {
	r := newRoom(t)
	prefs := models.DefaultPreferences
	prefs.Theme, prefs.QuietFrom, prefs.Timezone = "roxo", "25:00", "Lua/Base"
	r.client.ActingAs(&r.carla).From("/w/atlas/preferences").PutJSON("/w/atlas/preferences", prefs).
		AssertInvalid("theme", "quietFrom", "timezone")
	r.client.ActingAs(&r.carla).Get("/w/atlas").AssertProp("prefs.theme", "sistema")
}

func TestTheDigestWaitsAnHourAndNeverRepeats(t *testing.T) {
	r := newRoom(t)
	r.wantDigest("00:00", "00:00")
	r.mention(r.conv, "pode revisar?")

	r.client.Travel(59 * time.Minute)
	if got := r.digest(t); len(got) != 0 {
		t.Fatalf("a mention under an hour old went out: %+v", got)
	}

	r.client.Travel(2 * time.Minute)
	got := r.digest(t)
	if len(got) != 1 || got[0].Total != 1 || got[0].Mentions[0].Where != "#produto" {
		t.Fatalf("want one digest with the mention, got %+v", got)
	}
	r.emails.AssertQueued(func(_ mails.Digest, e mail.QueuedEmail) bool { return e.To[0].Email == r.carla.Email })

	r.client.Travel(time.Hour)
	if got := r.digest(t); len(got) != 1 {
		t.Fatalf("the same mention went out again: %d digests", len(got))
	}
}

func TestTheDigestSkipsWhatWasReadAndWhoDidntAsk(t *testing.T) {
	r := newRoom(t)
	r.mention(r.conv, "sem resumo")
	r.client.Travel(2 * time.Hour)
	if got := r.digest(t); len(got) != 0 {
		t.Fatalf("Carla never asked for the digest, got %+v", got)
	}

	r.wantDigest("00:00", "00:00")
	r.client.ActingAs(&r.carla).Get(fmt.Sprintf("/w/atlas/c/%d", r.conv.ID)).AssertOK()
	if got := r.digest(t); len(got) != 0 {
		t.Fatalf("Carla read the mention, got %+v", got)
	}
}

func TestTheDigestSkipsASuspendedWorkspace(t *testing.T) {
	r := newRoom(t)
	r.wantDigest("00:00", "00:00")
	r.mention(r.conv, "pode revisar?")
	if err := model.Update(r.client.Context(), r.ws, db.Values{"suspended_at": date.Now(r.client.Context())}); err != nil {
		t.Fatal(err)
	}

	r.client.Travel(2 * time.Hour)
	if got := r.digest(t); len(got) != 0 {
		t.Fatalf("a digest went out for a suspended workspace: %+v", got)
	}
}

func TestTheDigestWaitsForTheEndOfTheQuietHours(t *testing.T) {
	r := newRoom(t)
	now := date.Now(r.client.Context()).UTC()
	r.wantDigest(now.Format("15:04"), now.Add(3*time.Hour).Format("15:04"))
	r.mention(r.conv, "de noite")

	r.client.Travel(2 * time.Hour)
	if got := r.digest(t); len(got) != 0 {
		t.Fatalf("a digest went out in the quiet hours: %+v", got)
	}

	r.client.Travel(time.Hour + time.Minute)
	if got := r.digest(t); len(got) != 1 {
		t.Fatalf("want the digest once the quiet hours end, got %d", len(got))
	}
}

func TestTheDigestLeavesOutConversationsSheNoLongerSees(t *testing.T) {
	r := newRoom(t)
	r.wantDigest("00:00", "00:00")
	other := tests.Channel(t, r.client, r.ws, "vendas", true, &r.owner, &r.carla)
	r.mention(other, "segredo de vendas")
	if _, err := db.Table("conversation_members").WhereEq("conversation_id", other.ID).WhereEq("user_id", r.carla.ID).Delete(r.client.Context()); err != nil {
		t.Fatal(err)
	}
	r.mention(r.conv, "ainda vê")

	r.client.Travel(2 * time.Hour)
	got := r.digest(t)
	if len(got) != 1 || got[0].Total != 1 || got[0].Mentions[0].Where != "#produto" {
		t.Fatalf("want only #produto, got %+v", got)
	}

	r.mention(r.conv, "depois de sair")
	if _, err := model.Query[models.WorkspaceMember]().WhereEq("user_id", r.carla.ID).
		Update(r.client.Context(), db.Values{"removed_at": date.Now(r.client.Context())}); err != nil {
		t.Fatal(err)
	}
	r.client.Travel(2 * time.Hour)
	if got := r.digest(t); len(got) != 1 {
		t.Fatalf("a removed member got a digest: %d", len(got))
	}
}

func TestQuietHoursMayCrossMidnight(t *testing.T) {
	night := models.Preferences{QuietFrom: "20:00", QuietTo: "08:00", Timezone: "America/Sao_Paulo"}
	for utc, want := range map[string]bool{"22:59": false, "23:00": true, "03:00": true, "10:59": true, "11:00": false} {
		at, _ := time.Parse("2006-01-02 15:04", "2026-12-14 "+utc)
		if got := night.Quiet(at); got != want {
			t.Errorf("%s UTC (São Paulo -3): quiet = %v, want %v", utc, got, want)
		}
	}
}

func TestTheDigestCountsAsNewWhatTheInboxDoes(t *testing.T) {
	r := newRoom(t)
	r.wantDigest("00:00", "00:00")
	r.mention(r.conv, "marcada como lida")
	seen, err := model.Query[models.Message]().Latest("id").First(r.client.Context())
	if err != nil {
		t.Fatal(err)
	}
	r.client.ActingAs(&r.carla).From("/w/atlas/activity").PostJSON("/w/atlas/mentions/read", map[string]any{"until": seen.ID})
	r.client.Travel(2 * time.Hour)
	if got := r.digest(t); len(got) != 0 {
		t.Fatalf("Carla marked the mention as read, got %+v", got)
	}

	path := fmt.Sprintf("/w/atlas/c/%d", r.conv.ID)
	r.client.ActingAs(&r.owner).From(path).PostJSON(path+"/messages", map[string]any{"body": "@" + r.carla.Name + " na thread", "parent_id": seen.ID}).AssertOK()
	r.client.ActingAs(&r.owner).From(path).PostJSON(path+"/messages", map[string]any{"body": "depois"}).AssertOK()
	r.client.ActingAs(&r.carla).Get(path).AssertOK()
	r.client.Travel(2 * time.Hour)
	if got := r.digest(t); len(got) != 1 || got[0].Total != 1 {
		t.Fatalf("Carla never opened the thread, got %+v", got)
	}
}
