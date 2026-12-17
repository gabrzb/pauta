package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addSuspendedAtToWorkspacesTable(ctx context.Context) error {
	return schema.Alter(ctx, "workspaces", func(table *schema.Blueprint) {
		table.Timestamp("suspended_at").Nullable()
	})
}
