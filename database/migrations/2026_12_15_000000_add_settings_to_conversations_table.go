package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addSettingsToConversationsTable(ctx context.Context) error {
	if err := schema.Alter(ctx, "conversations", func(table *schema.Blueprint) {
		table.Text("description").Default("")
		table.Boolean("private").Default(false)
		table.Timestamp("archived_at").Nullable()
	}); err != nil {
		return err
	}

	return schema.Alter(ctx, "conversation_members", func(table *schema.Blueprint) {
		// No foreign key: a deleted message shouldn't move what the member has read.
		table.ForeignID("last_read_message_id").Nullable()
		table.Boolean("muted").Default(false)
	})
}
