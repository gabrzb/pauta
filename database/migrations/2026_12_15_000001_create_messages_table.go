package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMessagesTable(ctx context.Context) error {
	return schema.Create(ctx, "messages", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("conversation_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").References("users")
		table.ForeignID("parent_id").Nullable().References("messages").CascadeOnDelete()
		table.Text("body")
		table.Timestamp("edited_at").Nullable()
		table.Timestamp("deleted_at").Nullable()
		table.Timestamp("pinned_at").Nullable()
		table.ForeignID("pinned_by").Nullable().References("users")
		table.String("client_id").Nullable()
		table.Timestamps()

		table.Index("conversation_id", "parent_id", "created_at")
		table.Unique("user_id", "client_id")
	})
}
