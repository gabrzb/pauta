package security_test

import (
	"net/url"
	"testing"

	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/tests"
)

// The password alone never opens a session: the e-mail code (unverified
// account) or the new-device code must come first, from the same session and
// the same device.
func TestThePasswordAloneDoesntLogIn(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)

	client.WithoutRedirects().Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertRedirect("/verify").AssertGuest()

	client.WithoutRedirects().Get("/w/atlas/channels").AssertRedirect("/login")
	client.WithoutRedirects().Get("/onboarding/workspace").AssertRedirect("/login")

	// The code is no use to a browser that didn't start this login.
	other := client.NewBrowser()
	other.WithoutRedirects().Post("/verify", url.Values{"code": {tests.LastCode(t, emails)}}).AssertRedirect("/login").AssertGuest()
	other.WithoutRedirects().Get("/verify").AssertRedirect("/login")
}

func TestAnUnverifiedAccountNeedsTheEmailCode(t *testing.T) {
	client := tests.New(t)
	mailtest.New(client)
	user := client.Create(factories.User.State(factories.Unverified))

	client.WithoutRedirects().Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertRedirect("/verify").AssertGuest()
	client.WithoutRedirects().Get("/onboarding/workspace").AssertRedirect("/login")
}

func TestTheDeviceCodeOnlyWorksOnTheDeviceItWasSentTo(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)
	client.WithoutRedirects().Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertRedirect("/verify")

	client.WithCookie("pauta_device", "outro-dispositivo").Post("/verify", url.Values{"code": {tests.LastCode(t, emails)}}).
		AssertInvalid("code").AssertGuest()
	client.AssertDatabaseEmpty("trusted_devices")
}

func TestTheFinalStepNeedsTheStepsBeforeIt(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.WithoutRedirects().Post("/verify", url.Values{"code": {"123456"}}).AssertRedirect("/login").AssertGuest()
	client.WithoutRedirects().Post("/verify/resend", nil).AssertRedirect("/login")
	// A forged pending login with another session's data still needs that user's code.
	client.WithSession(map[string]any{"auth.pending": map[string]any{"user_id": user.ID, "email": user.Email, "purpose": "device"}}).
		Post("/verify", url.Values{"code": {"123456"}}).AssertInvalid("code").AssertGuest()
}
