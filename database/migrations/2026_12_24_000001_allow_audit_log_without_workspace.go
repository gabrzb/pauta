package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func allowAuditLogWithoutWorkspace(ctx context.Context) error {
	return schema.Alter(ctx, "audit_log", func(table *schema.Blueprint) {
		// Null is an action on the platform itself, such as a change to its settings.
		table.BigInteger("workspace_id").Nullable().Change()
	})
}
