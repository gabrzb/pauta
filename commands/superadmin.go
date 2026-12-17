package commands

import (
	"context"
	"flag"
	"fmt"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services/access"
)

// Superadmin makes an account one that creates workspaces, or takes that away.
// It is the only way to do either.
type Superadmin struct {
	revoke bool
}

func (*Superadmin) Name() string        { return "superadmin" }
func (*Superadmin) Description() string { return "Let an account create workspaces" }

func (s *Superadmin) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&s.revoke, "revoke", false, "Take it away instead")
}

func (*Superadmin) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "EMAIL", Description: "The account's e-mail", Required: true}}
}

func (s *Superadmin) Run(ctx context.Context, c *console.Console) error {
	email := strings.ToLower(strings.TrimSpace(c.Args[0]))
	user, err := model.Query[models.User]().WhereEq("email", email).First(ctx)
	if db.IsNotFound(err) {
		return fmt.Errorf("no account has the e-mail %s; sign up with it first", email)
	}
	if err != nil {
		return err
	}
	if !s.revoke {
		if user.EmailVerifiedAt == nil {
			return fmt.Errorf("%s hasn't been confirmed yet", email)
		}
		member, err := models.ActiveMembers().WhereEq("user_id", user.ID).Exists(ctx)
		if err != nil {
			return err
		}
		if member {
			return fmt.Errorf("%s is in a workspace; a superadmin needs an account of their own", email)
		}
	}
	if user.Superadmin == s.revoke {
		action := "superadmin.granted"
		if s.revoke {
			action = "superadmin.revoked"
		}
		err := db.Transaction(ctx, func(ctx context.Context) error {
			if err := model.Update(ctx, &user, db.Values{"superadmin": !s.revoke}); err != nil {
				return err
			}

			return access.Audit(ctx, &models.Actor{}, action, "user", user.ID, map[string]any{"email": email})
		})
		if err != nil {
			return err
		}
	}
	if s.revoke {
		c.Successf("%s is no longer a superadmin.", email)
	} else {
		c.Successf("%s is now a superadmin.", email)
	}

	return nil
}
