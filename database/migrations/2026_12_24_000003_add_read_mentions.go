package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func addReadMentions(ctx context.Context) error {
	if err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.BigInteger("read_mention_id").Nullable()
	}); err != nil {
		return err
	}
	if err := schema.Create(ctx, "thread_reads", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("parent_id").References("messages").CascadeOnDelete()
		table.BigInteger("last_read_message_id")
		table.Unique("user_id", "parent_id")
	}); err != nil {
		return err
	}
	// The mentions from before the inbox existed don't all come back as new.
	_, err := db.Exec(ctx, "update users set read_mention_id = (select max(id) from messages)")

	return err
}
