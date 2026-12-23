package security_test

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/models"
	"app/services/identity"
	"app/tests"
)

type issued struct {
	Token     string   `json:"token"`
	Device    string   `json:"device"`
	Challenge string   `json:"challenge"`
	Methods   []string `json:"methods"`
}

func apiLogin(client *laraveltest.Client, user *models.User, device string) issued {
	return client.PostJSON("/api/v1/tokens", map[string]any{
		"email": user.Email, "password": "password", "name": "Celular", "device": device,
	}).AssertSuccessful().JSON[issued]()
}

func answer(client *laraveltest.Client, challenge, code string) map[string]any {
	return map[string]any{"challenge": challenge, "code": code}
}

func TestAnAppLogsInWithTheCodeAndThenOnlyWithThePassword(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	owner := client.Create(factories.User)
	ws := tests.Workspace(t, client, &owner, "Atlas")
	user, _ := tests.Member(t, client, ws, models.RoleMember)

	first := apiLogin(client, &user, "")
	if first.Token != "" || first.Challenge == "" {
		t.Fatalf("the password alone answered %+v", first)
	}
	client.PutJSON("/api/v1/challenges", answer(client, first.Challenge, "000000")).AssertUnprocessable()
	client.PutJSON("/api/v1/challenges", answer(client, "inventado", tests.LastCode(t, emails))).AssertUnprocessable()
	done := client.PutJSON("/api/v1/challenges", answer(client, first.Challenge, tests.LastCode(t, emails))).AssertCreated().JSON[issued]()

	client.WithToken(done.Token).GetJSON("/api/v1/workspaces").AssertOK().AssertJSONPath("workspaces.0.slug", ws.Slug)
	client.AssertDatabaseMissing("api_tokens", map[string]any{"token_hash": done.Token})

	if again := apiLogin(client, &user, done.Device); again.Token == "" {
		t.Error("a trusted device was asked for a code again")
	}
	if other := apiLogin(client, &user, "outro-aparelho"); other.Token != "" {
		t.Error("another device skipped the code")
	}
}

func TestAnExpiredChallengeLogsNobodyIn(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)
	challenge := apiLogin(client, &user, "").Challenge

	client.Travel(16*time.Minute).PutJSON("/api/v1/challenges", answer(client, challenge, tests.LastCode(t, emails))).AssertUnprocessable()
	client.AssertDatabaseEmpty("api_tokens")
}

func TestATokenStopsWorkingOnLogoutAndWhenSessionsEnd(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	token := func() string {
		t.Helper()
		current := client.Find[models.User](user.ID)
		raw, err := identity.IssueToken(client.Context(), &current, "Celular")
		if err != nil {
			t.Fatal(err)
		}

		return raw
	}

	left, kept := token(), token()
	client.WithToken(left).DeleteJSON("/api/v1/tokens/current").AssertNoContent()
	client.WithToken(left).GetJSON("/api/v1/workspaces").AssertUnauthorized()
	client.WithToken(kept).GetJSON("/api/v1/workspaces").AssertOK()

	if _, err := identity.InvalidateSessions(client.Context(), user.ID); err != nil {
		t.Fatal(err)
	}
	client.WithToken(kept).GetJSON("/api/v1/workspaces").AssertUnauthorized()
}

func TestTheAPIKeepsTheBrowsersLockoutAndRefusesSuperadmins(t *testing.T) {
	client := tests.New(t)
	mailtest.New(client)
	user := client.Create(factories.User)
	for range 5 {
		client.PostJSON("/api/v1/tokens", map[string]any{"email": user.Email, "password": "errada-errada", "name": "Celular"}).AssertUnprocessable()
	}
	client.PostJSON("/api/v1/tokens", map[string]any{"email": user.Email, "password": "password", "name": "Celular"}).AssertUnprocessable()

	admin := client.Create(factories.User, func(u *models.User) { u.Superadmin = true })
	client.PostJSON("/api/v1/tokens", map[string]any{"email": admin.Email, "password": "password", "name": "Celular"}).AssertUnprocessable()
	raw, err := identity.IssueToken(client.Context(), &admin, "Celular")
	if err != nil {
		t.Fatal(err)
	}
	client.WithToken(raw).GetJSON("/api/v1/workspaces").AssertUnauthorized()
}

func TestTheAPIShowsOnlyWhatTheUserMaySee(t *testing.T) {
	client := tests.New(t, withReverb)
	ana := client.Create(factories.User)
	ws := tests.Workspace(t, client, &ana, "Atlas")
	carla, _ := tests.Member(t, client, ws, models.RoleMember)
	bruno := client.Create(factories.User)
	private := tests.Channel(t, client, ws, "diretoria", true, &ana)
	as := func(user *models.User) *laraveltest.Client {
		raw, err := identity.IssueToken(client.Context(), user, "Celular")
		if err != nil {
			t.Fatal(err)
		}

		return client.WithToken(raw)
	}
	base := "/api/v1/w/" + ws.Slug
	conv := fmt.Sprintf("%s/c/%d", base, private.ID)
	message := map[string]any{"body": "Reunião às 9h", "client_id": "abc"}

	sent := as(&ana).PostJSON(conv+"/messages", message).AssertCreated().JSON[map[string]string]()
	repeated := as(&ana).PostJSON(conv+"/messages", message).AssertCreated().JSON[map[string]string]()
	if sent["id"] != repeated["id"] {
		t.Error("a repeated send made a second message")
	}
	as(&ana).GetJSON(conv).AssertOK().AssertJSONPath("messages.0.text", "Reunião às 9h")
	as(&ana).PostJSON(conv+"/read", nil).AssertNoContent()

	for _, path := range []string{"/messages", "/read"} {
		if res := as(&carla).PostJSON(conv+path, message); res.Status != http.StatusNotFound && res.Status != http.StatusForbidden {
			t.Errorf("someone outside the private channel got %d on %s", res.Status, path)
		}
	}
	if res := as(&carla).GetJSON(conv); res.Status != http.StatusNotFound && res.Status != http.StatusForbidden {
		t.Errorf("someone outside the private channel read it: %d", res.Status)
	}
	as(&bruno).GetJSON(base).AssertNotFound()

	subscription := map[string]any{"socket_id": "1234.5678", "channel_name": fmt.Sprintf("private-conversations.%d", private.ID)}
	as(&ana).PostJSON("/api/v1/broadcasting/auth", subscription).AssertOK()
	as(&carla).PostJSON("/api/v1/broadcasting/auth", subscription).AssertForbidden()
}
