package migrations

import (
	"context"
	"encoding/base32"
	"fmt"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// The authenticators already set up keep working. Their owners start without
// recovery codes, and create them in the security settings.
func moveAuthenticatorsToLaravel(ctx context.Context) error {
	if err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Text("two_factor").Nullable()
	}); err != nil {
		return err
	}

	rows, err := db.Table("users").WhereNotNull("totp_secret").Select("id", "totp_secret", "totp_last_step").Get[struct {
		ID           int64
		TotpSecret   crypt.Encrypted[string]
		TotpLastStep *int64
	}](ctx)
	if err != nil {
		return err
	}
	for _, row := range rows {
		secret, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(row.TotpSecret.Value)
		if err != nil {
			return fmt.Errorf("reading the authenticator of user %d: %w", row.ID, err)
		}
		// The JSON that auth.TwoFactorCredentials is stored as.
		credentials := crypt.NewEncrypted(struct {
			Secret        []byte    `json:"secret"`
			LastStep      *int64    `json:"last_step,omitempty"`
			RecoveryCodes []string  `json:"recovery_codes"`
			EnabledAt     time.Time `json:"enabled_at"`
		}{secret, row.TotpLastStep, []string{}, date.Now(ctx).UTC()})
		if _, err := db.Table("users").WhereEq("id", row.ID).Update(ctx, db.Values{"two_factor": credentials}); err != nil {
			return err
		}
	}

	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.DropColumn("totp_secret", "totp_last_step")
	})
}
