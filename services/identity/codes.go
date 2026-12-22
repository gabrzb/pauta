// Package identity holds accounts, e-mail codes, trusted devices and session
// invalidation.
package identity

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/rate"

	"app/mails"
	"app/models"
	"app/services/platform"
)

// Purpose says what a 6-digit code confirms.
type Purpose string

const (
	// EmailCode confirms the e-mail of a new account.
	EmailCode Purpose = "email"
	// DeviceCode is the second step of a login (NeedsSecondStep), bound to the device it was asked from.
	DeviceCode Purpose = "device"
)

const (
	CodeLifetime    = 10 * time.Minute
	ResendAfter     = 60 * time.Second
	maxCodeAttempts = 5
)

var (
	// ErrInvalidCode covers a wrong, expired, used, replaced or exhausted code.
	ErrInvalidCode = errors.New("identity: invalid code")
	// ErrResendTooSoon means a code went out less than ResendAfter ago, or too
	// many went out this hour.
	ErrResendTooSoon = errors.New("identity: code resent too soon")
)

// ResendCode is SendCode for the "reenviar código" link: it refuses when the
// last code went out less than ResendAfter ago.
func ResendCode(ctx context.Context, user *models.User, purpose Purpose, deviceID string) error {
	last, err := model.Query[models.AuthCode]().
		Where("user_id", "=", user.ID).Where("purpose", "=", string(purpose)).
		Latest("created_at").First(ctx)
	if err == nil && date.Now(ctx).Sub(last.CreatedAt) < ResendAfter {
		return ErrResendTooSoon
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	return SendCode(ctx, user, purpose, deviceID)
}

// SendCode replaces the user's pending code for purpose with a new one and
// queues it by e-mail. A device code is bound to deviceID; pass "" otherwise.
// It returns ErrResendTooSoon past 10 codes an hour.
func SendCode(ctx context.Context, user *models.User, purpose Purpose, deviceID string) error {
	// Each code allows 5 tries; capping how many codes go out caps the guesses.
	if _, err := rate.Attempt(ctx, fmt.Sprintf("codes:%s:%d", purpose, user.ID), rate.PerHour(10)); err != nil {
		if _, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return ErrResendTooSoon
		}
		return err
	}

	code, err := randomCode()
	if err != nil {
		return err
	}
	hashed, err := codeHash(ctx, user.ID, purpose, code)
	if err != nil {
		return err
	}
	now := date.Now(ctx)
	row := models.AuthCode{UserID: user.ID, Purpose: string(purpose), CodeHash: hashed, ExpiresAt: now.Add(CodeLifetime), CreatedAt: now}
	if purpose == DeviceCode {
		row.DeviceHash = new(DeviceHash(deviceID))
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		// A new code invalidates the previous one.
		if _, err := model.Query[models.AuthCode]().
			Where("user_id", "=", user.ID).Where("purpose", "=", string(purpose)).WhereNull("used_at").
			Update(ctx, db.Values{"used_at": now}); err != nil {
			return err
		}
		if err := model.Create(ctx, &row); err != nil {
			return err
		}

		brand, err := platform.Brand(ctx)
		if err != nil {
			return err
		}

		return mail.To(user).Queue(ctx, mails.Code{Brand: brand, Code: code, Login: purpose == DeviceCode})
	})
}

// ConfirmCode spends the user's pending code for purpose when code matches it.
// A device code also has to come from the device it was sent to. It returns
// ErrInvalidCode otherwise, counting the failed try.
func ConfirmCode(ctx context.Context, userID int64, purpose Purpose, deviceID, code string) error {
	expected, err := codeHash(ctx, userID, purpose, code)
	if err != nil {
		return err
	}

	ok, err := db.TransactionValue(ctx, func(ctx context.Context) (bool, error) {
		row, err := model.Query[models.AuthCode]().
			Where("user_id", "=", userID).Where("purpose", "=", string(purpose)).WhereNull("used_at").
			Latest("created_at").LockForUpdate().First(ctx)
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		if row.Attempts >= maxCodeAttempts || !date.Now(ctx).Before(row.ExpiresAt) {
			return false, nil
		}

		matches := hmac.Equal([]byte(row.CodeHash), []byte(expected))
		if purpose == DeviceCode {
			matches = matches && row.DeviceHash != nil && hmac.Equal([]byte(*row.DeviceHash), []byte(DeviceHash(deviceID)))
		}
		if !matches {
			// Committed even though the try fails, so the count sticks.
			return false, model.Increment(ctx, &row, "attempts", 1)
		}

		return true, model.Update(ctx, &row, db.Values{"used_at": date.Now(ctx)})
	})
	if err != nil {
		return err
	}
	if !ok {
		return ErrInvalidCode
	}

	return nil
}

func randomCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%06d", n.Int64()), nil
}

// codeHash is an HMAC with the application key: a 6-digit code has too few
// values for a plain hash to hide it.
func codeHash(ctx context.Context, userID int64, purpose Purpose, code string) (string, error) {
	encrypter, err := crypt.From(ctx)
	if err != nil {
		return "", err
	}
	mac := hmac.New(sha256.New, encrypter.Keys()[0])
	mac.Write([]byte(string(purpose) + "\n" + strconv.FormatInt(userID, 10) + "\n" + code))

	return hex.EncodeToString(mac.Sum(nil)), nil
}

// DeviceHash is how a device ID is stored: the ID is 256 random bits, so a
// plain SHA-256 is enough.
func DeviceHash(deviceID string) string {
	sum := sha256.Sum256([]byte(deviceID))

	return hex.EncodeToString(sum[:])
}
