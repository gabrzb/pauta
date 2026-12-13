package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/head"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/sessions"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Redirect("/", "/entrar")

	route.Inertia("/entrar", "Auth/Login").Name("login").WithHead(head.Head{Title: "Entrar no seu workspace"})
	route.Inertia("/entrar/codigo", "Auth/CodeLogin").WithHead(head.Head{Title: "Entrar com código de acesso"})
	route.Inertia("/cadastro", "Auth/Signup").WithHead(head.Head{Title: "Criar sua conta"})
	route.Inertia("/verificar", "Auth/Verify").WithHead(head.Head{Title: "Confira seu e-mail"})
	route.Inertia("/recuperar-senha", "Auth/Forgot").WithHead(head.Head{Title: "Recuperar senha"})
	route.Inertia("/convite/{code}", "Workspaces/Invite").WithHead(head.Head{Title: "Convite"})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/sair", sessions.Destroy)
		route.Inertia("/onboarding/workspace", "Workspaces/Create").WithHead(head.Head{Title: "Criar workspace"})

		route.Prefix("/w/{ws}").Group(func(route *routing.Router) {
			route.Inertia("/", "Workspaces/Home")
			route.Inertia("/c/{id}", "Conversations/Show")
			route.Inertia("/c/{id}/configuracoes", "Conversations/Settings")
			route.Inertia("/dms", "Conversations/Dms")
			route.Inertia("/canais", "Conversations/Index")
			route.Inertia("/atividade", "Messaging/Activity")
			route.Inertia("/threads", "Messaging/Threads")
			route.Inertia("/salvos", "Messaging/Saved")
			route.Inertia("/rascunhos", "Messaging/Drafts")
			route.Inertia("/arquivos", "Files/Index")
			route.Inertia("/pessoas", "People/Index")
			route.Inertia("/perfil", "People/Profile")
			route.Inertia("/preferencias", "Notifications/Preferences")

			route.Prefix("/admin").Group(func(route *routing.Router) {
				route.Inertia("/", "People/Members")
				route.Inertia("/grupos", "Groups/Index")
				route.Inertia("/grupos/novo", "Groups/Create")
				route.Inertia("/grupos/{gid}", "Groups/Show")
				route.Inertia("/funcionarios", "People/Employees")
				route.Inertia("/perfis", "Access/Profiles")
			})
		})
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
