package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAuthCodesTable(ctx context.Context) error {
	return schema.Create(ctx, "auth_codes", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("purpose")
		table.String("code_hash")
		table.String("device_hash").Nullable()
		table.Integer("attempts").Default(0)
		table.Timestamp("expires_at")
		table.Timestamp("used_at").Nullable()
		table.Timestamp("created_at")

		table.Index("user_id", "purpose")
	})
}
