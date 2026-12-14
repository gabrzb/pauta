package tests

import (
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/mails"
	"app/models"
	"app/services/workspaces"
)

// Workspace creates a workspace owned by owner, inviting emails.
func Workspace(t testing.TB, client *laraveltest.Client, owner *models.User, name string, emails ...string) *models.Workspace {
	t.Helper()
	ws, err := workspaces.Create(client.Context(), owner, name, nil, emails)
	if err != nil {
		t.Fatal(err)
	}

	return ws
}

// LinkCode returns the code of the workspace's link invite.
func LinkCode(t testing.TB, client *laraveltest.Client, ws *models.Workspace) string {
	t.Helper()
	invite, err := model.Query[models.Invite]().WhereEq("workspace_id", ws.ID).WhereNull("email").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return invite.Code
}

// LastInvite returns the code of the last invite e-mailed.
func LastInvite(t testing.TB, emails *mailtest.Fake) string {
	t.Helper()
	queued := emails.Queued[mails.Invite]()
	if len(queued) == 0 {
		t.Fatal("no invite was e-mailed")
	}

	return queued[len(queued)-1].Mailable.Code
}
