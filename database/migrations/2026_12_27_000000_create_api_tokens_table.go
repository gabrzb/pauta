package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAPITokensTable(ctx context.Context) error {
	return schema.Create(ctx, "api_tokens", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("token_hash").Unique()
		table.BigInteger("session_epoch")
		table.Timestamp("last_used_at")
		table.Timestamp("created_at")
	})
}
