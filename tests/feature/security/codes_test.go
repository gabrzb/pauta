package security_test

import (
	"errors"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/services/identity"
	"app/tests"
)

func startLogin(t *testing.T) (*pendingLogin, string) {
	t.Helper()
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)
	client.WithoutRedirects().Post("/entrar", url.Values{"email": {user.Email}, "password": {"password"}}).AssertRedirect("/verificar")

	return &pendingLogin{client, emails, user.ID}, tests.LastCode(t, emails)
}

func TestCodesAreSingleUse(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)
	device := client.WithoutRedirects().Post("/entrar", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/verificar").Cookie("pauta_device").Value
	code := tests.LastCode(t, emails)

	// Same user, purpose, device and code both times: only used_at differs.
	if err := identity.ConfirmCode(client.Context(), user.ID, identity.DeviceCode, device, code); err != nil {
		t.Fatalf("the first use was refused: %v", err)
	}
	if err := identity.ConfirmCode(client.Context(), user.ID, identity.DeviceCode, device, code); !errors.Is(err, identity.ErrInvalidCode) {
		t.Errorf("the second use answered %v, want ErrInvalidCode", err)
	}

	// The same browser, with its session and device cookie, can't replay it either.
	client.Post("/verificar", url.Values{"code": {code}}).AssertInvalid("code").AssertGuest()
}

func TestCodesExpireAfterTenMinutes(t *testing.T) {
	c, code := startLogin(t)
	c.Travel(10*time.Minute + time.Second)

	c.Post("/verificar", url.Values{"code": {code}}).AssertInvalidMessage("code", "Código incorreto ou expirado. Confira o último e-mail.").AssertGuest()
}

func TestCodesAreStoredHashed(t *testing.T) {
	c, code := startLogin(t)

	c.AssertDatabaseMissing("auth_codes", db.Values{"code_hash": code})
	c.AssertDatabaseHas("auth_codes", db.Values{"user_id": c.userID, "purpose": "device"})
}

func TestCodesAllowFiveTries(t *testing.T) {
	c, code := startLogin(t)
	wrong := "000000"
	if code == wrong {
		wrong = "111111"
	}
	for range 5 {
		c.Post("/verificar", url.Values{"code": {wrong}}).AssertInvalid("code")
	}

	c.Post("/verificar", url.Values{"code": {code}}).AssertInvalid("code").AssertGuest()
}

func TestACodeOnlyWorksForItsUser(t *testing.T) {
	c, code := startLogin(t)
	other := c.Create(factories.User)

	if err := identity.ConfirmCode(c.Context(), other.ID, identity.DeviceCode, "", code); err == nil {
		t.Error("another user's code was accepted")
	}
	if err := identity.ConfirmCode(c.Context(), c.userID, identity.EmailCode, "", code); err == nil {
		t.Error("a device code was accepted as an e-mail code")
	}
}

func TestANewCodeInvalidatesThePreviousOne(t *testing.T) {
	c, first := startLogin(t)
	c.Travel(61 * time.Second)
	c.From("/verificar").Post("/verificar/reenviar", nil).AssertValid()
	second := tests.LastCode(t, c.emails)
	if first == second {
		t.Skip("the same code came out twice by chance")
	}

	c.Post("/verificar", url.Values{"code": {first}}).AssertInvalid("code").AssertGuest()
	c.WithoutRedirects().Post("/verificar", url.Values{"code": {second}}).AssertRedirect("/onboarding/workspace")
}

type pendingLogin struct {
	*laraveltest.Client
	emails *mailtest.Fake
	userID int64
}
