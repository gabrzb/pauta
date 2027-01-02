package identity

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
	"app/services/access"
)

type Method string

const (
	ByEmail         Method = "email"
	ByAuthenticator Method = "authenticator"
	ByKey           Method = "key"
	// ByRecovery is only for whoever lost the authenticator, so it isn't one of the Methods.
	ByRecovery Method = "recovery"
)

func Methods(user *models.User) []Method {
	var methods []Method
	if auth.HasTwoFactor(user) {
		methods = append(methods, ByAuthenticator)
	}
	if user.TwoFactorEmail {
		methods = append(methods, ByEmail)
	}
	if user.LoginKeyHash != nil {
		methods = append(methods, ByKey)
	}

	return methods
}

type Security struct {
	Email         bool `json:"email"`
	Authenticator bool `json:"authenticator"`
	Key           bool `json:"key"`
	Password      bool `json:"password"`
	RecoveryCodes int  `json:"recoveryCodes"`
}

func SecurityOf(user *models.User) Security {
	return Security{user.TwoFactorEmail, auth.HasTwoFactor(user), user.LoginKeyHash != nil, user.Password != nil, len(RecoveryCodes(user))}
}

func RecoveryCodes(user *models.User) []string {
	if credentials := user.TwoFactorCredentials(); credentials != nil {
		return credentials.RecoveryCodes()
	}

	return nil
}

func NeedsSecondStep(ctx context.Context, user *models.User, deviceID string, byEmail bool) (bool, error) {
	if byEmail && user.TwoFactorEmail {
		return false, nil
	}
	if user.Superadmin {
		return true, nil
	}
	administers, err := access.Administrators().WhereEq("workspace_members.user_id", user.ID).
		WhereIn("workspace_members.workspace_id", models.EnterableWorkspaces(user.ID)).Exists(ctx)
	if err != nil || administers {
		return administers, err
	}
	trusted, err := DeviceTrusted(ctx, user.ID, deviceID)

	return !trusted, err
}

func ConfirmLogin(r *web.Request, userID int64, purpose Purpose, method Method, deviceID, code string) error {
	if purpose != DeviceCode {
		if method != ByEmail {
			return ErrInvalidCode
		}

		return ConfirmCode(r, userID, purpose, deviceID, code)
	}
	user, err := model.Find[models.User](r, userID)
	if err != nil {
		return err
	}
	on := method
	if method == ByRecovery {
		on = ByAuthenticator
	}
	if !slices.Contains(Methods(&user), on) {
		return ErrInvalidCode
	}
	if method == ByEmail {
		return ConfirmCode(r, userID, purpose, deviceID, code)
	}
	if _, err := rate.Attempt(r, fmt.Sprintf("second-step:%d", userID), rate.PerMinute(5), rate.PerHour(30)); err != nil {
		return err
	}
	if method == ByKey {
		if !hmac.Equal([]byte(*user.LoginKeyHash), []byte(loginKeyHash(code))) {
			return ErrInvalidCode
		}

		return nil
	}
	_, err = auth.VerifyTwoFactor(r, &user, code)
	if _, ok := errors.AsType[*web.InputError](err); ok {
		return ErrInvalidCode
	}

	return err
}

func TOTPURI(issuer, email, secret string) string {
	query := url.Values{"secret": {secret}, "issuer": {issuer}}.Encode()

	// Apps show a "+" as it is, not as a space.
	return "otpauth://totp/" + url.PathEscape(issuer) + ":" + url.PathEscape(email) + "?" + strings.ReplaceAll(query, "+", "%20")
}

func IssueLoginKey(ctx context.Context, user *models.User) (string, error) {
	key := RandomReadable(20)
	if err := model.Update(ctx, user, db.Values{"login_key_hash": loginKeyHash(key)}); err != nil {
		return "", err
	}

	return key[:5] + "-" + key[5:10] + "-" + key[10:15] + "-" + key[15:], nil
}

func TurnOnEmail(ctx context.Context, userID int64) error {
	_, err := model.Query[models.User]().WhereEq("id", userID).Update(ctx, db.Values{"two_factor_email": true})

	return err
}

func TurnOff(r *web.Request, userID int64, method Method) error {
	return db.Transaction(r, func(ctx context.Context) error {
		// Locked, so two requests can't turn off the last two at once.
		user, err := model.Query[models.User]().WhereEq("id", userID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		methods := Methods(&user)
		if !slices.Contains(methods, method) {
			return nil
		}
		if len(methods) == 1 {
			return &web.InputError{Fields: validation.Errors{{Field: "method", Messages: []string{"Keep at least one confirmation method on."}}}}
		}
		if method == ByAuthenticator {
			return auth.DisableTwoFactor(r.WithContext(ctx))
		}

		return model.Update(ctx, &user, map[Method]db.Values{
			ByEmail: {"two_factor_email": false},
			ByKey:   {"login_key_hash": nil},
		}[method])
	})
}

// loginKeyHash is how a key is stored: it is 100 random bits, so a plain
// SHA-256 is enough. It reads the key however it was typed.
func loginKeyHash(key string) string {
	sum := sha256.Sum256([]byte(strings.ToUpper(strings.NewReplacer("-", "", " ", "").Replace(key))))

	return hex.EncodeToString(sum[:])
}
