package security

import (
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/services/workspaces"
)

// WorkspaceSwitcher is a workspace as the shell's switcher shows it.
type WorkspaceSwitcher struct {
	models.Workspace
	Initials string `json:"initials"`
	// shortcut: always 0 until messages exist (Task 7), then count unread per workspace.
	Unread int `json:"unread"`
}

// ResolveWorkspace loads the workspace of the {ws} route parameter and the
// signed-in user's membership in it, answering 404 to anyone who isn't a
// member, so a stranger can't tell the workspace exists.
type ResolveWorkspace struct{}

func (ResolveWorkspace) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	ws, _, err := workspaces.Membership(r, r.PathValue("ws"), user.ID)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	all, err := workspaces.ForUser(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	switcher := make([]WorkspaceSwitcher, len(all))
	for i, w := range all {
		switcher[i] = WorkspaceSwitcher{Workspace: w, Initials: w.Initials()}
	}
	inertia.Share(r, "workspace", WorkspaceSwitcher{Workspace: *ws, Initials: ws.Initials()})
	inertia.Share(r, "workspaces", switcher)

	return next(r)
}
