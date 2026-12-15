package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAccessCodesTable(ctx context.Context) error {
	if err := schema.Alter(ctx, "workspace_members", func(table *schema.Blueprint) {
		table.String("employee_number").Nullable()
		// Where the AT-XXXXX code goes; an employee's users.email is a placeholder.
		table.String("contact_email").Nullable()
		table.String("access_state").Default("ativo")
		table.Timestamp("blocked_at").Nullable()

		table.Unique("workspace_id", "employee_number")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "access_codes", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("workspace_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		// An HMAC of the code alone: the login form asks for nothing else.
		table.String("code_hash").Unique()
		table.String("sent_via")
		table.Timestamp("expires_at")
		table.Timestamp("used_at").Nullable()
		table.Timestamp("created_at")

		table.Index("workspace_id", "user_id")
	})
}
