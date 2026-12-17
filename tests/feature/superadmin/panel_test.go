package superadmin_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/services/access"
	"app/services/platform"
	"app/services/workspaces"
	"app/tests"
)

func TestTheSettingsStartWithWhatThePlatformAlreadyDid(t *testing.T) {
	client := tests.New(t)
	root := newSuperadmin(t, client)

	client.ActingAs(&root).Get("/superadmin/settings").AssertOK().AssertInertia("Superadmin/Settings").
		AssertProp("settings.name", "Pauta").
		AssertProp("settings.invite_only", false).
		AssertProp("settings.max_file_mb", 25).
		AssertProp("settings.invite_days", 7).
		AssertProp("settings.code_days", 7).
		AssertProp("settings.storage_gb", nil)
	client.ActingAs(&root).Get("/superadmin/mail").AssertOK().AssertInertia("Superadmin/Mail").
		AssertProp("mail.host", nil).AssertProp("mail.has_password", false)
}

func TestTheMailPageNeverShowsThePassword(t *testing.T) {
	client := tests.New(t)
	root := newSuperadmin(t, client)
	encrypted, err := crypt.EncryptString(client.Context(), "segredo-smtp")
	if err != nil {
		t.Fatal(err)
	}
	settings, err := platform.Settings(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), settings, db.Values{"mail_password": encrypted}); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseMissing("settings", db.Values{"mail_password": "segredo-smtp"})
	client.ActingAs(&root).Get("/superadmin/mail").AssertOK().
		AssertProp("mail.has_password", true).AssertDontSee("segredo-smtp")
}

func TestTheHistoryTellsAndFiltersAdministrativeActions(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User, func(u *models.User) { u.Name = "Carla Mendes" })
	ws := tests.Workspace(t, client, &owner, "Atlas")
	bruno, member := tests.Member(t, client, ws, models.RoleMember)
	root := client.Create(factories.User, func(u *models.User) { u.Name = "Equipe"; u.Email = "equipe@pauta.app" })
	client.Command("superadmin equipe@pauta.app").AssertSuccessful()
	// Granting it again changes nothing, so it isn't told twice.
	client.Command("superadmin equipe@pauta.app").AssertSuccessful()
	client.Travel(48 * time.Hour)
	if err := access.Audit(client.Context(), &models.Actor{UserID: owner.ID, WorkspaceID: ws.ID}, "member.blocked", "workspace_member", member.ID, nil); err != nil {
		t.Fatal(err)
	}
	if err := model.Refresh(client.Context(), &root); err != nil {
		t.Fatal(err)
	}
	if _, err := workspaces.Suspend(client.Context(), &root, ws.ID); err != nil {
		t.Fatal(err)
	}

	history := func(query string) *webtest.Response {
		return client.ActingAs(&root).Get("/superadmin/history" + query).AssertOK()
	}
	history("").AssertInertia("Superadmin/History").
		AssertProp("lines.total", 3).
		AssertProp("lines.data.0.description", "Suspendeu o workspace").
		AssertProp("lines.data.0.superadmin", true).
		AssertProp("lines.data.1.actor", "Carla Mendes").
		AssertProp("lines.data.1.superadmin", false).
		AssertProp("lines.data.1.description", "Bloqueou "+bruno.Name).
		AssertProp("lines.data.1.workspace", "Atlas").
		AssertProp("lines.data.2.actor", "Pelo servidor").
		AssertProp("lines.data.2.description", "Tornou equipe@pauta.app superadmin").
		AssertProp("lines.data.2.workspace", "")

	loc := root.Prefs().Location()
	today := date.Now(client.Context()).In(loc).Format(time.DateOnly)
	before := date.Now(client.Context()).In(loc).AddDate(0, 0, -1).Format(time.DateOnly)
	for query, total := range map[string]int{
		fmt.Sprintf("?workspace=%d", ws.ID):   2,
		"?action=member.blocked":              1,
		"?action=inventada":                   3,
		"?q=carla":                            1,
		"?q=EQUIPE@pauta":                     2,
		"?q=%25":                              0,
		"?since=" + today + "&until=" + today: 2,
		"?until=" + before:                    1,
		"?since=ontem":                        3,
		"?q=carla&action=workspace.suspended": 0,
	} {
		history(query).AssertProp("lines.total", total)
	}
}

func TestTheListOfWorkspacesHasPagesAndFilters(t *testing.T) {
	client := tests.New(t)
	root := newSuperadmin(t, client)
	owner := client.Create(factories.User, func(u *models.User) { u.Name = "Carla Mendes" })
	tests.Workspace(t, client, &owner, "Atlas")
	for i := range 21 {
		if _, err := workspaces.Create(client.Context(), &root, fmt.Sprintf("Filial %02d", i), fmt.Sprintf("chefe%02d@filial.com.br", i)); err != nil {
			t.Fatal(err)
		}
	}
	last, err := model.Query[models.Workspace]().WhereEq("name", "Filial 20").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := workspaces.Suspend(client.Context(), &root, last.ID); err != nil {
		t.Fatal(err)
	}

	list := func(query string) *webtest.Response {
		return client.ActingAs(&root).Get("/superadmin" + query).AssertOK()
	}
	list("").AssertProp("workspaces.total", 22).AssertProp("workspaces.to", 20)
	list("?page=2").AssertProp("workspaces.data.1.name", "Filial 20").AssertProp("workspaces.data.1.suspended", true)
	for query, total := range map[string]int{
		"?status=ativos":             21,
		"?status=suspensos":          1,
		"?status=sem-admin":          21,
		"?status=convite":            21,
		"?q=carla":                   1,
		"?q=CHEFE07@":                1,
		"?q=filial&status=suspensos": 1,
		"?q=atlas&status=convite":    0,
		"?q=%25":                     0,
	} {
		list(query).AssertProp("workspaces.total", total)
	}
}

func TestTheTablesExportEveryRowTheFiltersMatch(t *testing.T) {
	client := tests.New(t)
	root := newSuperadmin(t, client)
	owner := client.Create(factories.User)
	ws := tests.Workspace(t, client, &owner, "Atlas")
	for i := range 21 {
		if _, err := workspaces.Create(client.Context(), &root, fmt.Sprintf("=Filial %02d", i), "chefe@filial.com.br"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := workspaces.Suspend(client.Context(), &root, ws.ID); err != nil {
		t.Fatal(err)
	}

	sheet := client.ActingAs(&root).Get("/superadmin/workspaces/export?q=filial").AssertOK().AssertDownload("workspaces.csv")
	if lines := strings.Count(sheet.Body, "\n"); lines != 22 {
		t.Errorf("want the header and 21 workspaces, got %d lines", lines)
	}
	// Excel would run a name that starts with "=".
	if !strings.HasPrefix(sheet.Body, "\ufeffWorkspace;Situação;") || !strings.Contains(sheet.Body, "\n'=Filial 00;Ativo;;chefe@filial.com.br;") {
		t.Errorf("unexpected sheet:\n%s", sheet.Body)
	}

	sheet = client.ActingAs(&root).Get("/superadmin/history/export?action=workspace.suspended").AssertOK().AssertDownload("historico.csv")
	if strings.Count(sheet.Body, "\n") != 2 || !strings.Contains(sheet.Body, ";Sim;Suspendeu o workspace;Atlas\n") {
		t.Errorf("unexpected sheet:\n%s", sheet.Body)
	}
}
