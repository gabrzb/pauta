package messaging

import (
	"context"
	"slices"
	"strconv"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services/conversations"
	"app/services/files"
)

// PageSize is how many messages a conversation shows at a time.
const PageSize = 50

// MaxWindow is the most messages it shows once the reader goes back in time.
const MaxWindow = 500

// Item is a message as the frontend shows it. The body goes out raw, never
// as HTML: the frontend renders the restricted Markdown itself.
type Item struct {
	ID          string       `json:"id"`
	ConvID      string       `json:"convId"`
	UserID      string       `json:"userId"`
	ParentID    string       `json:"parentId,omitempty"`
	ReplyTo     *Quote       `json:"replyTo,omitempty"`
	TS          time.Time    `json:"ts"`
	Text        string       `json:"text"`
	Edited      bool         `json:"edited"`
	Pinned      bool         `json:"pinned"`
	Reactions   []Reaction   `json:"reactions"`
	Attachments []files.File `json:"attachments"`
	// Links are the messages the text links to, among those the reader may see.
	Links []Linked `json:"links,omitempty"`
}

// Quote is the start of the message a reply answers; Text is empty once it's deleted.
type Quote struct {
	ID     string `json:"id"`
	UserID string `json:"userId"`
	Text   string `json:"text"`
}

type Reaction struct {
	Emoji string   `json:"emoji"`
	Users []string `json:"users"`
}

// Window is a run of a conversation's messages, oldest first, followed by
// their thread replies.
type Window struct {
	Messages []Item
	// Older is where the window starts once it takes one more page back, 0 when there's none.
	Older int64
	// Newer tells that the window ends before the newest message.
	Newer bool
}

// Page returns conversation convID's messages since from, up to MaxWindow, and
// never fewer than its newest PageSize (all it returns when from is 0).
func Page(ctx context.Context, actor *models.Actor, convID, from int64) (*Window, error) {
	conv, err := conversations.Member(ctx, actor, convID)
	if err != nil {
		return nil, err
	}
	roots := func() *model.Builder[models.Message] {
		return model.Query[models.Message]().WhereEq("conversation_id", conv.ID).WhereNull("parent_id").WhereNull("deleted_at")
	}
	top, err := roots().OrderByDesc("id").Limit(PageSize).Get(ctx)
	if err != nil {
		return nil, err
	}
	slices.Reverse(top)

	w := &Window{}
	if from > 0 && len(top) > 0 && from < top[0].ID {
		if top, err = roots().WhereGe("id", from).OrderBy("id").Limit(MaxWindow + 1).Get(ctx); err != nil {
			return nil, err
		}
		if len(top) > MaxWindow {
			top, w.Newer = top[:MaxWindow], true
		}
	}
	if len(top) > 0 {
		before, err := roots().WhereLt("id", top[0].ID).OrderByDesc("id").Limit(PageSize).Get(ctx)
		if err != nil {
			return nil, err
		}
		if len(before) > 0 {
			w.Older = before[len(before)-1].ID
		}
	}

	ids := make([]int64, len(top))
	for i, m := range top {
		ids[i] = m.ID
	}
	replies, err := model.Query[models.Message]().WhereIn("parent_id", ids).WhereNull("deleted_at").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	if w.Messages, err = describe(ctx, append(top, replies...)); err != nil {
		return nil, err
	}

	return w, addLinks(ctx, actor.UserID, w.Messages)
}

// Saved returns the IDs of the messages the actor saved in their workspace.
func Saved(ctx context.Context, actor *models.Actor) ([]string, error) {
	ids, err := db.Table("saved_messages").Join("messages", "messages.id", "=", "saved_messages.message_id").
		Join("conversations", "conversations.id", "=", "messages.conversation_id").
		WhereEq("saved_messages.user_id", actor.UserID).WhereEq("conversations.workspace_id", actor.WorkspaceID).
		WhereNull("messages.deleted_at").
		OrderBy("saved_messages.created_at").
		Pluck[int64](ctx, "saved_messages.message_id")
	saved := make([]string, len(ids))
	for i, id := range ids {
		saved[i] = strconv.FormatInt(id, 10)
	}

	return saved, err
}

func quotesFor(ctx context.Context, messages []models.Message) (map[int64]*Quote, error) {
	var ids []int64
	for _, m := range messages {
		if m.ReplyToID != nil {
			ids = append(ids, *m.ReplyToID)
		}
	}
	quotes := map[int64]*Quote{}
	if len(ids) == 0 {
		return quotes, nil
	}
	rows, err := db.Table("messages").WhereIn("id", ids).
		SelectRaw("id, user_id, case when deleted_at is null then left(body, 200) else '' end as body").
		Get[struct {
		ID     int64
		UserID int64
		Body   string
	}](ctx)
	for _, r := range rows {
		quotes[r.ID] = &Quote{ID: strconv.FormatInt(r.ID, 10), UserID: strconv.FormatInt(r.UserID, 10), Text: r.Body}
	}

	return quotes, err
}

func describe(ctx context.Context, messages []models.Message) ([]Item, error) {
	items := make([]Item, len(messages))
	if len(messages) == 0 {
		return items, nil
	}
	ids := make([]int64, len(messages))
	for i, m := range messages {
		ids[i] = m.ID
	}
	rows, err := db.Table("reactions").WhereIn("message_id", ids).OrderBy("created_at").
		Get[struct {
		MessageID int64
		UserID    int64
		Emoji     string
	}](ctx)
	if err != nil {
		return nil, err
	}
	attachments, err := files.ForMessages(ctx, ids)
	if err != nil {
		return nil, err
	}
	quotes, err := quotesFor(ctx, messages)
	if err != nil {
		return nil, err
	}
	reactions := map[int64][]Reaction{}
	for _, r := range rows {
		list := reactions[r.MessageID]
		i := 0
		for i < len(list) && list[i].Emoji != r.Emoji {
			i++
		}
		if i == len(list) {
			list = append(list, Reaction{Emoji: r.Emoji})
		}
		list[i].Users = append(list[i].Users, strconv.FormatInt(r.UserID, 10))
		reactions[r.MessageID] = list
	}

	for i, m := range messages {
		items[i] = Item{
			ID: strconv.FormatInt(m.ID, 10), ConvID: strconv.FormatInt(m.ConversationID, 10), UserID: strconv.FormatInt(m.UserID, 10),
			TS: m.CreatedAt, Text: m.Body, Edited: m.EditedAt != nil, Pinned: m.PinnedAt != nil,
			Reactions: reactions[m.ID], Attachments: attachments[m.ID],
		}
		if items[i].Reactions == nil {
			items[i].Reactions = []Reaction{}
		}
		if items[i].Attachments == nil {
			items[i].Attachments = []files.File{}
		}
		if m.ParentID != nil {
			items[i].ParentID = strconv.FormatInt(*m.ParentID, 10)
		}
		if m.ReplyToID != nil {
			items[i].ReplyTo = quotes[*m.ReplyToID]
		}
	}

	return items, nil
}
