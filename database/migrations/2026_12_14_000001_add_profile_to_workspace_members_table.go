package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addProfileToWorkspaceMembersTable(ctx context.Context) error {
	return schema.Alter(ctx, "workspace_members", func(table *schema.Blueprint) {
		table.String("title").Default("")
		table.String("status").Default("")
		table.Timestamp("last_seen_at").Nullable()
		// A removed member keeps the row: the audit log points at it, and a new invite restores it.
		table.Timestamp("removed_at").Nullable()
	})
}
