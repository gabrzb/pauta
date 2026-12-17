// Package memberpasswords lets an admin send a member a password reset link.
package memberpasswords

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/mail"
	"go.laravel.com/web"

	"app/mails"
	"app/models"
	"app/policies"
	"app/security"
	"app/services/people"
	"app/services/platform"
)

func Store(r *web.Request) *web.Response {
	id, err := r.PathInt("member")
	if err != nil {
		return web.Fail(err)
	}
	actor := security.CurrentActor(r)
	member, user, err := people.Find(r, actor, id)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.AuthorizeFor(r, actor, policies.ResetPassword(member)); err != nil {
		return web.Fail(err)
	}

	err = auth.SendResetLinkWith(r, user.Email, func(ctx context.Context, user *models.User, link string) error {
		brand, err := platform.Brand(ctx)
		if err != nil {
			return err
		}

		return mail.To(user).Queue(ctx, mails.ResetPassword{Brand: brand, Link: link})
	})
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Senha de "+user.Name+" redefinida; link enviado por e-mail")

	return web.Back()
}
