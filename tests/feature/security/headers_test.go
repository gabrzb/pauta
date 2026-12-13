package security_test

import (
	"net/http"
	"regexp"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"

	"app/tests"
)

func TestResponsesCarryTheSecurityHeaders(t *testing.T) {
	client := tests.New(t)

	for _, path := range []string{"/entrar", "/nao-existe"} {
		res := client.Get(path)

		csp := res.Header.Get("Content-Security-Policy")
		for _, directive := range []string{"frame-ancestors 'none'", "object-src 'none'", "base-uri 'none'", "'strict-dynamic'"} {
			if !strings.Contains(csp, directive) {
				t.Errorf("%s: CSP %q lacks %q", path, csp, directive)
			}
		}
		if got := res.Header.Get("X-Content-Type-Options"); got != "nosniff" {
			t.Errorf("%s: X-Content-Type-Options = %q", path, got)
		}
		if got := res.Header.Get("Referrer-Policy"); got != "strict-origin-when-cross-origin" {
			t.Errorf("%s: Referrer-Policy = %q", path, got)
		}
	}
}

func TestEachPageGetsAFreshNonce(t *testing.T) {
	client := tests.New(t)
	nonceOf := regexp.MustCompile(`'nonce-([^']+)'`)

	first := nonceOf.FindStringSubmatch(client.Get("/entrar").Header.Get("Content-Security-Policy"))
	second := nonceOf.FindStringSubmatch(client.Get("/entrar").Header.Get("Content-Security-Policy"))

	if first == nil || second == nil || first[1] == second[1] {
		t.Fatalf("expected a different nonce per request, got %v and %v", first, second)
	}
}

func TestTheSessionCookieIsHTTPOnlyAndLax(t *testing.T) {
	client := tests.New(t)

	cookie := client.Get("/entrar").Cookie("pauta_session")

	if cookie == nil || !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode || cookie.Secure {
		t.Fatalf("unexpected session cookie in local: %+v", cookie)
	}
}

func TestTheSessionCookieIsSecureInProduction(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"APP_ENV":   "production",
		"APP_DEBUG": "false",
		"APP_URL":   "https://example.com",
		// even an explicit opt-out in the environment must not drop Secure in production
		"SESSION_SECURE_COOKIE": "false",
		"SESSION_HTTP_ONLY":     "false",
	}))

	cookie := client.Get("/entrar").AssertOK().Cookie("pauta_session")

	if cookie == nil || !cookie.Secure || !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode {
		t.Fatalf("unexpected session cookie in production: %+v", cookie)
	}
}
