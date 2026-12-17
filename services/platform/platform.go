// Package platform holds what a superadmin sets for every workspace, and the
// record of administrative actions.
package platform

import (
	"context"

	"go.laravel.com/model"

	"app/models"
)

// Settings returns the platform's settings.
func Settings(ctx context.Context) (*models.Settings, error) {
	settings, err := model.Query[models.Settings]().First(ctx)

	return &settings, err
}
