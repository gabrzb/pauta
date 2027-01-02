package notifications

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/urls"

	"app/mails"
	"app/models"
	"app/services/messaging"
	"app/services/platform"
)

func Save(ctx context.Context, user *models.User, p models.Preferences) error {
	return model.Update(ctx, user, db.Values{"preferences": db.NewJSON(p)})
}

const DigestAfter = time.Hour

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

type SendDigests struct{}

// Two at once would send the same digest twice: the schedule only keeps it from being queued twice.
func (SendDigests) JobOptions() queue.Options {
	return queue.Options{UniqueFor: time.Hour}
}

func (SendDigests) Handle(ctx context.Context) error {
	now := date.Now(ctx)
	rows, err := db.Select[pending](ctx, `select me.id as user_id, messages.id as message_id, w.slug as workspace,
			c.id as conversation, c.kind, c.name as channel, a.name as author, messages.body
		from users me
		join conversation_members cm on cm.user_id = me.id
		join conversations c on c.id = cm.conversation_id
		join workspace_members wm on wm.workspace_id = c.workspace_id and wm.user_id = me.id
			and wm.removed_at is null and wm.access_state = ?
		join workspaces w on w.id = c.workspace_id and w.suspended_at is null
		join messages on messages.conversation_id = c.id
		left join thread_reads tr on tr.parent_id = messages.parent_id and tr.user_id = me.id
		join users a on a.id = messages.user_id
		where me.preferences->>'email' = 'true'
			and messages.id > coalesce(me.digested_message_id, 0)
			and `+messaging.IsNew+`
			and messages.created_at <= ? and messages.deleted_at is null and messages.user_id <> me.id
			and exists (select 1 from message_mentions mm where mm.message_id = messages.id and (mm.user_id = me.id
				or mm.kind = ? or mm.group_id in (select group_id from group_members where user_id = me.id)))
		order by me.id, messages.id`,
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

	brand, err := platform.Brand(ctx, &user)
	if err != nil {
		return err
	}
	m := mails.Digest{Brand: brand, Total: len(list), More: max(len(list)-digestLimit, 0)}
	for _, p := range list[:min(len(list), digestLimit)] {
		where := brand.T("a direct conversation")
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
