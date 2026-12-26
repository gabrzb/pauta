package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addLanguages(ctx context.Context) error {
	if err := schema.Alter(ctx, "settings", func(table *schema.Blueprint) {
		table.String("language").Default("pt")
	}); err != nil {
		return err
	}

	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("language").Nullable()
	})
}
