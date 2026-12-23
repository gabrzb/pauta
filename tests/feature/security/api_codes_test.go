package security_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/handlers/codelogins"
	"app/models"
	"app/services/identity"
	"app/services/people"
	"app/tests"
)

type codeAnswer struct {
	issued
	Setup string `json:"setup"`
	Email string `json:"email"`
}

func useCode(client *laraveltest.Client, code string) *webtest.Response {
	return client.PostJSON("/api/v1/codes", map[string]any{"code": code, "name": "Celular"})
}

func createPassword(client *laraveltest.Client, setup, password, repeated string) *webtest.Response {
	return client.PutJSON("/api/v1/codes/password", map[string]any{"setup": setup, "password": password, "password_confirmation": repeated})
}

func TestAnEmployeeLogsInOnTheAppWithTheirCodeAndCreatesAPassword(t *testing.T) {
	client := tests.New(t)
	ana := client.Create(factories.User)
	tests.Workspace(t, client, &ana, "Atlas")
	code := tests.Employees(t, client, mailtest.New(client), &ana, "atlas", 0, people.NewEmployee{Name: "Roberto Nunes", EmployeeNumber: "20431", Email: "roberto@gmail.com"})[0]
	app := client.NewBrowser()

	first := useCode(app, code).AssertSuccessful().JSON[codeAnswer]()
	if first.Token != "" || first.Setup == "" || first.Email != "roberto@gmail.com" {
		t.Fatalf("the code answered %+v", first)
	}
	useCode(app, code).AssertInvalidMessage("code", codelogins.InvalidMessage)
	app.PutJSON("/api/v1/challenges", answer(app, first.Setup, "000000")).AssertInvalid("challenge")
	createPassword(app, first.Setup, "senha-nova-1", "outra-senha").AssertInvalid("password")
	createPassword(app, "inventado", "senha-nova-1", "senha-nova-1").AssertInvalid("setup")

	done := createPassword(app, first.Setup, "senha-nova-1", "senha-nova-1").AssertCreated().JSON[issued]()
	app.WithToken(done.Token).GetJSON("/api/v1/workspaces").AssertOK().AssertJSONPath("workspaces.0.slug", "atlas")

	createPassword(client.NewBrowser(), first.Setup, "senha-do-ladrao", "senha-do-ladrao").AssertInvalid("setup")
	again := client.NewBrowser().PostJSON("/api/v1/tokens", map[string]any{
		"email": "roberto@gmail.com", "password": "senha-nova-1", "name": "Celular", "device": done.Device,
	}).AssertSuccessful().JSON[issued]()
	if again.Token == "" {
		t.Error("the device that used the code was asked for a second step")
	}
}

func TestThePasswordSetupExpiresAndALoginChallengeIsNotOne(t *testing.T) {
	client := tests.New(t)
	ana := client.Create(factories.User)
	tests.Workspace(t, client, &ana, "Atlas")
	emails := mailtest.New(client)
	code := tests.Employees(t, client, emails, &ana, "atlas", 0, people.NewEmployee{Name: "Roberto Nunes", EmployeeNumber: "20431", Email: "roberto@gmail.com"})[0]
	app := client.NewBrowser()

	challenge := apiLogin(app, &ana, "").Challenge
	createPassword(app, challenge, "senha-nova-1", "senha-nova-1").AssertInvalid("setup")

	setup := useCode(app, code).JSON[codeAnswer]().Setup
	app.Travel(16 * time.Minute)
	createPassword(app, setup, "senha-nova-1", "senha-nova-1").AssertInvalid("setup")
	client.AssertDatabaseHas("users", db.Values{"email": "roberto@gmail.com", "password": nil})
}

func TestTheAPIKeepsTheLimitOnGuessingCodes(t *testing.T) {
	client := tests.New(t)
	ana := client.Create(factories.User)
	tests.Workspace(t, client, &ana, "Atlas")
	code := tests.Employees(t, client, mailtest.New(client), &ana, "atlas", 0, people.NewEmployee{Name: "Roberto Nunes", EmployeeNumber: "20431", Email: "roberto@gmail.com"})[0]
	app := client.NewBrowser()

	for i := range 10 {
		useCode(app, fmt.Sprintf("AT-ZZZ%02d", i)).AssertInvalidMessage("code", codelogins.InvalidMessage)
	}

	useCode(app, code).AssertInvalid("code")
	client.AssertDatabaseHas("access_codes", db.Values{"used_at": nil})
}

func TestTheAPIOpensAFileOnlyToWhoIsInItsConversation(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	ana := client.Create(factories.User)
	ws := tests.Workspace(t, client, &ana, "Atlas")
	carla, _ := tests.Member(t, client, ws, models.RoleMember)
	private := tests.Channel(t, client, ws, "diretoria", true, &ana)
	message := tests.Message(t, client, private, &ana, nil)
	file := models.Attachment{
		WorkspaceID: ws.ID, ConversationID: private.ID, UploaderID: ana.ID, MessageID: &message.ID,
		Name: "ata.txt", Size: 3, Mime: "text/plain", Status: models.AttachmentReady, DiskPath: "ata.txt",
	}
	if err := model.Create(client.Context(), &file); err != nil {
		t.Fatal(err)
	}
	if err := storage.Put(client.Context(), "ata.txt", []byte("ata")); err != nil {
		t.Fatal(err)
	}
	get := func(user *models.User) *webtest.Response {
		raw, err := identity.IssueToken(client.Context(), user, "Celular")
		if err != nil {
			t.Fatal(err)
		}

		return client.WithToken(raw).GetJSON(fmt.Sprintf("/api/v1/w/atlas/files/%d", file.ID))
	}

	if url := get(&ana).AssertOK().JSON[map[string]string]()["url"]; url == "" {
		t.Error("no address came back")
	}
	get(&carla).AssertNotFound()
}
