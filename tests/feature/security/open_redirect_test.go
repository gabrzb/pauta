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

func TestLoginNeverRedirectsToAnotherHost(t *testing.T) {
	for _, intended := range []string{"https://evil.example/w/x", "//evil.example/x", "/\\evil.example", "javascript:alert(1)", "http://evil.example"} {
		t.Run(intended, func(t *testing.T) {
			client := tests.New(t)
			emails := mailtest.New(client)
			user := client.Create(factories.User)

			client.WithSession(map[string]any{"url.intended": intended})
			res := tests.LogIn(t, client, emails, &user)
			// At most the path survives: "//evil.example/x" lands on /x, here.
			location := res.Header.Get("Location")
			if !strings.HasPrefix(location, "/") || strings.HasPrefix(location, "//") || strings.Contains(location, "\\") || strings.Contains(location, "evil") {
				t.Errorf("intended %q redirected to %q", intended, location)
			}
		})
	}
}

// A forged Host header makes the URL that Authenticate stores point elsewhere;
// the login keeps only its path.
func TestAForgedHostHeaderDoesntLeadOutside(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)

	req, _ := http.NewRequest(http.MethodGet, "/w/atlas/channels", nil)
	req.Host = "evil.example"
	client.WithoutRedirects().Do(req).AssertStatus(http.StatusFound)

	tests.LogIn(t, client, emails, &user).AssertRedirect("/w/atlas/channels")
}
