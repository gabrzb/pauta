package superadmin_test

import (
	"fmt"
	"testing"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/services/access"
	"app/services/platform"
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
	settings, err := platform.Settings(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), settings, db.Values{"mail_password": crypt.NewEncrypted("segredo-smtp")}); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseMissing("settings", db.Values{"mail_password": "segredo-smtp"})
	client.ActingAs(&root).Get("/superadmin/mail").AssertOK().
		AssertProp("mail.has_password", true).AssertDontSee("segredo-smtp")
}

func TestTheHistoryListsAdministrativeActions(t *testing.T) {
	client := tests.New(t)
	root := newSuperadmin(t, client)
	owner := client.Create(factories.User, func(u *models.User) { u.Name = "Carla Mendes" })
	ws := tests.Workspace(t, client, &owner, "Atlas")
	bruno, member := tests.Member(t, client, ws, models.RoleMember)
	for _, a := range []struct {
		actor      models.Actor
		action     string
		targetType string
		targetID   int64
	}{
		{models.Actor{UserID: owner.ID, WorkspaceID: ws.ID}, "member.blocked", "workspace_member", member.ID},
		// Same ID, another kind of target: nobody's name shows.
		{models.Actor{UserID: root.ID}, "settings.updated", "settings", member.ID},
	} {
		if err := access.Audit(client.Context(), &a.actor, a.action, a.targetType, a.targetID, nil); err != nil {
			t.Fatal(err)
		}
	}

	client.ActingAs(&root).Get("/superadmin/history").AssertOK().AssertInertia("Superadmin/History").
		AssertProp("actions.data.0.action", "settings.updated").
		AssertProp("actions.data.0.workspace", nil).
		AssertProp("actions.data.0.target", nil).
		AssertProp("actions.data.1.actor", "Carla Mendes").
		AssertProp("actions.data.1.workspace", "Atlas").
		AssertProp("actions.data.1.target", bruno.Name)
	client.ActingAs(&root).Get(fmt.Sprintf("/superadmin/history?workspace=%d", ws.ID)).AssertOK().
		AssertProp("actions.data.0.action", "member.blocked").
		AssertPropMissing("actions.data.1")
}
