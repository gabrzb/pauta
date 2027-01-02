package messaging

import (
	"context"

	"go.laravel.com/broadcast"
	"go.laravel.com/db"
	"go.laravel.com/event"

	"app/events"
	"app/models"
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

func posted(ctx context.Context, actor *models.Actor, conv *models.Conversation, msg *models.Message) error {
	if err := changed(ctx, msg, events.MessageSent); err != nil {
		return err
	}
	members, err := db.Table("conversation_members as cm").WhereEq("cm.conversation_id", conv.ID).WhereNe("cm.user_id", actor.UserID).
		Select("cm.user_id", "cm.muted").
		SelectRaw("exists (select 1 from message_mentions mm where mm.message_id = ? and "+models.MentionsPerson("cm.user_id")+") as mentioned", msg.ID).
		Get[struct {
		UserID    int64
		Muted     bool
		Mentioned bool
	}](ctx)
	if err != nil || len(members) == 0 {
		return err
	}
	mentioned := []string{}
	reached := map[bool][]int64{}
	for _, m := range members {
		reached[m.Muted] = append(reached[m.Muted], m.UserID)
		if m.Mentioned {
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
