package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// Every employee now logs in with their own e-mail: the contact e-mail
// becomes the account's, and codes always go by e-mail.
func requireEmployeeEmails(ctx context.Context) error {
	if _, err := db.Exec(ctx, `update users set email = lower(m.contact_email)
		from workspace_members m
		where m.user_id = users.id and users.email like '%@funcionarios.invalid' and m.contact_email is not null
		and not exists (select 1 from users u where u.email = lower(m.contact_email))`); err != nil {
		return err
	}
	if err := schema.Alter(ctx, "workspace_members", func(table *schema.Blueprint) {
		table.DropColumn("contact_email")
	}); err != nil {
		return err
	}

	return schema.Alter(ctx, "access_codes", func(table *schema.Blueprint) {
		table.DropColumn("sent_via")
	})
}
