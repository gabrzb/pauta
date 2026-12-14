package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/head"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/accessprofiles"
	"app/handlers/archives"
	"app/handlers/codes"
	"app/handlers/conversationmembers"
	"app/handlers/conversations"
	"app/handlers/dms"
	"app/handlers/drafts"
	"app/handlers/invites"
	"app/handlers/memberpasswords"
	"app/handlers/members"
	"app/handlers/memberships"
	"app/handlers/messages"
	"app/handlers/mutes"
	"app/handlers/passwords"
	"app/handlers/pins"
	"app/handlers/profile"
	"app/handlers/reactions"
	"app/handlers/registrations"
	"app/handlers/savedmessages"
	"app/handlers/sessions"
	"app/handlers/sociallogin"
	"app/handlers/verifications"
	"app/handlers/workspaces"
	"app/security"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Redirect("/", "/entrar")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/entrar", sessions.Create).Name("login").WithHead(head.Head{Title: "Entrar no seu workspace"})
		route.Post("/entrar", sessions.Store)
		route.Inertia("/entrar/codigo", "Auth/CodeLogin").WithHead(head.Head{Title: "Entrar com código de acesso"})
		route.Inertia("/cadastro", "Auth/Signup").WithHead(head.Head{Title: "Criar sua conta"})
		route.Post("/cadastro", registrations.Store).Middleware(middleware.ThrottlePerMinute(5).WithBucket("cadastro"))
		route.Get("/verificar", verifications.Show).WithHead(head.Head{Title: "Confira seu e-mail"})
		route.Post("/verificar", verifications.Store)
		route.Post("/verificar/reenviar", codes.Store)
		route.Get("/auth/{provider}/redirect", sociallogin.Redirect)
		route.Get("/auth/{provider}/callback", sociallogin.Callback)
	})

	// Open to a logged-in user too, who keeps their session after the reset.
	route.Inertia("/recuperar-senha", "Auth/Forgot").WithHead(head.Head{Title: "Recuperar senha"})
	route.Post("/recuperar-senha", passwords.Store).Middleware(middleware.ThrottlePerMinute(5).WithBucket("recuperar-senha"))
	route.Get("/redefinir-senha/{token}", passwords.Edit).Name("password.reset").WithHead(head.Head{Title: "Escolha uma nova senha"})
	route.Post("/redefinir-senha", passwords.Update)
	route.Get("/convite/{code}", invites.Show).WithHead(head.Head{Title: "Convite"}).
		Middleware(middleware.ThrottlePerMinute(30).WithBucket("convite"))

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/sair", sessions.Destroy)
		route.Inertia("/onboarding/workspace", "Workspaces/Create").Name("home").WithHead(head.Head{Title: "Criar workspace"})
		route.Post("/onboarding/workspace", workspaces.Store)
		route.Post("/convite/{code}", memberships.Store).Middleware(middleware.ThrottlePerMinute(30).WithBucket("convite"))

		route.Prefix("/w/{ws}").Middleware(security.ResolveWorkspace{}).Group(func(route *routing.Router) {
			route.Inertia("/", "Workspaces/Home")
			route.Get("/c/{id}", conversations.Show)
			route.Put("/c/{id}", conversations.Update)
			route.Get("/c/{id}/configuracoes", conversations.Edit)
			route.Post("/c/{id}/mensagens", messages.Store)
			route.Patch("/mensagens/{message}", messages.Update)
			route.Delete("/mensagens/{message}", messages.Destroy)
			route.Post("/mensagens/{message}/reacoes", reactions.Store)
			route.Post("/mensagens/{message}/fixada", pins.Store)
			route.Delete("/mensagens/{message}/fixada", pins.Destroy)
			route.Post("/mensagens/{message}/salva", savedmessages.Store)
			route.Delete("/mensagens/{message}/salva", savedmessages.Destroy)
			route.Post("/rascunhos", drafts.Store)
			route.Post("/c/{id}/membros", conversationmembers.Store)
			route.Delete("/c/{id}/membros", conversationmembers.Destroy)
			route.Post("/c/{id}/silencio", mutes.Store)
			route.Delete("/c/{id}/silencio", mutes.Destroy)
			route.Post("/c/{id}/arquivo", archives.Store)
			route.Delete("/c/{id}/arquivo", archives.Destroy)
			route.Inertia("/dms", "Conversations/Dms")
			route.Post("/dms", dms.Store)
			route.Inertia("/canais", "Conversations/Index")
			route.Post("/canais", conversations.Store)
			route.Inertia("/atividade", "Messaging/Activity")
			route.Inertia("/threads", "Messaging/Threads")
			route.Inertia("/salvos", "Messaging/Saved")
			route.Inertia("/rascunhos", "Messaging/Drafts")
			route.Inertia("/arquivos", "Files/Index")
			route.Inertia("/pessoas", "People/Index")
			route.Get("/perfil", profile.Edit)
			route.Patch("/perfil", profile.Update)
			route.Inertia("/preferencias", "Notifications/Preferences")

			route.Prefix("/admin").Middleware(security.RequireAdmin{}).Group(func(route *routing.Router) {
				route.Get("/", members.Index)
				route.Patch("/membros/{member}", members.Update)
				route.Delete("/membros/{member}", members.Destroy)
				route.Post("/membros/{member}/senha", memberpasswords.Store)
				route.Post("/convites", invites.Store)
				route.Inertia("/grupos", "Groups/Index")
				route.Inertia("/grupos/novo", "Groups/Create")
				route.Inertia("/grupos/{gid}", "Groups/Show")
				route.Inertia("/funcionarios", "People/Employees")
				route.Get("/perfis", accessprofiles.Index)
				route.Put("/perfis/{role}", accessprofiles.Update)
			})
		})
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
