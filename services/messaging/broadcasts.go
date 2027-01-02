package messaging

import (
	"context"
	"slices"

	"go.laravel.com/broadcast"
	"go.laravel.com/db"
	"go.laravel.com/event"

	"app/events"
	"app/models"
	"app/services/groups"
)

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

func posted(ctx context.Context, actor *models.Actor, conv *models.Conversation, msg *models.Message, list []models.MessageMention) error {
	if err := changed(ctx, msg, events.MessageSent); err != nil {
		return err
	}
	members, err := db.Table("conversation_members").WhereEq("conversation_id", conv.ID).WhereNe("user_id", actor.UserID).
		Select("user_id", "muted").
		Get[struct {
		UserID int64
		Muted  bool
	}](ctx)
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
	reached := map[bool][]int64{}
	for _, m := range members {
		reached[m.Muted] = append(reached[m.Muted], m.UserID)
		if mentions(list, m.UserID) || slices.Contains(inGroups, m.UserID) {
			mentioned = append(mentioned, models.IDString(m.UserID))
		}
	}

	slug, err := db.Table("workspaces").WhereEq("id", conv.WorkspaceID).Value[string](ctx, "slug")
	if err != nil {
		return err
	}

	for muted, userIDs := range reached {
		err := event.Dispatch(ctx, events.InboxChanged{
			UserIDs: userIDs, ConversationID: conv.ID, Mentioned: mentioned, Workspace: slug,
			Direct: conv.Kind != models.KindChannel, Muted: muted,
		})
		if err != nil {
			return err
		}
	}

	return nil
}

func mentions(list []models.MessageMention, userID int64) bool {
	return slices.ContainsFunc(list, func(m models.MessageMention) bool {
		return m.Kind == models.MentionChannel || (m.UserID != nil && *m.UserID == userID)
	})
}
