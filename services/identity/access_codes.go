package identity

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/rate"

	"app/models"
	"app/services/platform"
)

const (
	accessAlphabet   = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	accessCodeLength = 8
	// AccessCodeTriesPerHour is for everyone together: no number of IPs guesses faster than this.
	AccessCodeTriesPerHour = 3000
)

var (
	ErrCodeExpired = errors.New("identity: access code expired")
	accessCodeForm = regexp.MustCompile(fmt.Sprintf(`^[A-Z0-9]{%d}$`, accessCodeLength))
)

func IssueAccessCode(ctx context.Context, workspaceID, userID int64) (string, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (string, error) {
		settings, err := platform.Settings(ctx)
		if err != nil {
			return "", err
		}
		now := date.Now(ctx)
		if err := VoidAccessCodes(ctx, workspaceID, userID); err != nil {
			return "", err
		}
		for {
			code := "AT-" + RandomReadable(accessCodeLength)
			hashed, err := keyedHash(ctx, "access", code)
			if err != nil {
				return "", err
			}
			taken, err := model.Query[models.AccessCode]().WhereEq("code_hash", hashed).Exists(ctx)
			if err != nil {
				return "", err
			}
			if taken {
				continue
			}
			row := models.AccessCode{WorkspaceID: workspaceID, UserID: userID, CodeHash: hashed, ExpiresAt: now.AddDate(0, 0, settings.CodeDays), CreatedAt: now}

			return code, model.Create(ctx, &row)
		}
	})
}

func VoidAccessCodes(ctx context.Context, workspaceID, userID int64) error {
	_, err := model.Query[models.AccessCode]().
		WhereEq("workspace_id", workspaceID).WhereEq("user_id", userID).WhereNull("used_at").
		Update(ctx, db.Values{"used_at": date.Now(ctx)})

	return err
}

func FindAccessCode(ctx context.Context, raw string) (*models.AccessCode, error) {
	return findAccessCode(ctx, raw, false)
}

func RedeemAccessCode(ctx context.Context, raw string) (*models.AccessCode, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (*models.AccessCode, error) {
		row, err := findAccessCode(ctx, raw, true)
		if err != nil {
			return nil, err
		}
		if err := model.Update(ctx, row, db.Values{"used_at": date.Now(ctx)}); err != nil {
			return nil, err
		}
		if _, err := models.ActiveMembers().
			WhereEq("workspace_id", row.WorkspaceID).WhereEq("user_id", row.UserID).WhereEq("access_state", models.AccessWaiting).
			Update(ctx, db.Values{"access_state": models.AccessActive}); err != nil {
			return nil, err
		}
		// The password of an unverified e-mail may be somebody else's.
		_, err = model.Query[models.User]().WhereEq("id", row.UserID).WhereNull("email_verified_at").
			Update(ctx, db.Values{"password": nil, "email_verified_at": date.Now(ctx)})

		return row, err
	})
}

func findAccessCode(ctx context.Context, raw string, lock bool) (*models.AccessCode, error) {
	code := normalizeAccessCode(raw)
	if !accessCodeForm.MatchString(code) {
		return nil, ErrInvalidCode
	}
	expected, err := keyedHash(ctx, "access", "AT-"+code)
	if err != nil {
		return nil, err
	}
	query := model.Query[models.AccessCode]().WhereEq("code_hash", expected).WhereNull("used_at")
	if lock {
		query = query.LockForUpdate()
	}
	row, err := query.First(ctx)
	if db.IsNotFound(err) || err == nil && !hmac.Equal([]byte(row.CodeHash), []byte(expected)) {
		return nil, ErrInvalidCode
	}
	if err != nil {
		return nil, err
	}
	usable, err := models.ActiveMembers().WhereNe("access_state", models.AccessBlocked).WhereEq("workspace_id", row.WorkspaceID).WhereEq("user_id", row.UserID).
		WhereIn("workspace_id", models.OpenWorkspaces()).Exists(ctx)
	if err != nil {
		return nil, err
	}
	if !usable {
		return nil, ErrInvalidCode
	}
	if !date.Now(ctx).Before(row.ExpiresAt) {
		return nil, ErrCodeExpired
	}

	return &row, nil
}

func AttemptAccessCode(ctx context.Context, ip string) error {
	if _, err := rate.Attempt(ctx, "access-code:"+ip, rate.PerMinute(10), rate.PerHour(30)); err != nil {
		return err
	}
	_, err := rate.Attempt(ctx, "access-codes", rate.PerHour(AccessCodeTriesPerHour))

	return err
}

func ClearAccessCodeAttempts(ctx context.Context, ip string) error {
	return rate.Clear(ctx, "access-code:"+ip)
}

func normalizeAccessCode(raw string) string {
	code := strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' {
			r -= 'a' - 'A'
		}
		if r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' {
			return r
		}

		return -1
	}, raw)
	if len(code) == accessCodeLength+2 && strings.HasPrefix(code, "AT") {
		code = code[2:]
	}

	return code
}

func RandomReadable(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	for i := range b {
		// The alphabet has 32 characters, so no value is favored.
		b[i] = accessAlphabet[b[i]%32]
	}

	return string(b)
}
