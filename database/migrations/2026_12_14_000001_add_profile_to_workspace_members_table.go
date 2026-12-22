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
		table.Timestamp("removed_at").Nullable()
	})
}
