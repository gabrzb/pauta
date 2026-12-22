package identity

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base32"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/rate"

	"app/models"
)

// Method is a way to pass the second step of a login.
type Method string

const (
	ByEmail         Method = "email"
	ByAuthenticator Method = "authenticator"
	ByKey           Method = "key"
)

// ErrLastMethod refuses to leave an account without a second step.
var ErrLastMethod = errors.New("Mantenha pelo menos um tipo de confirmação ativo.")

const totpPeriod = 30

var totpEncoding = base32.StdEncoding.WithPadding(base32.NoPadding)

// Methods lists the ways user may pass the second step, the one to offer
// first at the front. There is always at least one (TurnOff).
func Methods(user *models.User) []Method {
	var methods []Method
	if user.TotpSecret != nil {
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

// Security is what the security page shows of an account.
type Security struct {
	Email         bool `json:"email"`
	Authenticator bool `json:"authenticator"`
	Key           bool `json:"key"`
	// Password is whether the account has one to confirm changes with.
	Password bool `json:"password"`
}

func SecurityOf(user *models.User) Security {
	return Security{user.TwoFactorEmail, user.TotpSecret != nil, user.LoginKeyHash != nil, user.Password != nil}
}

// NeedsSecondStep reports whether a login still has to pass one of the user's
// Methods: always for a superadmin or whoever administers a workspace, and
// from a device they never confirmed for everyone else. byEmail is a login
// that already proved the e-mail, which is the step itself for an account that
// has that method on.
func NeedsSecondStep(ctx context.Context, user *models.User, deviceID string, byEmail bool) (bool, error) {
	if byEmail && user.TwoFactorEmail {
		return false, nil
	}
	if user.Superadmin {
		return true, nil
	}
	administers, err := models.AdmittedMembers().WhereEq("user_id", user.ID).
		WhereIn("role", []models.Role{models.RoleOwner, models.RoleAdmin}).Exists(ctx)
	if err != nil || administers {
		return administers, err
	}
	trusted, err := DeviceTrusted(ctx, user.ID, deviceID)

	return !trusted, err
}

// ConfirmLogin checks the code of a login waiting for purpose. A method the
// account doesn't have on answers ErrInvalidCode, like a wrong code. Past 5
// tries a minute or 30 an hour of an authenticator or key it returns a
// *rate.TooManyAttemptsError.
func ConfirmLogin(ctx context.Context, userID int64, purpose Purpose, method Method, deviceID, code string) error {
	if purpose != DeviceCode {
		if method != ByEmail {
			return ErrInvalidCode
		}

		return ConfirmCode(ctx, userID, purpose, deviceID, code)
	}
	user, err := model.Find[models.User](ctx, userID)
	if err != nil {
		return err
	}
	if !slices.Contains(Methods(&user), method) {
		return ErrInvalidCode
	}
	if method == ByEmail {
		return ConfirmCode(ctx, userID, purpose, deviceID, code)
	}
	if _, err := rate.Attempt(ctx, fmt.Sprintf("second-step:%d", userID), rate.PerMinute(5), rate.PerHour(30)); err != nil {
		return err
	}
	if method == ByKey {
		if !hmac.Equal([]byte(*user.LoginKeyHash), []byte(loginKeyHash(code))) {
			return ErrInvalidCode
		}

		return nil
	}
	step, ok := matchTOTP(ctx, user.TotpSecret.Value, code)
	if !ok {
		return ErrInvalidCode
	}
	// The condition makes the code single use, even for two logins at once.
	spent, err := model.Query[models.User]().WhereEq("id", userID).Where("totp_last_step", "<", step).
		Update(ctx, db.Values{"totp_last_step": step})
	if err == nil && spent == 0 {
		return ErrInvalidCode
	}

	return err
}

// NewTOTPSecret returns a secret for an authenticator app, in base32.
func NewTOTPSecret() string {
	b := make([]byte, 20)
	rand.Read(b)

	return totpEncoding.EncodeToString(b)
}

// TOTPURI is what an authenticator app reads from the QR code.
func TOTPURI(issuer, email, secret string) string {
	query := url.Values{"secret": {secret}, "issuer": {issuer}}.Encode()

	// Apps show a "+" as it is, not as a space.
	return "otpauth://totp/" + url.PathEscape(issuer) + ":" + url.PathEscape(email) + "?" + strings.ReplaceAll(query, "+", "%20")
}

// EnableAuthenticator turns the authenticator on with secret, replacing the
// one before, once code proves the app has it. It returns ErrInvalidCode otherwise.
func EnableAuthenticator(ctx context.Context, user *models.User, secret, code string) error {
	step, ok := matchTOTP(ctx, secret, code)
	if !ok {
		return ErrInvalidCode
	}

	return model.Update(ctx, user, db.Values{"totp_secret": secret, "totp_last_step": step})
}

// IssueLoginKey gives the user a new key, voiding the one before, and returns
// it: this is the only time it exists in clear.
func IssueLoginKey(ctx context.Context, user *models.User) (string, error) {
	key := randomReadable(20)
	if err := model.Update(ctx, user, db.Values{"login_key_hash": loginKeyHash(key)}); err != nil {
		return "", err
	}

	return key[:5] + "-" + key[5:10] + "-" + key[10:15] + "-" + key[15:], nil
}

// TurnOnEmail lets the user pass the second step with a code sent by e-mail.
func TurnOnEmail(ctx context.Context, userID int64) error {
	_, err := model.Query[models.User]().WhereEq("id", userID).Update(ctx, db.Values{"two_factor_email": true})

	return err
}

// TurnOff removes method from the user's, or returns ErrLastMethod when it is
// the only one on.
func TurnOff(ctx context.Context, userID int64, method Method) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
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
			return ErrLastMethod
		}

		return model.Update(ctx, &user, map[Method]db.Values{
			ByEmail:         {"two_factor_email": false},
			ByAuthenticator: {"totp_secret": nil, "totp_last_step": nil},
			ByKey:           {"login_key_hash": nil},
		}[method])
	})
}

// matchTOTP returns the 30 s step whose code is code, among the current one
// and its neighbors, for a phone whose clock is a little off.
func matchTOTP(ctx context.Context, secret, code string) (int64, bool) {
	now := date.Now(ctx).Unix() / totpPeriod
	for step := now + 1; step >= now-1; step-- {
		if expected, err := TOTP(secret, step); err == nil && hmac.Equal([]byte(expected), []byte(code)) {
			return step, true
		}
	}

	return 0, false
}

// TOTP is the RFC 6238 code of a base32 secret at a 30 s step: 6 digits, SHA-1,
// the only variant every authenticator app reads.
func TOTP(secret string, step int64) (string, error) {
	key, err := totpEncoding.DecodeString(secret)
	if err != nil {
		return "", err
	}
	mac := hmac.New(sha1.New, key)
	mac.Write(binary.BigEndian.AppendUint64(nil, uint64(step)))
	sum := mac.Sum(nil)
	offset := sum[len(sum)-1] & 0xf

	return fmt.Sprintf("%06d", binary.BigEndian.Uint32(sum[offset:])&0x7fffffff%1_000_000), nil
}

// loginKeyHash is how a key is stored: it is 100 random bits, so a plain
// SHA-256 is enough. It reads the key however it was typed.
func loginKeyHash(key string) string {
	sum := sha256.Sum256([]byte(strings.ToUpper(strings.NewReplacer("-", "", " ", "").Replace(key))))

	return hex.EncodeToString(sum[:])
}
