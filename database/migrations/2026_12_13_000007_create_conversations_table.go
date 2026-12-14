package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createConversationsTable(ctx context.Context) error {
	return schema.Create(ctx, "conversations", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("workspace_id").Constrained().CascadeOnDelete()
		table.String("kind")
		// Null for DMs; Postgres lets many NULLs share the unique index.
		table.String("name").Nullable()
		table.String("topic").Default("")
		table.ForeignID("created_by").References("users")
		table.Timestamps()

		table.Unique("workspace_id", "name")
	})
}
