package security_test

import (
	"net/http"
	"strings"
	"testing"

	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/tests"
)

func TestLoginGoesBackToTheInternalPageAskedFor(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)

	client.WithoutRedirects().Get("/w/atlas/channels?aba=todos").AssertRedirect("/login")

	tests.LogIn(t, client, emails, &user).AssertRedirect("/w/atlas/channels?aba=todos")
}

func TestLoginDoesntOpenAnImageThePageStillAskedForAfterLogout(t *testing.T) {
	for _, path := range []string{"/w/atlas/files/7", "/w/atlas/people/3/avatar"} {
		t.Run(path, func(t *testing.T) {
			client := tests.New(t)
			emails := mailtest.New(client)
			user := client.Create(factories.User)

			client.WithoutRedirects().Get(path).AssertRedirect("/login")

			if to := tests.LogIn(t, client, emails, &user).Header.Get("Location"); to == path {
				t.Errorf("login opened %q", to)
			}
		})
	}
}

func TestLoginNeverRedirectsToAnotherHost(t *testing.T) {
	for _, intended := range []string{"https://evil.example/w/x", "//evil.example/x", "/\\evil.example", "javascript:alert(1)", "http://evil.example"} {
		t.Run(intended, func(t *testing.T) {
			client := tests.New(t)
			emails := mailtest.New(client)
			user := client.Create(factories.User)

			client.WithSession(map[string]any{"url.intended": intended})
			res := tests.LogIn(t, client, emails, &user)
			location := res.Header.Get("Location")
			if !strings.HasPrefix(location, "/") || strings.HasPrefix(location, "//") || strings.Contains(location, "\\") || strings.Contains(location, "evil") {
				t.Errorf("intended %q redirected to %q", intended, location)
			}
		})
	}
}

func TestAForgedHostHeaderDoesntLeadOutside(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)

	req, _ := http.NewRequest(http.MethodGet, "/w/atlas/channels", nil)
	req.Host = "evil.example"
	client.WithoutRedirects().Do(req).AssertStatus(http.StatusFound)

	tests.LogIn(t, client, emails, &user).AssertRedirect("/w/atlas/channels")
}
