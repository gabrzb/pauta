package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"

	"app/handlers/apichallenges"
	"app/handlers/apicodes"
	"app/handlers/apiconversations"
	"app/handlers/apifiles"
	"app/handlers/apimessages"
	"app/handlers/apireactions"
	"app/handlers/apireads"
	"app/handlers/apiservers"
	"app/handlers/apitokens"
	"app/handlers/apiworkspaces"
	"app/handlers/uploads"
	"app/security"
)

// API serves the desktop and phone apps, under /api/v1.
func API(route *routing.Router, cfg *config.Config) {
	route.Middleware(middleware.ThrottlePerMinute(60).WithBucket("api-login")).Group(func(route *routing.Router) {
		route.Get("/server", apiservers.Show)
		route.Post("/tokens", apitokens.Store)
		route.Post("/codes", apicodes.Store)
		route.Put("/codes/password", apicodes.Update)
		route.Post("/challenges/code", apichallenges.Store)
		route.Put("/challenges", apichallenges.Update)
	})

	route.Middleware(auth.Via(security.TokenUser), middleware.ThrottlePerMinute(600).WithBucket("api")).Group(func(route *routing.Router) {
		route.Delete("/tokens/current", apitokens.Destroy)
		route.Get("/workspaces", apiworkspaces.Index)

		channels := &routing.Channels{}
		Channels(channels)
		route.Post("/broadcasting/auth", channels.Authorize)

		route.Prefix("/w/{ws}").Middleware(security.APIWorkspace{}).Group(func(route *routing.Router) {
			route.Get("/", apiworkspaces.Show)
			route.Get("/c/{id}", apiconversations.Show)
			route.Post("/c/{id}/messages", apimessages.Store)
			route.Patch("/messages/{message}", apimessages.Update)
			route.Delete("/messages/{message}", apimessages.Destroy)
			route.Post("/messages/{message}/reactions", apireactions.Store)
			route.Post("/c/{id}/read", apireads.Store)
			route.Post("/uploads", uploads.Store)
			route.Get("/files/{id}", apifiles.Show)
		})
	})
}
