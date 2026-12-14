package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createMessageExtrasTables(ctx context.Context) error {
	if err := schema.Create(ctx, "message_mentions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("message_id").Constrained().CascadeOnDelete()
		table.String("kind")
		table.ForeignID("user_id").Nullable().Constrained().CascadeOnDelete()
		// Groups arrive with Task 10, which adds the foreign key.
		table.ForeignID("group_id").Nullable()

		table.Index("message_id")
		table.Index("user_id")
	}); err != nil {
		return err
	}
	if err := schema.Create(ctx, "reactions", func(table *schema.Blueprint) {
		table.ForeignID("message_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("emoji")
		table.Timestamp("created_at")

		table.Unique("message_id", "user_id", "emoji")
	}); err != nil {
		return err
	}
	if err := schema.Create(ctx, "saved_messages", func(table *schema.Blueprint) {
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("message_id").Constrained().CascadeOnDelete()
		table.Timestamp("created_at")

		table.Unique("user_id", "message_id")
	}); err != nil {
		return err
	}
	if err := schema.Create(ctx, "drafts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("conversation_id").Constrained().CascadeOnDelete()
		table.ForeignID("parent_id").Nullable().References("messages").CascadeOnDelete()
		table.Text("body")
		table.Timestamp("updated_at")
	}); err != nil {
		return err
	}

	// One draft per conversation and thread: a conversation's own draft has no parent.
	_, err := db.Exec(ctx, "create unique index drafts_user_conversation_parent_unique on drafts (user_id, conversation_id, parent_id) nulls not distinct")

	return err
}
