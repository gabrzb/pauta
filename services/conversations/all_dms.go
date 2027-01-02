package conversations

import (
	"cmp"
	"context"
	"slices"
	"strconv"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type WorkspaceUnread struct {
	Unread    int `json:"unread"`
	UnreadDMs int `json:"unreadDms"`
}

func UnreadByWorkspace(ctx context.Context, userID int64) (map[int64]WorkspaceUnread, error) {
	rows, err := db.Select[struct {
		WorkspaceID int64
		Unread      int
		UnreadDMs   int `db:"unread_dms"`
	}](ctx, `select c.workspace_id, sum(u.count) as unread, coalesce(sum(u.count) filter (where c.kind <> ?), 0) as unread_dms
		from conversation_members cm join conversations c on c.id = cm.conversation_id
		cross join lateral (select count(*) as count `+unread+`) u
		where cm.user_id = ? and not cm.muted and c.archived_at is null
		group by c.workspace_id`, models.KindChannel, userID)
	counts := make(map[int64]WorkspaceUnread, len(rows))
	for _, r := range rows {
		counts[r.WorkspaceID] = WorkspaceUnread{Unread: r.Unread, UnreadDMs: r.UnreadDMs}
	}

	return counts, err
}

type WorkspaceDMs struct {
	Workspace     string    `json:"workspace"`
	Conversations []Summary `json:"conversations"`
	People        []Person  `json:"people"`
}

// AllDMs lists userID's DMs in every workspace they may use, the latest message first.
//
// shortcut: a handful of queries for each workspace, group them if people come to be in dozens.
func AllDMs(ctx context.Context, userID int64) ([]WorkspaceDMs, error) {
	convs, err := model.Query[models.Conversation]().WhereNe("kind", models.KindChannel).WhereNull("archived_at").
		WhereIn("workspace_id", models.EnterableWorkspaces(userID)).
		WhereIn("id", db.Table("conversation_members").Select("conversation_id").WhereEq("user_id", userID)).Get(ctx)
	if err != nil {
		return nil, err
	}
	byWorkspace := map[int64][]models.Conversation{}
	var ids []int64
	for _, c := range convs {
		byWorkspace[c.WorkspaceID] = append(byWorkspace[c.WorkspaceID], c)
		ids = append(ids, c.WorkspaceID)
	}
	open, err := model.Query[models.Workspace]().WhereIn("id", uniqueIDs(ids)).Get(ctx)
	if err != nil {
		return nil, err
	}

	all := make([]WorkspaceDMs, len(open))
	for i, ws := range open {
		dms, err := summaries(ctx, &models.Actor{UserID: userID, WorkspaceID: ws.ID}, byWorkspace[ws.ID])
		if err != nil {
			return nil, err
		}
		slices.SortFunc(dms, func(a, b Summary) int {
			return cmp.Or(lastAt(b).Compare(lastAt(a)), cmp.Compare(b.ID, a.ID))
		})
		var people []int64
		for _, c := range dms {
			for _, id := range c.Members {
				person, _ := strconv.ParseInt(id, 10, 64)
				people = append(people, person)
			}
		}
		all[i] = WorkspaceDMs{Workspace: ws.Slug, Conversations: dms}
		if all[i].People, err = peopleByID(ctx, ws.ID, people); err != nil {
			return nil, err
		}
	}

	return all, nil
}

func lastAt(s Summary) time.Time {
	if s.LastAt == nil {
		return time.Time{}
	}

	return *s.LastAt
}
