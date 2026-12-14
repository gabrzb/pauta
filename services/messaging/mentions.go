package messaging

import (
	"context"
	"regexp"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services/groups"
)

var channelMention = regexp.MustCompile(`(^|[^\p{L}\p{N}_])@canal\b`)

// mention records whom msg mentions: "@Name Surname" for a person of the
// workspace, as the composer writes it, "@handle" for a group, and "@canal"
// for everyone in a channel, which takes pin_and_channel_mention. A mention without permission
// stays plain text.
func mention(ctx context.Context, actor *models.Actor, conv *models.Conversation, msg *models.Message) ([]models.MessageMention, error) {
	if !strings.Contains(msg.Body, "@") {
		return nil, nil
	}
	var rows []models.MessageMention
	if conv.Kind == models.KindChannel && actor.Can(models.PermPinAndChannelMention) && channelMention.MatchString(msg.Body) {
		rows = append(rows, models.MessageMention{MessageID: msg.ID, Kind: models.MentionChannel})
	}

	mentionedGroups, err := groups.Mentioned(ctx, actor.WorkspaceID, msg.Body)
	if err != nil {
		return nil, err
	}
	for _, g := range mentionedGroups {
		rows = append(rows, models.MessageMention{MessageID: msg.ID, Kind: models.MentionGroup, GroupID: &g.ID})
	}

	people, err := db.Table("workspace_members").Join("users", "users.id", "=", "workspace_members.user_id").
		WhereEq("workspace_members.workspace_id", actor.WorkspaceID).WhereNull("workspace_members.removed_at").
		Select("users.id", "users.name").
		Get[struct {
		ID   int64
		Name string
	}](ctx)
	if err != nil {
		return nil, err
	}
	for _, p := range people {
		if p.Name != "" && strings.Contains(msg.Body, "@"+p.Name) {
			rows = append(rows, models.MessageMention{MessageID: msg.ID, Kind: models.MentionUser, UserID: &p.ID})
		}
	}
	if len(rows) == 0 {
		return nil, nil
	}

	return rows, model.InsertMany(ctx, rows)
}
