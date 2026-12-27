package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/lang"
	"app/mails"
	"app/tests"
)

func platformLanguage(t *testing.T, client *laraveltest.Client, language string) {
	t.Helper()
	if _, err := db.Table("settings").Update(client.Context(), db.Values{"language": language}); err != nil {
		t.Fatal(err)
	}
}

func pick(client *laraveltest.Client, language string) {
	client.From("/login").PutJSON("/language", map[string]string{"language": language}).AssertOK()
}

func TestAGuestSeesThePlatformsLanguageUntilTheyPickOne(t *testing.T) {
	client := tests.New(t)
	platformLanguage(t, client, lang.English)
	client.Get("/login").AssertTitle("Log in to your workspace · Pauta").AssertSee(`<html lang="en"`)

	pick(client, lang.Spanish)
	client.Get("/login").AssertTitle("Entrar en tu workspace · Pauta").AssertSee(`<html lang="es"`).AssertProp("language.own", "es")

	pick(client, "")
	client.Get("/login").AssertTitle("Log in to your workspace · Pauta").AssertProp("language.own", nil)
	client.From("/login").PutJSON("/language", map[string]string{"language": "fr"}).AssertInvalid("language")
}

func TestAPersonsLanguageFollowsThemAndLeavesTheOthersAlone(t *testing.T) {
	client := tests.New(t)
	ana, bruno := client.Create(factories.User), client.Create(factories.User)
	tests.Workspace(t, client, &ana, "Atlas")
	tests.Workspace(t, client, &bruno, "Feira")

	pick(client.ActingAs(&ana), lang.English)
	client.AssertDatabaseHas("users", db.Values{"id": ana.ID, "language": "en"})
	client.Refresh(&ana)
	channel := map[string]string{"name": "Não vale"}
	client.NewBrowser().ActingAs(&ana).From("/w/atlas").PostJSON("/w/atlas/channels", channel).
		AssertInvalidMessage("name", "Lowercase letters, numbers and hyphens, from 2 to 40 characters.")
	client.NewBrowser().ActingAs(&bruno).From("/w/feira").PostJSON("/w/feira/channels", channel).
		AssertInvalidMessage("name", "Letras minúsculas, números e hífen, de 2 a 40 caracteres.")
	client.NewBrowser().ActingAs(&ana).Get("/superadmin").AssertForbidden().AssertSee("Only superadmins can open this page.")
}

func TestTheBrowsersPickIsOnlyForGuests(t *testing.T) {
	client := tests.New(t)
	ana, bruno := client.Create(factories.User), client.Create(factories.User)
	pick(client, lang.Spanish)

	client.ActingAs(&bruno).Get("/join").AssertSee(`<html lang="pt-BR"`).AssertProp("language.own", nil)

	other := client.NewBrowser()
	pick(other.ActingAs(&ana), lang.English)
	other.Post("/logout", nil)
	other.Get("/login").AssertProp("language.own", nil)
}

func TestTheFrameworksMessagesSayWhatIsWrong(t *testing.T) {
	client := tests.New(t)
	ana := client.Create(factories.User)
	tests.Workspace(t, client, &ana, "Atlas")
	draft := map[string]any{"conversation_id": 1, "body": strings.Repeat("a", 4001)}

	for language, want := range map[string]string{
		lang.Portuguese: "O campo mensagem pode ter no máximo 4000 caracteres.",
		lang.English:    "The body field must not be greater than 4000 characters.",
		lang.Spanish:    "El campo mensaje puede tener como máximo 4000 caracteres.",
	} {
		platformLanguage(t, client, language)
		client.ActingAs(&ana).From("/w/atlas").PostJSON("/w/atlas/drafts", draft).AssertInvalidMessage("body", want)
	}
}

func TestEMailsAreInTheRecipientsLanguage(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	ana, carla := client.Create(factories.User), client.Create(factories.User)
	pick(client.ActingAs(&carla), lang.Spanish)
	platformLanguage(t, client, lang.English)

	tests.Workspace(t, client, &ana, "Atlas", carla.Email, "new@example.com")
	var subjects []string
	for _, m := range emails.Queued[mails.Invite]() {
		subjects = append(subjects, m.Mailable.Build(client.Context()).Subject)
	}
	if len(subjects) != 2 || subjects[0] != ana.Name+" te invitó a Atlas" || subjects[1] != ana.Name+" invited you to Atlas" {
		t.Errorf("subjects = %q", subjects)
	}
}

func TestTheFirstChannelIsNamedInThePlatformsLanguage(t *testing.T) {
	client := tests.New(t)
	platformLanguage(t, client, lang.English)
	root := client.Create(factories.User.State(factories.Superadmin))

	client.ActingAs(&root).From("/superadmin").PostJSON("/superadmin/workspaces", map[string]string{"name": "Atlas", "admin_email": "ana@example.com"}).AssertOK()
	client.AssertDatabaseHas("conversations", db.Values{"name": "general"})
}
