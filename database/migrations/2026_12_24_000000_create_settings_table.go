package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// createSettingsTable makes the platform's settings, always a single row.
func createSettingsTable(ctx context.Context) error {
	err := schema.Create(ctx, "settings", func(table *schema.Blueprint) {
		table.ID()
		// Null uses APP_NAME and the built-in logo.
		table.String("name").Nullable()
		table.String("logo_path").Nullable()
		table.Boolean("invite_only").Default(false)
		table.Integer("max_file_mb").Default(25)
		table.Integer("invite_days").Default(7)
		table.Integer("code_days").Default(7)
		// Null is no limit.
		table.Integer("storage_gb").Nullable()
		// Null sends through the server in .env.
		table.String("mail_host").Nullable()
		table.Integer("mail_port").Default(587)
		table.String("mail_username").Nullable()
		table.Text("mail_password").Nullable()
		table.String("mail_from").Nullable()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return db.Table("settings").Insert(ctx, db.Values{"invite_only": false})
}
