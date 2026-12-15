// Package messaging holds messages and what people do with them: threads,
// mentions, reactions, pins, saved messages and drafts.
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

// Post is a message as its author writes it.
type Post struct {
	Body     string
	ParentID *int64
	// ReplyToID quotes a message of the same conversation.
	ReplyToID *int64
	// ClientID makes sending idempotent: the same one twice is one message.
	ClientID *string
	// AttachmentIDs are the actor's uploads in the conversation the message takes.
	AttachmentIDs []int64
}

// Send posts in conversation convID, or in the thread of p.ParentID.
func Send(ctx context.Context, actor *models.Actor, convID int64, p Post) (*models.Message, error) {
	conv, err := conversations.Member(ctx, actor, convID)
	if err != nil {
		return nil, err
	}
	if conv.ArchivedAt != nil {
		return nil, conversations.ErrArchived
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
	if sent, err := sentBefore(ctx, actor, p.ClientID); sent != nil || err != nil {
		return sent, err
	}
	if err := files.Check(ctx, actor, conv.ID, p.AttachmentIDs); err != nil {
		return nil, err
	}

	msg := models.Message{ConversationID: conv.ID, UserID: actor.UserID, ParentID: p.ParentID, ReplyToID: p.ReplyToID, Body: p.Body, ClientID: p.ClientID}
	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &msg); err != nil {
			return err
		}
		if err := files.Attach(ctx, actor, &msg, p.AttachmentIDs); err != nil {
			return err
		}
		mentions, err := mention(ctx, actor, conv, &msg)
		if err != nil {
			return err
		}
		if err := SaveDraft(ctx, actor, conv.ID, p.ParentID, ""); err != nil {
			return err
		}

		return posted(ctx, actor, conv, &msg, mentions)
	})
	// A retry that raced the first send finds it now.
	if db.IsUniqueViolation(err) {
		return sentBefore(ctx, actor, p.ClientID)
	}

	return &msg, err
}

// Edit changes the body of one of the actor's messages.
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

// Delete takes one of the actor's messages away for everyone, with the
// replies of its thread.
func Delete(ctx context.Context, actor *models.Actor, id int64) error {
	msg, _, err := ownMessage(ctx, actor, id)
	if err != nil {
		return err
	}
	_, err = model.Query[models.Message]().WhereNull("deleted_at").
		WhereGroup(func(q *model.Builder[models.Message]) *model.Builder[models.Message] {
			return q.WhereEq("id", msg.ID).OrWhereEq("parent_id", msg.ID)
		}).
		Update(ctx, db.Values{"deleted_at": date.Now(ctx)})
	if err != nil {
		return err
	}
	if err := files.Forget(ctx, msg.ID); err != nil {
		return err
	}

	return changed(ctx, msg, events.MessageDeleted)
}

// React adds the actor's emoji to a message, or takes it back.
func React(ctx context.Context, actor *models.Actor, id int64, emoji string) error {
	msg, conv, err := Visible(ctx, actor, id)
	if err != nil {
		return err
	}
	if err := auth.AuthorizeFor(ctx, actor, policies.Use(models.PermReact)); err != nil {
		return err
	}
	if conv.ArchivedAt != nil {
		return conversations.ErrArchived
	}

	reactions := db.Table("reactions").WhereEq("message_id", msg.ID).WhereEq("user_id", actor.UserID).WhereEq("emoji", emoji)
	taken, err := reactions.Delete(ctx)
	if err != nil {
		return err
	}
	if taken == 0 {
		_, err = db.Table("reactions").InsertOrIgnore(ctx, db.Values{
			"message_id": msg.ID, "user_id": actor.UserID, "emoji": emoji, "created_at": date.Now(ctx),
		})
		if err != nil {
			return err
		}
	}

	return changed(ctx, msg, events.MessageReacted)
}

// Pin pins a message to its conversation, or unpins it.
func Pin(ctx context.Context, actor *models.Actor, id int64, pinned bool) error {
	msg, conv, err := Visible(ctx, actor, id)
	if err != nil {
		return err
	}
	if err := auth.AuthorizeFor(ctx, actor, policies.Use(models.PermPinAndChannelMention)); err != nil {
		return err
	}
	if conv.ArchivedAt != nil {
		return conversations.ErrArchived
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

// Save keeps a message in the actor's saved items, or takes it out.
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

// Visible returns message id and its conversation when the actor is in it;
// anything else is not found.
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
		return nil, nil, conversations.ErrArchived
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
