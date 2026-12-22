package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func allowAuditLogWithoutWorkspace(ctx context.Context) error {
	return schema.Alter(ctx, "audit_log", func(table *schema.Blueprint) {
		table.BigInteger("workspace_id").Nullable().Change()
	})
}
