// Package notifications keeps each person's preferences and e-mails the
// digest of the mentions they haven't read.
package notifications

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/urls"

	"app/mails"
	"app/models"
	"app/services/platform"
)

// Save stores user's preferences.
func Save(ctx context.Context, user *models.User, p models.Preferences) error {
	return model.Update(ctx, user, db.Values{"preferences": db.NewJSON(p)})
}

// DigestAfter is how long a mention waits unread before the digest carries it.
const DigestAfter = time.Hour

// digestLimit is how many mentions one e-mail lists; the rest only count.
const digestLimit = 20

type pending struct {
	UserID       int64
	MessageID    int64
	Workspace    string
	Conversation int64
	Kind         models.ConversationKind
	Channel      *string
	Author       string
	Body         string
}

// SendDigests e-mails, to whoever asked for the digest, the mentions they
// haven't read an hour after they came. Only conversations they are still in,
// of workspaces they may still use, count, and each mention goes out once.
// Someone in their quiet hours gets theirs on the first run after.
type SendDigests struct{}

func (SendDigests) Handle(ctx context.Context) error {
	now := date.Now(ctx)
	rows, err := db.Select[pending](ctx, `select u.id as user_id, m.id as message_id, w.slug as workspace,
			c.id as conversation, c.kind, c.name as channel, a.name as author, m.body
		from users u
		join conversation_members cm on cm.user_id = u.id
		join conversations c on c.id = cm.conversation_id
		join workspace_members wm on wm.workspace_id = c.workspace_id and wm.user_id = u.id
			and wm.removed_at is null and wm.access_state = ?
		join workspaces w on w.id = c.workspace_id and w.suspended_at is null
		join messages m on m.conversation_id = c.id
		join users a on a.id = m.user_id
		where u.preferences->>'email' = 'true'
			and m.id > coalesce(u.digested_message_id, 0)
			and m.id > coalesce(cm.last_read_message_id, 0)
			and m.created_at <= ? and m.deleted_at is null and m.user_id <> u.id
			and exists (select 1 from message_mentions mm where mm.message_id = m.id and (mm.user_id = u.id
				or mm.kind = ? or mm.group_id in (select group_id from group_members where user_id = u.id)))
		order by u.id, m.id`,
		models.AccessActive, now.Add(-DigestAfter), models.MentionChannel)
	if err != nil {
		return err
	}

	for len(rows) > 0 {
		n := 1
		for n < len(rows) && rows[n].UserID == rows[0].UserID {
			n++
		}
		if err := digest(ctx, now, rows[:n]); err != nil {
			return err
		}
		rows = rows[n:]
	}

	return nil
}

func digest(ctx context.Context, now time.Time, list []pending) error {
	user, err := model.Find[models.User](ctx, list[0].UserID)
	if err != nil {
		return err
	}
	if user.Prefs().Quiet(now) {
		return nil
	}

	brand, err := platform.Brand(ctx)
	if err != nil {
		return err
	}
	m := mails.Digest{Brand: brand, Total: len(list), More: max(len(list)-digestLimit, 0)}
	for _, p := range list[:min(len(list), digestLimit)] {
		where := "uma conversa direta"
		if p.Kind == models.KindChannel && p.Channel != nil {
			where = "#" + *p.Channel
		}
		m.Mentions = append(m.Mentions, mails.Mention{
			Author: p.Author, Where: where, Body: p.Body,
			Link: urls.To(ctx, fmt.Sprintf("/w/%s/c/%d", p.Workspace, p.Conversation)),
		})
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Update(ctx, &user, db.Values{"digested_message_id": list[len(list)-1].MessageID}); err != nil {
			return err
		}

		return mail.To(&user).Queue(ctx, m)
	})
}
