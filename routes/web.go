package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/accessprofiles"
	"app/handlers/activity"
	"app/handlers/archives"
	"app/handlers/attachments"
	"app/handlers/auditlogexports"
	"app/handlers/auditlogs"
	"app/handlers/authenticators"
	"app/handlers/avatars"
	"app/handlers/codelogins"
	"app/handlers/codepasswords"
	"app/handlers/codepreviews"
	"app/handlers/codes"
	"app/handlers/conversationmembers"
	"app/handlers/conversationpeople"
	"app/handlers/conversations"
	"app/handlers/dms"
	"app/handlers/dmsearches"
	"app/handlers/drafts"
	"app/handlers/emailconfirmations"
	"app/handlers/employeeblocks"
	"app/handlers/employeecodes"
	"app/handlers/employees"
	"app/handlers/groupmembers"
	"app/handlers/groupmessages"
	"app/handlers/groupmoves"
	"app/handlers/groups"
	"app/handlers/home"
	"app/handlers/invites"
	"app/handlers/languages"
	"app/handlers/loginkeys"
	"app/handlers/logos"
	"app/handlers/mailsettings"
	"app/handlers/memberpasswords"
	"app/handlers/members"
	"app/handlers/memberships"
	"app/handlers/mentionreads"
	"app/handlers/messages"
	"app/handlers/mutes"
	"app/handlers/passwords"
	"app/handlers/people"
	"app/handlers/pins"
	"app/handlers/platformsettings"
	"app/handlers/preferences"
	"app/handlers/profile"
	"app/handlers/reactions"
	"app/handlers/recoverycodes"
	"app/handlers/registrations"
	"app/handlers/savedmessages"
	"app/handlers/search"
	"app/handlers/securitysettings"
	"app/handlers/sessions"
	"app/handlers/setup"
	"app/handlers/setupcodes"
	"app/handlers/setupkeys"
	"app/handlers/sociallogin"
	"app/handlers/threads"
	"app/handlers/uploads"
	"app/handlers/verifications"
	"app/handlers/workspaceadmins"
	"app/handlers/workspaceexports"
	"app/handlers/workspaces"
	"app/handlers/workspacesuspensions"
	"app/security"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Redirect("/", "/login")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login").Middleware(security.Titled("Log in to your workspace"))
		route.Post("/login", sessions.Store)
		route.Get("/login/code", codelogins.Create).Middleware(security.Titled("Log in with an access code"))
		route.Post("/login/code", codelogins.Store)
		route.Post("/login/code/preview", codepreviews.Store)
		route.Get("/login/code/password", codepasswords.Create).Middleware(security.Titled("Create your password"))
		route.Post("/login/code/password", codepasswords.Store)
		route.Get("/signup", registrations.Create).Middleware(security.Titled("Create your account")).
			Middleware(middleware.ThrottlePerMinute(30).WithBucket("invite"))
		route.Post("/signup", registrations.Store).Middleware(middleware.ThrottlePerMinute(5).WithBucket("signup"))
		route.Get("/verify", verifications.Show).Name("two-factor.challenge").Middleware(security.Titled("Check your e-mail"))
		route.Post("/verify", verifications.Store)
		route.Post("/verify/resend", codes.Store)
		route.Get("/auth/{provider}/redirect", sociallogin.Redirect)
		route.Get("/auth/{provider}/callback", sociallogin.Callback)
	})

	route.Get("/logo/{file}", logos.Show)
	route.Put("/language", languages.Update).Middleware(middleware.ThrottlePerMinute(30).WithBucket("language"))

	route.Inertia("/forgot-password", "Auth/Forgot").Middleware(security.Titled("Recover your password"))
	route.Post("/forgot-password", passwords.Store).Middleware(middleware.ThrottlePerMinute(5).WithBucket("forgot-password"))
	route.Get("/reset-password/{token}", passwords.Edit).Name("password.reset").Middleware(security.Titled("Choose a new password"))
	route.Post("/reset-password", passwords.Update)
	route.Get("/invite/{code}", invites.Show).Middleware(security.Titled("Invite")).
		Middleware(middleware.ThrottlePerMinute(30).WithBucket("invite"))

	route.Prefix("/setup").Middleware(middleware.ThrottlePerMinute(60).WithBucket("setup"), security.Setup{}).Group(func(route *routing.Router) {
		route.Get("/", setup.Show).Middleware(security.Titled("Installation"))
		route.Post("/", setup.Store)

		route.Middleware(auth.Authenticate{}, security.RequireSuperadmin{}).Group(func(route *routing.Router) {
			route.Put("/", setup.Update)
			route.Post("/code", setupcodes.Store)
			route.Put("/code", setupcodes.Update)
			route.Post("/key", setupkeys.Store)
		})
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy)
		route.Get("/home", home.Show).Name("home").Middleware(security.Titled("Home"))
		route.Inertia("/join", "Workspaces/Join").Middleware(security.Titled("Join another workspace"))
		route.Post("/invite/{code}", memberships.Store).Middleware(middleware.ThrottlePerMinute(30).WithBucket("invite"))

		route.Prefix("/security").Group(func(route *routing.Router) {
			route.Put("/email", emailconfirmations.Update)
			route.Post("/authenticator", authenticators.Store)
			route.Put("/authenticator", authenticators.Update)
			route.Delete("/authenticator", authenticators.Destroy)
			route.Post("/recovery-codes", recoverycodes.Store)
			route.Post("/key", loginkeys.Store)
			route.Delete("/key", loginkeys.Destroy)
		})

		route.Prefix("/superadmin").Middleware(security.RequireSuperadmin{}).Group(func(route *routing.Router) {
			route.Get("/", workspaces.Index).Middleware(security.Titled("Workspaces"))
			route.Post("/workspaces", workspaces.Store)
			route.Get("/workspaces/export", workspaceexports.Show)
			route.Post("/workspaces/{id}/admins", workspaceadmins.Store)
			route.Delete("/workspaces/{id}/admins", workspaceadmins.Destroy)
			route.Post("/workspaces/{id}/suspension", workspacesuspensions.Store)
			route.Delete("/workspaces/{id}/suspension", workspacesuspensions.Destroy)
			route.Get("/settings", platformsettings.Edit).Middleware(security.Titled("General"))
			route.Put("/settings", platformsettings.Update)
			route.Post("/logo", logos.Store)
			route.Delete("/logo", logos.Destroy)
			route.Put("/mail", mailsettings.Update)
			route.Delete("/mail", mailsettings.Destroy)
			route.Get("/mail", mailsettings.Edit).Middleware(security.Titled("E-mail"))
			route.Get("/security", securitysettings.Edit).Middleware(security.Titled("Security"))
			route.Get("/history", auditlogs.Index).Middleware(security.Titled("History"))
			route.Get("/history/export", auditlogexports.Show)
		})

		route.Prefix("/w/{ws}").Middleware(security.ResolveWorkspace{}).Group(func(route *routing.Router) {
			route.Inertia("/", "Workspaces/Home")
			route.Get("/c/{id}", conversations.Show)
			route.Put("/c/{id}", conversations.Update)
			route.Get("/c/{id}/settings", conversations.Edit)
			route.Post("/c/{id}/messages", messages.Store)
			route.Patch("/messages/{message}", messages.Update)
			route.Delete("/messages/{message}", messages.Destroy)
			route.Post("/messages/{message}/reactions", reactions.Store)
			route.Delete("/messages/{message}/reactions", reactions.Destroy)
			route.Post("/messages/{message}/pin", pins.Store)
			route.Delete("/messages/{message}/pin", pins.Destroy)
			route.Post("/messages/{message}/save", savedmessages.Store)
			route.Delete("/messages/{message}/save", savedmessages.Destroy)
			route.Post("/drafts", drafts.Store)
			route.Post("/c/{id}/members", conversationmembers.Store)
			route.Delete("/c/{id}/members", conversationmembers.Destroy)
			route.Post("/c/{id}/people", conversationpeople.Store)
			route.Post("/c/{id}/mute", mutes.Store)
			route.Delete("/c/{id}/mute", mutes.Destroy)
			route.Post("/c/{id}/archive", archives.Store)
			route.Delete("/c/{id}/archive", archives.Destroy)
			route.Get("/dms", dms.Index)
			route.Get("/dms/search", dmsearches.Index)
			route.Post("/dms", dms.Store)
			route.Inertia("/channels", "Conversations/Index")
			route.Post("/channels", conversations.Store)
			route.Get("/activity", activity.Index)
			route.Post("/mentions/read", mentionreads.Store)
			route.Get("/threads", threads.Index)
			route.Get("/saved", savedmessages.Index)
			route.Get("/drafts", drafts.Index)
			route.Get("/files", attachments.Index)
			route.Get("/files/{id}", attachments.Show)
			route.Post("/uploads", uploads.Store)
			route.Get("/search", search.Index)
			route.Get("/people", people.Index)
			route.Get("/profile", profile.Edit)
			route.Patch("/profile", profile.Update)
			route.Post("/profile/avatar", avatars.Store)
			route.Get("/people/{user}/avatar", avatars.Show)
			route.Get("/preferences", preferences.Edit)
			route.Put("/preferences", preferences.Update)

			route.Prefix("/admin").Middleware(security.RequireAdmin{}).Group(func(route *routing.Router) {
				route.Get("/", members.Index)
				route.Patch("/members/{member}", members.Update)
				route.Delete("/members/{member}", members.Destroy)
				route.Post("/members/{member}/password", memberpasswords.Store)
				route.Post("/invites", invites.Store)
				route.Get("/groups", groups.Index)
				route.Get("/groups/new", groups.Create)
				route.Post("/groups", groups.Store)
				route.Get("/groups/{gid}", groups.Show)
				route.Delete("/groups/{gid}", groups.Destroy)
				route.Post("/groups/{gid}/members", groupmembers.Store)
				route.Delete("/groups/{gid}/members", groupmembers.Destroy)
				route.Post("/groups/{gid}/moves", groupmoves.Store)
				route.Post("/groups/{gid}/messages", groupmessages.Store)
				route.Get("/employees", employees.Index)
				route.Post("/employees", employees.Store)
				route.Post("/employees/{member}/codes", employeecodes.Store)
				route.Post("/employees/{member}/block", employeeblocks.Store)
				route.Delete("/employees/{member}/block", employeeblocks.Destroy)
				route.Get("/roles", accessprofiles.Index)
				route.Put("/roles/{role}", accessprofiles.Update)
			})
		})
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
