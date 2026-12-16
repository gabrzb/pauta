package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addSuperadminToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Boolean("superadmin").Default(false)
	})
}
