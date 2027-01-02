package messaging

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/events"
	"app/models"
	"app/policies"
	"app/services/conversations"
	"app/services/files"
)

type Post struct {
	Body          string
	ParentID      *int64
	ReplyToID     *int64
	ClientID      *string
	AttachmentIDs []int64
	KeepDraft     bool
}

// Send may be repeated with the same ClientID: the message goes out once, and
// the retry finds it even if the conversation changed since.
func Send(ctx context.Context, actor *models.Actor, convID int64, p Post) (*models.Message, error) {
	if sent, err := sentBefore(ctx, actor, p.ClientID); sent != nil || err != nil {
		return sent, err
	}
	msg, err := send(ctx, actor, convID, p)
	if err != nil {
		// A retry that raced the first send finds it now.
		if sent, _ := sentBefore(ctx, actor, p.ClientID); sent != nil {
			return sent, nil
		}

		return nil, err
	}

	return msg, nil
}

func send(ctx context.Context, actor *models.Actor, convID int64, p Post) (*models.Message, error) {
	conv, err := conversations.Member(ctx, actor, convID)
	if err != nil {
		return nil, err
	}
	if conv.ArchivedAt != nil {
		return nil, conversations.Archived(ctx)
	}
	if p.ParentID != nil {
		if _, err := model.Query[models.Message]().WhereEq("conversation_id", conv.ID).WhereNull("parent_id").
			WhereNull("deleted_at").Find(ctx, *p.ParentID); err != nil {
			return nil, err
		}
	}
	if p.ReplyToID != nil {
		if _, err := model.Query[models.Message]().WhereEq("conversation_id", conv.ID).
			WhereNull("deleted_at").Find(ctx, *p.ReplyToID); err != nil {
			return nil, err
		}
	}
	kept, err := files.Keep(ctx, actor, conv.ID, p.AttachmentIDs)
	if err != nil {
		return nil, err
	}

	msg := models.Message{ConversationID: conv.ID, UserID: actor.UserID, ParentID: p.ParentID, ReplyToID: p.ReplyToID, Body: p.Body, ClientID: p.ClientID}
	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &msg); err != nil {
			return err
		}
		if err := files.Attach(ctx, actor, &msg, kept); err != nil {
			return err
		}
		mentions, err := mention(ctx, actor, conv, &msg)
		if err != nil {
			return err
		}
		if !p.KeepDraft {
			if err := SaveDraft(ctx, actor, conv.ID, p.ParentID, ""); err != nil {
				return err
			}
		}

		return posted(ctx, actor, conv, &msg, mentions)
	})
	if err != nil {
		files.Drop(ctx, kept)
	}

	return &msg, err
}

func Edit(ctx context.Context, actor *models.Actor, id int64, body string) error {
	msg, conv, err := ownMessage(ctx, actor, id)
	if err != nil {
		return err
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Update(ctx, msg, db.Values{"body": body, "edited_at": date.Now(ctx)}); err != nil {
			return err
		}
		if _, err := model.Query[models.MessageMention]().WhereEq("message_id", msg.ID).Delete(ctx); err != nil {
			return err
		}
		if _, err := mention(ctx, actor, conv, msg); err != nil {
			return err
		}

		return changed(ctx, msg, events.MessageEdited)
	})
}

func Delete(ctx context.Context, actor *models.Actor, id int64) error {
	msg, _, err := ownMessage(ctx, actor, id)
	if err != nil {
		return err
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		n, err := model.Query[models.Message]().WhereNull("deleted_at").
			WhereGroup(func(q *model.Builder[models.Message]) *model.Builder[models.Message] {
				return q.WhereEq("id", msg.ID).OrWhereEq("parent_id", msg.ID)
			}).
			Update(ctx, db.Values{"deleted_at": date.Now(ctx)})
		if err != nil || n == 0 {
			return err
		}
		if err := files.Forget(ctx, msg.ID); err != nil {
			return err
		}

		return changed(ctx, msg, events.MessageDeleted)
	})
}

func React(ctx context.Context, actor *models.Actor, id int64, emoji string, on bool) error {
	msg, conv, err := Visible(ctx, actor, id)
	if err != nil {
		return err
	}
	if err := auth.AuthorizeFor(ctx, actor, policies.Use(models.PermReact)); err != nil {
		return err
	}
	if conv.ArchivedAt != nil {
		return conversations.Archived(ctx)
	}

	var n int64
	if on {
		n, err = db.Table("reactions").InsertOrIgnore(ctx, db.Values{
			"message_id": msg.ID, "user_id": actor.UserID, "emoji": emoji, "created_at": date.Now(ctx),
		})
	} else {
		n, err = db.Table("reactions").WhereEq("message_id", msg.ID).WhereEq("user_id", actor.UserID).WhereEq("emoji", emoji).Delete(ctx)
	}
	if err != nil || n == 0 {
		return err
	}

	return changed(ctx, msg, events.MessageReacted)
}

func Pin(ctx context.Context, actor *models.Actor, id int64, pinned bool) error {
	msg, conv, err := Visible(ctx, actor, id)
	if err != nil {
		return err
	}
	if err := auth.AuthorizeFor(ctx, actor, policies.Use(models.PermPinAndChannelMention)); err != nil {
		return err
	}
	if conv.ArchivedAt != nil {
		return conversations.Archived(ctx)
	}
	if (msg.PinnedAt != nil) == pinned {
		return nil
	}
	values := db.Values{"pinned_at": nil, "pinned_by": nil}
	if pinned {
		values = db.Values{"pinned_at": date.Now(ctx), "pinned_by": actor.UserID}
	}
	if err := model.Update(ctx, msg, values); err != nil {
		return err
	}

	return changed(ctx, msg, events.MessagePinned)
}

func Save(ctx context.Context, actor *models.Actor, id int64, saved bool) error {
	msg, _, err := Visible(ctx, actor, id)
	if err != nil {
		return err
	}
	if !saved {
		_, err = db.Table("saved_messages").WhereEq("user_id", actor.UserID).WhereEq("message_id", msg.ID).Delete(ctx)
		return err
	}
	_, err = db.Table("saved_messages").InsertOrIgnore(ctx, db.Values{
		"user_id": actor.UserID, "message_id": msg.ID, "created_at": date.Now(ctx),
	})

	return err
}

func Visible(ctx context.Context, actor *models.Actor, id int64) (*models.Message, *models.Conversation, error) {
	msg, err := model.Query[models.Message]().WhereNull("deleted_at").Find(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	conv, err := conversations.Member(ctx, actor, msg.ConversationID)
	if err != nil {
		return nil, nil, err
	}

	return &msg, conv, nil
}

func ownMessage(ctx context.Context, actor *models.Actor, id int64) (*models.Message, *models.Conversation, error) {
	msg, conv, err := Visible(ctx, actor, id)
	if err != nil {
		return nil, nil, err
	}
	if err := auth.AuthorizeFor(ctx, actor, policies.ChangeOwnMessage(msg)); err != nil {
		return nil, nil, err
	}
	if conv.ArchivedAt != nil {
		return nil, nil, conversations.Archived(ctx)
	}

	return msg, conv, nil
}

func sentBefore(ctx context.Context, actor *models.Actor, clientID *string) (*models.Message, error) {
	if clientID == nil {
		return nil, nil
	}
	msg, err := model.Query[models.Message]().WhereEq("user_id", actor.UserID).WhereEq("client_id", *clientID).First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}

	return &msg, err
}
