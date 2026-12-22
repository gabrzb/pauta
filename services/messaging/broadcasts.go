package messaging

import (
	"context"
	"slices"
	"strconv"

	"go.laravel.com/broadcast"
	"go.laravel.com/db"
	"go.laravel.com/event"

	"app/events"
	"app/models"
	"app/services/groups"
)

// changed tells the tabs that have msg's conversation open, but the one that
// made the change, that msg changed.
func changed(ctx context.Context, msg *models.Message, what string) error {
	e := events.ConversationChanged{ConversationID: msg.ConversationID, MessageID: msg.ID, What: what}
	if msg.ParentID != nil {
		e.ParentID = *msg.ParentID
	}
	if msg.ClientID != nil {
		e.ClientID = *msg.ClientID
	}

	return event.Dispatch(broadcast.ToOthers(ctx), e)
}

// posted announces a new message: to the open conversation, and to the
// other members' sidebars for their unread counts and mentions.
func posted(ctx context.Context, actor *models.Actor, conv *models.Conversation, msg *models.Message, list []models.MessageMention) error {
	if err := changed(ctx, msg, events.MessageSent); err != nil {
		return err
	}
	members, err := db.Table("conversation_members").WhereEq("conversation_id", conv.ID).WhereNe("user_id", actor.UserID).
		Pluck[int64](ctx, "user_id")
	if err != nil || len(members) == 0 {
		return err
	}

	var groupIDs []int64
	for _, m := range list {
		if m.GroupID != nil {
			groupIDs = append(groupIDs, *m.GroupID)
		}
	}
	inGroups, err := groups.MemberIDs(ctx, groupIDs)
	if err != nil {
		return err
	}
	mentioned := []string{}
	for _, id := range members {
		if mentions(list, id) || slices.Contains(inGroups, id) {
			mentioned = append(mentioned, strconv.FormatInt(id, 10))
		}
	}

	slug, err := db.Table("workspaces").WhereEq("id", conv.WorkspaceID).Value[string](ctx, "slug")
	if err != nil {
		return err
	}

	return event.Dispatch(ctx, events.InboxChanged{UserIDs: members, ConversationID: conv.ID, Mentioned: mentioned, Workspace: slug})
}

// mentions reports whether the mentions reach userID, by name or by @canal.
func mentions(list []models.MessageMention, userID int64) bool {
	return slices.ContainsFunc(list, func(m models.MessageMention) bool {
		return m.Kind == models.MentionChannel || (m.UserID != nil && *m.UserID == userID)
	})
}
