package messaging

import (
	"context"
	"slices"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services/conversations"
	"app/services/files"
)

const PageSize = 50

const MaxWindow = 500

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
	Links       []Linked     `json:"links,omitempty"`
	ClientID    *string      `json:"clientId,omitempty"`
	Thread      *Thread      `json:"thread,omitempty"`
}

// Thread sums up a message's replies; the replies themselves come only for the open thread.
type Thread struct {
	Replies int       `json:"replies"`
	Users   []string  `json:"users"`
	Last    time.Time `json:"last"`
}

type Quote struct {
	ID     string `json:"id"`
	UserID string `json:"userId"`
	Text   string `json:"text"`
}

type Reaction struct {
	Emoji string   `json:"emoji"`
	Users []string `json:"users"`
}

type Window struct {
	Messages []Item
	Older    int64
	Newer    bool
}

func Page(ctx context.Context, actor *models.Actor, convID, from int64) (*Window, error) {
	conv, err := conversations.Member(ctx, actor, convID)
	if err != nil {
		return nil, err
	}
	w, rows, err := window(ctx, actor, from, func() *model.Builder[models.Message] {
		return model.Query[models.Message]().WhereEq("conversation_id", conv.ID).WhereNull("parent_id").WhereNull("deleted_at")
	})
	if err != nil {
		return nil, err
	}

	return w, addThreads(ctx, conv.ID, rows, w.Messages)
}

func Replies(ctx context.Context, actor *models.Actor, convID, parentID, from int64) (*Window, error) {
	conv, err := conversations.Member(ctx, actor, convID)
	if err != nil {
		return nil, err
	}
	w, _, err := window(ctx, actor, from, func() *model.Builder[models.Message] {
		return model.Query[models.Message]().WhereEq("conversation_id", conv.ID).WhereEq("parent_id", parentID).WhereNull("deleted_at")
	})

	return w, err
}

func window(ctx context.Context, actor *models.Actor, from int64, query func() *model.Builder[models.Message]) (*Window, []models.Message, error) {
	rows, err := query().OrderByDesc("id").Limit(PageSize).Get(ctx)
	if err != nil {
		return nil, nil, err
	}
	slices.Reverse(rows)

	w := &Window{}
	if from > 0 && len(rows) > 0 && from < rows[0].ID {
		if rows, err = query().WhereGe("id", from).OrderBy("id").Limit(MaxWindow + 1).Get(ctx); err != nil {
			return nil, nil, err
		}
		if len(rows) > MaxWindow {
			rows, w.Newer = rows[:MaxWindow], true
		}
	}
	if len(rows) > 0 {
		before, err := query().WhereLt("id", rows[0].ID).OrderByDesc("id").Limit(PageSize).Get(ctx)
		if err != nil {
			return nil, nil, err
		}
		if len(before) > 0 {
			w.Older = before[len(before)-1].ID
		}
	}
	if w.Messages, err = describe(ctx, rows); err != nil {
		return nil, nil, err
	}

	return w, rows, addLinks(ctx, actor.UserID, w.Messages)
}

func addThreads(ctx context.Context, convID int64, roots []models.Message, items []Item) error {
	rows, err := db.Table("messages").WhereEq("conversation_id", convID).WhereIn("parent_id", ids(roots)).WhereNull("deleted_at").
		SelectRaw("parent_id, user_id, count(*) as replies, max(created_at) as last").
		GroupBy("parent_id", "user_id").OrderByRaw("min(id)").
		Get[struct {
		ParentID int64
		UserID   int64
		Replies  int
		Last     time.Time
	}](ctx)
	if err != nil {
		return err
	}
	threads := map[int64]*Thread{}
	for _, r := range rows {
		t := threads[r.ParentID]
		if t == nil {
			t = &Thread{}
			threads[r.ParentID] = t
		}
		t.Replies += r.Replies
		if len(t.Users) < 3 {
			t.Users = append(t.Users, models.IDString(r.UserID))
		}
		if r.Last.After(t.Last) {
			t.Last = r.Last
		}
	}
	for i, m := range roots {
		items[i].Thread = threads[m.ID]
	}

	return nil
}

func Saved(ctx context.Context, actor *models.Actor) ([]string, error) {
	ids, err := db.Table("saved_messages").Join("messages", "messages.id", "=", "saved_messages.message_id").
		WhereEq("saved_messages.user_id", actor.UserID).WhereIn("messages.conversation_id", conversations.ReadableBy(actor)).
		WhereNull("messages.deleted_at").
		OrderBy("saved_messages.created_at").
		Pluck[int64](ctx, "saved_messages.message_id")
	saved := make([]string, len(ids))
	for i, id := range ids {
		saved[i] = models.IDString(id)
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
		quotes[r.ID] = &Quote{ID: models.IDString(r.ID), UserID: models.IDString(r.UserID), Text: r.Body}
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
		list[i].Users = append(list[i].Users, models.IDString(r.UserID))
		reactions[r.MessageID] = list
	}

	for i, m := range messages {
		items[i] = Item{
			ID: models.IDString(m.ID), ConvID: models.IDString(m.ConversationID), UserID: models.IDString(m.UserID),
			TS: m.CreatedAt, Text: m.Body, Edited: m.EditedAt != nil, Pinned: m.PinnedAt != nil,
			Reactions: reactions[m.ID], Attachments: attachments[m.ID], ClientID: m.ClientID,
		}
		if items[i].Reactions == nil {
			items[i].Reactions = []Reaction{}
		}
		if items[i].Attachments == nil {
			items[i].Attachments = []files.File{}
		}
		if m.ParentID != nil {
			items[i].ParentID = models.IDString(*m.ParentID)
		}
		if m.ReplyToID != nil {
			items[i].ReplyTo = quotes[*m.ReplyToID]
		}
	}

	return items, nil
}
