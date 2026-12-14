package conversations

import (
	"context"
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/events"
	"app/models"
)

// OpenDM returns the actor's DM with userIDs (a group DM when there are
// several), creating it the first time. Without dm_any, the actor only writes
// to people who share a channel with them.
func OpenDM(ctx context.Context, actor *models.Actor, userIDs []int64) (int64, error) {
	others := slices.DeleteFunc(uniqueIDs(userIDs), func(id int64) bool { return id == actor.UserID })
	if len(others) == 0 {
		return 0, auth.DenyAsNotFound()
	}
	active, err := db.Table("workspace_members").WhereEq("workspace_id", actor.WorkspaceID).WhereNull("removed_at").
		WhereIn("user_id", others).Count(ctx)
	if err != nil {
		return 0, err
	}
	if active != len(others) {
		return 0, auth.DenyAsNotFound()
	}
	if !actor.Can(models.PermDMAny) {
		near, err := sharingAChannel(ctx, actor, others)
		if err != nil {
			return 0, err
		}
		if near != len(others) {
			return 0, ErrNoDM
		}
	}

	kind := models.KindDM
	if len(others) > 1 {
		kind = models.KindGroupDM
	}
	everyone := append(others, actor.UserID)

	return db.TransactionValue(ctx, func(ctx context.Context) (int64, error) {
		// Two people opening their DM at once must end up in the same one.
		if _, err := db.Exec(ctx, "select pg_advisory_xact_lock(hashtext(?), ?::int)", "dm", actor.WorkspaceID); err != nil {
			return 0, err
		}
		existing, err := db.Table("conversation_members").
			WhereIn("conversation_id", db.Table("conversations").Select("id").WhereEq("workspace_id", actor.WorkspaceID).WhereEq("kind", kind)).
			Select("conversation_id").GroupBy("conversation_id").
			HavingRaw("count(*) = ? and count(*) filter (where user_id in (?)) = ?", len(everyone), db.In(everyone), len(everyone)).
			Pluck[int64](ctx, "conversation_id")
		if err != nil || len(existing) > 0 {
			return first(existing), err
		}

		conv := models.Conversation{WorkspaceID: actor.WorkspaceID, Kind: kind, CreatedBy: actor.UserID}
		if err := model.Create(ctx, &conv); err != nil {
			return 0, err
		}
		for _, id := range everyone {
			if err := addMember(ctx, &conv, id); err != nil {
				return 0, err
			}
		}

		return conv.ID, event.Dispatch(ctx, events.InboxChanged{UserIDs: others, ConversationID: conv.ID, Mentioned: []string{}})
	})
}

// sharingAChannel counts the people of userIDs who are in some channel with
// the actor.
func sharingAChannel(ctx context.Context, actor *models.Actor, userIDs []int64) (int, error) {
	channels := db.Table("conversation_members").Select("conversation_id").WhereEq("user_id", actor.UserID).
		WhereIn("conversation_id", db.Table("conversations").Select("id").
			WhereEq("workspace_id", actor.WorkspaceID).WhereEq("kind", models.KindChannel))

	return db.Table("conversation_members").WhereIn("conversation_id", channels).WhereIn("user_id", userIDs).
		CountDistinct(ctx, "user_id")
}

func first(ids []int64) int64 {
	if len(ids) == 0 {
		return 0
	}

	return ids[0]
}
