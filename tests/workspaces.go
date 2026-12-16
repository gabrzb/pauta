package tests

import (
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/mails"
	"app/models"
	"app/services/people"
	"app/services/workspaces"
)

// Workspace creates a workspace owned by owner, inviting emails.
func Workspace(t testing.TB, client *laraveltest.Client, owner *models.User, name string, emails ...string) *models.Workspace {
	t.Helper()
	ctx := client.Context()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	ws, err := workspaces.Open(ctx, owner, name, workspaces.MemberDomain(owner.Email))
	must(err)
	general, err := workspaces.GeneralChannelID(ctx, ws.ID)
	must(err)
	must(model.Create(ctx, &models.WorkspaceMember{WorkspaceID: ws.ID, UserID: owner.ID, Role: models.RoleOwner}))
	must(model.Create(ctx, &models.ConversationMember{ConversationID: general, UserID: owner.ID, JoinedAt: time.Now()}))
	must(workspaces.CreateLink(ctx, ws, owner.ID))
	for _, email := range emails {
		must(workspaces.InviteByEmail(ctx, ws, owner, email))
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

// Member adds a new user to ws with role.
func Member(t testing.TB, client *laraveltest.Client, ws *models.Workspace, role models.Role) (models.User, models.WorkspaceMember) {
	t.Helper()
	user := client.Create(factories.User)
	member := models.WorkspaceMember{WorkspaceID: ws.ID, UserID: user.ID, Role: role}
	if err := model.Create(client.Context(), &member); err != nil {
		t.Fatal(err)
	}

	return user, member
}

// Channel creates a channel in ws named name, with members in it.
func Channel(t testing.TB, client *laraveltest.Client, ws *models.Workspace, name string, private bool, members ...*models.User) models.Conversation {
	t.Helper()
	conv := models.Conversation{WorkspaceID: ws.ID, Kind: models.KindChannel, Name: &name, Private: private, CreatedBy: ws.CreatedBy}
	if err := model.Create(client.Context(), &conv); err != nil {
		t.Fatal(err)
	}
	for _, m := range members {
		if err := model.Create(client.Context(), &models.ConversationMember{ConversationID: conv.ID, UserID: m.ID, JoinedAt: time.Now()}); err != nil {
			t.Fatal(err)
		}
	}

	return conv
}

// Message posts body in conv as user, in the thread of parent when it isn't nil.
func Message(t testing.TB, client *laraveltest.Client, conv models.Conversation, user *models.User, parent *models.Message) models.Message {
	t.Helper()
	msg := models.Message{ConversationID: conv.ID, UserID: user.ID, Body: "oi"}
	if parent != nil {
		msg.ParentID = &parent.ID
	}
	if err := model.Create(client.Context(), &msg); err != nil {
		t.Fatal(err)
	}

	return msg
}

// Employees adds lines as employees of the workspace slug through the
// Funcionários form, acting as admin, and returns the codes e-mailed to them,
// in order.
func Employees(t testing.TB, client *laraveltest.Client, emails *mailtest.Fake, admin *models.User, slug string, groupID int64, lines ...people.NewEmployee) []string {
	t.Helper()
	page := "/w/" + slug + "/admin/employees"
	before := len(emails.Queued[mails.AccessCode]())
	client.ActingAs(admin).From(page).PostJSON(page, map[string]any{"group_id": groupID, "lines": lines}).AssertOK()
	codes := []string{}
	for _, m := range emails.Queued[mails.AccessCode]()[before:] {
		codes = append(codes, m.Mailable.Code)
	}

	return codes
}
