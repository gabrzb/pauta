package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"

	"app/handlers/apiservers"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Middleware(middleware.ThrottlePerMinute(60).WithBucket("api")).Get("/server", apiservers.Show)
}
