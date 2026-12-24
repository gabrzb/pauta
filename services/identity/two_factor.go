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
	"app/services/access"
)

type Method string

const (
	ByEmail         Method = "email"
	ByAuthenticator Method = "authenticator"
	ByKey           Method = "key"
)

var ErrLastMethod = errors.New("Mantenha pelo menos um tipo de confirmação ativo.")

const totpPeriod = 30

var totpEncoding = base32.StdEncoding.WithPadding(base32.NoPadding)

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

type Security struct {
	Email         bool `json:"email"`
	Authenticator bool `json:"authenticator"`
	Key           bool `json:"key"`
	Password      bool `json:"password"`
}

func SecurityOf(user *models.User) Security {
	return Security{user.TwoFactorEmail, user.TotpSecret != nil, user.LoginKeyHash != nil, user.Password != nil}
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

func NewTOTPSecret() string {
	b := make([]byte, 20)
	rand.Read(b)

	return totpEncoding.EncodeToString(b)
}

func TOTPURI(issuer, email, secret string) string {
	query := url.Values{"secret": {secret}, "issuer": {issuer}}.Encode()

	// Apps show a "+" as it is, not as a space.
	return "otpauth://totp/" + url.PathEscape(issuer) + ":" + url.PathEscape(email) + "?" + strings.ReplaceAll(query, "+", "%20")
}

func EnableAuthenticator(ctx context.Context, user *models.User, secret, code string) error {
	step, ok := matchTOTP(ctx, secret, code)
	if !ok {
		return ErrInvalidCode
	}

	return model.Update(ctx, user, db.Values{"totp_secret": secret, "totp_last_step": step})
}

func IssueLoginKey(ctx context.Context, user *models.User) (string, error) {
	key := randomReadable(20)
	if err := model.Update(ctx, user, db.Values{"login_key_hash": loginKeyHash(key)}); err != nil {
		return "", err
	}

	return key[:5] + "-" + key[5:10] + "-" + key[10:15] + "-" + key[15:], nil
}

func TurnOnEmail(ctx context.Context, userID int64) error {
	_, err := model.Query[models.User]().WhereEq("id", userID).Update(ctx, db.Values{"two_factor_email": true})

	return err
}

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

func matchTOTP(ctx context.Context, secret, code string) (int64, bool) {
	now := date.Now(ctx).Unix() / totpPeriod
	for step := now + 1; step >= now-1; step-- {
		if expected, err := TOTP(secret, step); err == nil && hmac.Equal([]byte(expected), []byte(code)) {
			return step, true
		}
	}

	return 0, false
}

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
