package messaging

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/db"

	"app/models"
)

// Why a message is on the Atividade page.
const (
	KindMention = "mencao"
	KindReply   = "resposta"
)

const (
	// ActivitySize is how many notes the Atividade page lists.
	ActivitySize = 50
	// InboxSize is how many mentions the inbox lists.
	InboxSize = 5
)

// Note is a message of others that calls for the person, from any of their
// workspaces, so it carries its author and place.
type Note struct {
	ID       string    `json:"id"`
	ConvID   string    `json:"convId"`
	ParentID string    `json:"parentId,omitempty"`
	TS       time.Time `json:"ts"`
	Text     string    `json:"text"`
	Kind     string    `json:"kind"`
	// New is whether the person hasn't read it.
	New    bool   `json:"new"`
	Author Author `json:"author"`
	// Workspace is the slug.
	Workspace string `json:"workspace"`
	// Where is "#produto", or empty in a DM.
	Where string `json:"where"`
}

type Author struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Initials string `json:"initials"`
	Avatar   string `json:"avatar"`
}

// isNew tells a message of reached that the person hasn't read: opening the
// conversation, or the thread for a reply, reads it, and so does "Marcar como lidas".
const isNew = `messages.created_at >= cm.joined_at and messages.id > greatest(coalesce(me.read_mention_id, 0),
	coalesce(case when messages.parent_id is null then cm.last_read_message_id else tr.last_read_message_id end, 0))`

// reached is the messages of others in the conversations userID is in, in
// every workspace they may use.
func reached(userID int64) *db.Query {
	return db.Table("messages").
		JoinOn("conversation_members as cm", func(q *db.Query) *db.Query {
			return q.WhereColumn("cm.conversation_id", "=", "messages.conversation_id").WhereEq("cm.user_id", userID)
		}).
		Join("conversations as c", "c.id", "=", "messages.conversation_id").
		Join("users as me", "me.id", "=", "cm.user_id").
		LeftJoinOn("thread_reads as tr", func(q *db.Query) *db.Query {
			return q.WhereColumn("tr.parent_id", "=", "messages.parent_id").WhereColumn("tr.user_id", "=", "cm.user_id")
		}).
		WhereIn("c.workspace_id", models.EnterableWorkspaces(userID)).
		WhereNull("messages.deleted_at").WhereNe("messages.user_id", userID)
}

// mentionsOf is the messages that mention userID: by name, by one of their
// groups or with @canal.
func mentionsOf(userID int64) *db.Query {
	return db.Table("message_mentions").Select("message_id").WhereGroup(func(q *db.Query) *db.Query {
		return q.WhereEq("user_id", userID).
			OrWhereGroup(func(q *db.Query) *db.Query {
				return q.WhereIn("group_id", db.Table("group_members").Select("group_id").WhereEq("user_id", userID))
			}).
			OrWhereEq("kind", models.MentionChannel)
	})
}

// Activity lists, newest first, the messages that mention userID (KindMention),
// reply to a thread they started or answered (KindReply), or both (any other kind).
func Activity(ctx context.Context, userID int64, kind string, limit int) ([]Note, error) {
	mentions, threads := mentionsOf(userID), threadsOf(userID)
	q := reached(userID)
	switch kind {
	case KindMention:
		q = q.WhereIn("messages.id", mentions)
	case KindReply:
		q = q.WhereIn("messages.parent_id", threads).WhereNotIn("messages.id", mentions)
	default:
		q = q.WhereGroup(func(q *db.Query) *db.Query {
			return q.WhereIn("messages.id", mentions).OrWhereGroup(func(q *db.Query) *db.Query {
				return q.WhereIn("messages.parent_id", threads)
			})
		})
	}
	rows, err := q.Join("workspaces as w", "w.id", "=", "c.workspace_id").Join("users as a", "a.id", "=", "messages.user_id").
		Select("messages.id", "messages.conversation_id", "messages.parent_id", "messages.body", "messages.created_at").
		SelectRaw("c.name as channel, w.slug as workspace, a.id as author_id, a.name as author, a.avatar_path").
		SelectRaw("(" + isNew + ") as is_new").
		OrderByDesc("messages.id").Limit(limit).
		Get[struct {
		ID             int64
		ConversationID int64
		ParentID       *int64
		Body           string
		CreatedAt      time.Time
		Channel        *string
		Workspace      string
		AuthorID       int64
		Author         string
		AvatarPath     *string
		IsNew          bool
	}](ctx)
	if err != nil {
		return nil, err
	}
	ids := make([]int64, len(rows))
	for i, r := range rows {
		ids[i] = r.ID
	}
	mentioning, err := mentions.WhereIn("message_id", ids).Pluck[int64](ctx, "message_id")
	if err != nil {
		return nil, err
	}
	mentioned := make(map[int64]bool, len(mentioning))
	for _, id := range mentioning {
		mentioned[id] = true
	}

	notes := make([]Note, len(rows))
	for i, r := range rows {
		notes[i] = Note{
			ID: strconv.FormatInt(r.ID, 10), ConvID: strconv.FormatInt(r.ConversationID, 10),
			TS: r.CreatedAt, Text: r.Body, Kind: KindReply, New: r.IsNew, Workspace: r.Workspace,
			Author: Author{
				ID: strconv.FormatInt(r.AuthorID, 10), Name: r.Author,
				Initials: models.Initials(r.Author), Avatar: models.AvatarVersion(r.AvatarPath),
			},
		}
		if mentioned[r.ID] {
			notes[i].Kind = KindMention
		}
		if r.ParentID != nil {
			notes[i].ParentID = strconv.FormatInt(*r.ParentID, 10)
		}
		if r.Channel != nil {
			notes[i].Where = "#" + *r.Channel
		}
	}

	return notes, nil
}

// NewMentions counts the mentions of userID they haven't read.
func NewMentions(ctx context.Context, userID int64) (int, error) {
	return reached(userID).WhereIn("messages.id", mentionsOf(userID)).WhereRaw(isNew).Count(ctx)
}

// ReadMentions marks the mentions of userID up to message until read. Their
// conversations keep their own unread counts.
func ReadMentions(ctx context.Context, userID, until int64) error {
	_, err := db.Exec(ctx, "update users set read_mention_id = greatest(coalesce(read_mention_id, 0), ?) where id = ?", until, userID)

	return err
}

// ReadThread marks the replies to message parentID, of conversation convID, read by userID.
func ReadThread(ctx context.Context, userID, convID, parentID int64) error {
	_, err := db.Exec(ctx, `insert into thread_reads (user_id, parent_id, last_read_message_id)
		select ?::bigint, parent_id, max(id) from messages where parent_id = ? and conversation_id = ? group by parent_id
		on conflict (user_id, parent_id) do update set last_read_message_id = excluded.last_read_message_id`,
		userID, parentID, convID)

	return err
}
