package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createWorkspacesTable(ctx context.Context) error {
	return schema.Create(ctx, "workspaces", func(table *schema.Blueprint) {
		table.ID()
		table.String("slug").Unique()
		table.String("name")
		// Whoever signs up with this e-mail domain joins as a member; anyone else as a guest.
		table.String("domain").Default("")
		table.ForeignID("created_by").References("users")
		table.Timestamps()
	})
}
