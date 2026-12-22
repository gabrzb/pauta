package migrations

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// An install that already has a superadmin was set up by hand: its /setup stays closed.
func addSetUpAtToSettingsTable(ctx context.Context) error {
	err := schema.Alter(ctx, "settings", func(table *schema.Blueprint) {
		table.Timestamp("set_up_at").Nullable()
	})
	if err != nil {
		return err
	}
	running, err := db.Table("users").WhereEq("superadmin", true).Exists(ctx)
	if err != nil || !running {
		return err
	}
	_, err = db.Table("settings").Update(ctx, db.Values{"set_up_at": date.Now(ctx)})

	return err
}
