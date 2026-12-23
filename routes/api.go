package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"

	"app/handlers/apiservers"
)

// API serves the desktop and phone app before it opens the site, under /api/v1.
func API(route *routing.Router, cfg *config.Config) {
	route.Middleware(middleware.ThrottlePerMinute(60).WithBucket("api")).Get("/server", apiservers.Show)
}
