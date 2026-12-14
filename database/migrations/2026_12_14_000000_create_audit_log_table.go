package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAuditLogTable(ctx context.Context) error {
	return schema.Create(ctx, "audit_log", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("workspace_id").Constrained().CascadeOnDelete()
		// Kept when the admin's account goes, so the record survives them.
		table.ForeignID("actor_id").Nullable().References("users").NullOnDelete()
		table.String("action")
		table.String("target_type")
		table.BigInteger("target_id")
		table.JSONB("data")
		table.Timestamp("created_at")

		table.Index("workspace_id", "created_at")
	})
}
