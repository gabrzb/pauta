package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTrustedDevicesTable(ctx context.Context) error {
	return schema.Create(ctx, "trusted_devices", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("device_hash")
		table.Timestamp("last_used_at")
		table.Timestamp("created_at")

		table.Unique("user_id", "device_hash")
	})
}
