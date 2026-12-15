package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createConversationMembersTable(ctx context.Context) error {
	return schema.Create(ctx, "conversation_members", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("conversation_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Timestamp("joined_at")

		table.Unique("conversation_id", "user_id")
		table.Index("user_id")
	})
}
