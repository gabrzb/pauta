package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createSettingsTable(ctx context.Context) error {
	err := schema.Create(ctx, "settings", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Nullable()
		table.String("logo_path").Nullable()
		table.Boolean("invite_only").Default(false)
		table.Integer("max_file_mb").Default(25)
		table.Integer("invite_days").Default(7)
		table.Integer("code_days").Default(7)
		table.Integer("storage_gb").Nullable()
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
