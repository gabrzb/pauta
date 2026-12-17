package commands

import (
	"context"

	"go.laravel.com/console"

	"app/services/platform"
)

// MailReset is the way back in when the mail server set on the superadmin's
// page stops working: logging in on a new browser takes a code by e-mail.
type MailReset struct{}

func (*MailReset) Name() string        { return "mail:reset" }
func (*MailReset) Description() string { return "Send e-mails through the server in .env again" }

func (*MailReset) Run(ctx context.Context, c *console.Console) error {
	if err := platform.ResetMail(ctx, 0); err != nil {
		return err
	}
	c.Successf("E-mails go out through the server in .env.")

	return nil
}
