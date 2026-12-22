package identity

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"regexp"
	"strings"

	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/rate"

	"app/models"
	"app/services/platform"
)

// accessAlphabet leaves out 0/O and 1/I, which people misread off paper.
const accessAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

var (
	// ErrCodeExpired is an AT-XXXXX code past its 7 days, never used.
	ErrCodeExpired = errors.New("identity: access code expired")
	accessCodeForm = regexp.MustCompile(`^[A-Z0-9]{5}$`)
)

// IssueAccessCode gives the member a new AT-XXXXX code, voiding the one they
// had, and returns it, to be e-mailed: this is the only time it exists in clear.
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
			code := "AT-" + randomReadable(5)
			hashed, err := accessCodeHash(ctx, code)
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

// VoidAccessCodes spends the member's pending codes, as blocking does.
func VoidAccessCodes(ctx context.Context, workspaceID, userID int64) error {
	_, err := model.Query[models.AccessCode]().
		WhereEq("workspace_id", workspaceID).WhereEq("user_id", userID).WhereNull("used_at").
		Update(ctx, db.Values{"used_at": date.Now(ctx)})

	return err
}

// FindAccessCode returns the pending code raw names, whoever it belongs to,
// if that person may still use it. It returns ErrCodeExpired for one past its
// days and ErrInvalidCode for anything else: unknown, used, replaced, or of a
// blocked or removed member.
func FindAccessCode(ctx context.Context, raw string) (*models.AccessCode, error) {
	return findAccessCode(ctx, raw, false)
}

// RedeemAccessCode spends the code raw names, as FindAccessCode finds it,
// admits its member to the workspace and marks their e-mail verified: the code
// reached them there.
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
		_, err = model.Query[models.User]().WhereEq("id", row.UserID).WhereNull("email_verified_at").
			Update(ctx, db.Values{"email_verified_at": date.Now(ctx)})

		return row, err
	})
}

func findAccessCode(ctx context.Context, raw string, lock bool) (*models.AccessCode, error) {
	code := normalizeAccessCode(raw)
	if !accessCodeForm.MatchString(code) {
		return nil, ErrInvalidCode
	}
	expected, err := accessCodeHash(ctx, "AT-"+code)
	if err != nil {
		return nil, err
	}
	query := model.Query[models.AccessCode]().WhereEq("code_hash", expected).WhereNull("used_at")
	if lock {
		query = query.LockForUpdate()
	}
	row, err := query.First(ctx)
	if errors.Is(err, sql.ErrNoRows) || err == nil && !hmac.Equal([]byte(row.CodeHash), []byte(expected)) {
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

// AttemptAccessCode counts a try of an AT-XXXXX code from ip, before the code
// is looked up, so a parallel burst can't try more than the limit. It returns
// a *rate.TooManyAttemptsError past it. A code that works clears the count
// (ClearAccessCodeAttempts): a depot's people share one IP.
func AttemptAccessCode(ctx context.Context, ip string) error {
	_, err := rate.Attempt(ctx, "access-code:"+ip, rate.PerMinute(10), rate.PerHour(30))

	return err
}

func ClearAccessCodeAttempts(ctx context.Context, ip string) error {
	return rate.Clear(ctx, "access-code:"+ip)
}

// normalizeAccessCode keeps the 5 characters after "AT-", however they were typed.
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
	if len(code) == 7 && strings.HasPrefix(code, "AT") {
		code = code[2:]
	}

	return code
}

// randomReadable returns n random characters of accessAlphabet.
func randomReadable(n int) string {
	b := make([]byte, n)
	for i := range b {
		// rand.Text's alphabet would do, but people copy these off paper.
		b[i] = accessAlphabet[randIndex(len(accessAlphabet))]
	}

	return string(b)
}

func randIndex(n int) int {
	var buf [1]byte
	for {
		if _, err := rand.Read(buf[:]); err != nil {
			panic(err)
		}
		// 256 is a multiple of 32, so no value is favored.
		if int(buf[0]) < 256/n*n {
			return int(buf[0]) % n
		}
	}
}

// accessCodeHash is an HMAC with the application key: 32^5 codes are too few
// for a plain hash to hide one.
func accessCodeHash(ctx context.Context, code string) (string, error) {
	encrypter, err := crypt.From(ctx)
	if err != nil {
		return "", err
	}
	mac := hmac.New(sha256.New, encrypter.Keys()[0])
	mac.Write([]byte("access\n" + code))

	return hex.EncodeToString(mac.Sum(nil)), nil
}
