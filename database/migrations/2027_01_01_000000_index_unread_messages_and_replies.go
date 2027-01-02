package migrations

import (
	"context"

	"go.laravel.com/db"
)

func indexUnreadMessagesAndReplies(ctx context.Context) error {
	for _, sql := range []string{
		"create index messages_conversation_id_id_index on messages (conversation_id, id) where parent_id is null",
		"create index messages_parent_id_index on messages (parent_id) where parent_id is not null",
	} {
		if _, err := db.Exec(ctx, sql); err != nil {
			return err
		}
	}

	return nil
}
