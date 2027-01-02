package platform

import (
	"context"
	"path"
	"reflect"

	laravel "go.laravel.com"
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

var saved = laravel.Once(func(ctx context.Context) (models.Settings, error) {
	return model.Query[models.Settings]().First(ctx)
})

// Settings are read once for each request or job.
func Settings(ctx context.Context) (*models.Settings, error) {
	settings, err := saved(ctx)

	return &settings, err
}

func Name(ctx context.Context, settings *models.Settings) string {
	if settings.Name != nil {
		return *settings.Name
	}

	return config.From(ctx).App.Name
}

func LogoPath(settings *models.Settings) string {
	if settings.LogoPath == nil {
		return ""
	}

	return "/logo/" + path.Base(*settings.LogoPath)
}

// Brand is how an e-mail to user looks, in their language. A nil user is somebody without an account.
func Brand(ctx context.Context, user *models.User) (mails.Brand, error) {
	settings, err := Settings(ctx)
	if err != nil {
		return mails.Brand{}, err
	}
	brand := mails.Brand{Name: Name(ctx, settings), Language: settings.Language}
	if user != nil && user.Language != nil {
		brand.Language = *user.Language
	}
	if logo := LogoPath(settings); logo != "" {
		brand.Logo = urls.To(ctx, logo)
	} else if brand.Name == "Pauta" {
		// Mail clients don't show SVG.
		brand.Logo = urls.To(ctx, "/email-logo.png")
	}

	return brand, nil
}

type General struct {
	Name       string `json:"name"`
	Language   string `json:"language"`
	InviteOnly bool   `json:"invite_only"`
	MaxFileMB  int    `json:"max_file_mb"`
	InviteDays int    `json:"invite_days"`
	CodeDays   int    `json:"code_days"`
	StorageGB  *int   `json:"storage_gb"`
}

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
		change("language", settings.Language, general.Language)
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

func record(ctx context.Context, userID int64, action string, data map[string]any) error {
	return access.Audit(ctx, &models.Actor{UserID: userID}, action, "settings", 0, data)
}
