package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	// SetupToken opens /setup on a new install. Empty keeps it closed.
	SetupToken string
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{SetupToken: env.String("SETUP_TOKEN", "")}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
