// Package platform holds what a superadmin sets for every workspace, and the
// record of administrative actions.
package platform

import (
	"context"
	"path"
	"reflect"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/urls"

	"app/mails"
	"app/models"
	"app/policies"
	"app/services/access"
)

// Settings returns the platform's settings.
func Settings(ctx context.Context) (*models.Settings, error) {
	settings, err := model.Query[models.Settings]().First(ctx)

	return &settings, err
}

// Name is what the platform goes by.
func Name(ctx context.Context, settings *models.Settings) string {
	if settings.Name != nil {
		return *settings.Name
	}

	return config.From(ctx).App.Name
}

// LogoPath is the address of the logo inside the application, or "" for the
// built-in one. It changes with the logo, so browsers may keep it.
func LogoPath(settings *models.Settings) string {
	if settings.LogoPath == nil {
		return ""
	}

	return "/logo/" + path.Base(*settings.LogoPath)
}

// Brand is the platform's name and logo, as its e-mails show them.
func Brand(ctx context.Context) (mails.Brand, error) {
	settings, err := Settings(ctx)
	if err != nil {
		return mails.Brand{}, err
	}
	brand := mails.Brand{Name: Name(ctx, settings)}
	if logo := LogoPath(settings); logo != "" {
		brand.Logo = urls.To(ctx, logo)
	}

	return brand, nil
}

// General is what the "Geral" page saves.
type General struct {
	Name       string
	InviteOnly bool
	MaxFileMB  int
	InviteDays int
	CodeDays   int
	StorageGB  *int
}

// SaveGeneral changes the settings and records the ones that really changed.
func SaveGeneral(ctx context.Context, user *models.User, general General) error {
	if err := auth.AuthorizeFor(ctx, user, policies.ManageWorkspaces()); err != nil {
		return err
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		settings, err := model.Query[models.Settings]().LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		changes, values := map[string]any{}, db.Values{}
		change := func(column string, from, to any) {
			if !reflect.DeepEqual(from, to) {
				changes[column], values[column] = to, to
			}
		}
		change("name", Name(ctx, &settings), general.Name)
		change("invite_only", settings.InviteOnly, general.InviteOnly)
		change("max_file_mb", settings.MaxFileMB, general.MaxFileMB)
		change("invite_days", settings.InviteDays, general.InviteDays)
		change("code_days", settings.CodeDays, general.CodeDays)
		change("storage_gb", settings.StorageGB, general.StorageGB)
		if len(changes) == 0 {
			return nil
		}
		if err := model.Update(ctx, &settings, values); err != nil {
			return err
		}

		return record(ctx, user.ID, "settings.updated", changes)
	})
}

// record tells the history about a change to the platform itself.
func record(ctx context.Context, userID int64, action string, data map[string]any) error {
	return access.Audit(ctx, &models.Actor{UserID: userID}, action, "settings", 0, data)
}
