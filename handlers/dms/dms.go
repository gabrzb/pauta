// Package dms lists the DMs of every workspace of a person, and opens a DM or
// group DM with other people of the workspace.
package dms

import (
	"context"
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/security"
	"app/services/conversations"
)

type NewDM struct {
	UserIDs []int64 `json:"user_ids"`
}

func (f *NewDM) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.UserIDs, rule.Required, rule.Max(8)))
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	return inertia.Render("Conversations/Dms", inertia.Props{
		"dms": func(ctx context.Context) ([]conversations.WorkspaceDMs, error) {
			return conversations.AllDMs(ctx, user.ID)
		},
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewDM]()
	if err != nil {
		return web.Fail(err)
	}
	id, err := conversations.OpenDM(r, security.CurrentActor(r), form.UserIDs)
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect(fmt.Sprintf("/w/%s/c/%d", r.PathValue("ws"), id))
}
