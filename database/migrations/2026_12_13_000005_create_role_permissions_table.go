package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createRolePermissionsTable(ctx context.Context) error {
	return schema.Create(ctx, "role_permissions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("workspace_id").Constrained().CascadeOnDelete()
		table.String("role")
		table.String("permission")
		table.Boolean("allowed")

		table.Unique("workspace_id", "role", "permission")
	})
}
