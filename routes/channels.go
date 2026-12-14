package routes

import (
	"strconv"

	"go.laravel.com/broadcast"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/models"
	"app/services/access"
	"app/services/conversations"
	"app/services/workspaces"
)

// Channels authorizes the Reverb channels. Each check reads the database
// afresh, so a removed member is refused on their next subscription.
func Channels(channel *routing.Channels) {
	channel.Private("conversations.{conversation}", conversation)
	channel.Private("users.{user}", user)
	channel.Presence("workspaces.{ws}", workspace)
}

// conversation lets in the members of the conversation, as its messages do.
func conversation(r *web.Request, user *models.User) (bool, error) {
	id, err := strconv.ParseInt(r.PathValue("conversation"), 10, 64)
	if err != nil {
		return false, nil
	}
	conv, err := model.Query[models.Conversation]().Find(r, id)
	if err != nil {
		return false, err
	}
	member, err := models.UnblockedMembers().WhereEq("workspace_id", conv.WorkspaceID).WhereEq("user_id", user.ID).First(r)
	if err != nil {
		return false, err
	}
	actor, err := access.LoadActor(r, &member)
	if err != nil {
		return false, err
	}
	if _, err := conversations.Member(r, actor, conv.ID); err != nil {
		return false, err
	}

	return true, nil
}

func user(r *web.Request, user *models.User) (bool, error) {
	return r.PathValue("user") == strconv.FormatInt(user.ID, 10), nil
}

// workspace shows who is online to the workspace's active members, and
// records that the member is around.
func workspace(r *web.Request, user *models.User) (*broadcast.Member, error) {
	_, member, err := workspaces.Membership(r, r.PathValue("ws"), user.ID)
	if err != nil {
		return nil, err
	}
	if err := workspaces.Touch(r, member); err != nil {
		return nil, err
	}

	id := strconv.FormatInt(user.ID, 10)

	return &broadcast.Member{ID: id, Info: map[string]any{"id": id, "name": user.Name}}, nil
}
