package security_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"

	"app/database/factories"
	"app/tests"
)

// publicRoutes lists every route a guest may reach. A route missing from this
// list must send guests to the login page; adding one here needs a reason.
var publicRoutes = []string{
	"/up",
	"/",
	"/login",
	"/login/code",
	"/login/code/preview",  // reveals only the workspace of a valid code, throttled by IP
	"/login/code/password", // needs a code spent in this session
	"/signup",
	"/verify",        // GET sends guests without a pending login back to /login
	"/verify/resend", // needs the pending login in the session
	"/forgot-password",
	"/reset-password/{token}",
	"/reset-password",           // needs a valid reset token
	"/auth/{provider}/redirect", // Google login
	"/auth/{provider}/callback", // validates the OAuth state
	"/invite/{code}",
	"/setup",                           // 404 without the install's token in the session, and once it is done
	"/setup/code",                      // same
	"/setup/key",                       // same
	"/api/v1/server",                   // the platform's name and logo, which the login page shows too
	"/api/v1/tokens",                   // the apps' login, under the browser's lockout
	"/api/v1/challenges",               // needs the challenge a right password got
	"/api/v1/challenges/code",          // same
	"/api/v1/codes",                    // logs in with an access code, under the limit on guessing
	"/api/v1/codes/password",           // needs the setup that a right access code got
	"/logo/{file}",                     // the login page and the e-mails show it
	"/storage/private/local/{path...}", // answers only signed temporary URLs
	"/{fallback...}",                   // 404 for unknown paths
	"/api/v1/{fallback...}",            // same, as JSON
}

// forbiddenForGuests lists the routes allowed to turn guests away with a 403
// instead of 401 or the login redirect. Each entry needs its reason.
var forbiddenForGuests = map[string]string{
	"/broadcasting/auth": "Echo expects a 403 for a refused subscription; the framework refuses guests before any channel check",
}

type route struct {
	Methods []string `json:"methods"`
	URI     string   `json:"uri"`
}

func TestEveryNonPublicRouteRequiresASession(t *testing.T) {
	client := tests.New(t)
	routes := registeredRoutes(t)

	registered := func(uri string) bool { return slices.ContainsFunc(routes, func(r route) bool { return r.URI == uri }) }
	for _, public := range publicRoutes {
		if !registered(public) {
			t.Errorf("public route %s is no longer registered; remove it from the allowlist", public)
		}
	}
	for uri := range forbiddenForGuests {
		if !registered(uri) {
			t.Errorf("route %s is no longer registered; remove it from forbiddenForGuests", uri)
		}
	}

	guest := client.WithoutRedirects()
	for _, r := range routes {
		if slices.Contains(publicRoutes, r.URI) {
			continue
		}
		for _, method := range r.Methods {
			if method == http.MethodHead {
				continue
			}
			res := guest.Do(request(t, method, r.URI))

			location, _ := url.Parse(res.Header.Get("Location"))
			_, may403 := forbiddenForGuests[r.URI]
			denied := res.Status == http.StatusUnauthorized || (may403 && res.Status == http.StatusForbidden)
			toLogin := res.Status == http.StatusFound && location.Path == "/login"
			if !denied && !toLogin {
				t.Errorf("%s %s answered a guest with %d (Location %q)", method, r.URI, res.Status, res.Header.Get("Location"))
			}
		}
	}
}

func TestPostsWithoutACSRFTokenAreRejected(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	for _, r := range registeredRoutes(t) {
		for _, method := range r.Methods {
			if method == http.MethodGet || method == http.MethodHead || method == http.MethodOptions || signedOnly(r.URI) || bearerOnly(r.URI) {
				continue
			}
			req := request(t, method, r.URI)
			req.Header.Set("Sec-Fetch-Site", "cross-site")

			res := client.ActingAs(&user).WithoutRedirects().Do(req)

			if res.Status != http.StatusForbidden || res.Header.Get("X-CSRF-Error") != "token-mismatch" {
				t.Errorf("%s %s without a CSRF token answered %d", method, r.URI, res.Status)
			}
		}
	}

	client.ActingAs(&user).Post("/logout", url.Values{}).AssertOK().AssertGuest()
}

// bearerOnly routes read no cookie, so another site can't use the visitor's login on them.
func bearerOnly(uri string) bool { return strings.HasPrefix(uri, "/api/v1/") }

func registeredRoutes(t *testing.T) []route {
	t.Helper()

	var routes []route
	out := tests.New(t).Command("route:list --json").AssertSuccessful().Stdout
	if err := json.Unmarshal([]byte(out), &routes); err != nil {
		t.Fatalf("route:list --json: %v", err)
	}
	for i, r := range routes {
		if len(r.Methods) == 0 {
			routes[i].Methods = []string{http.MethodGet, http.MethodPost}
		}
	}

	return routes
}

// request fills the route's parameters and, for methods with a body, sends a
// well-formed form (including a channel for /broadcasting/auth), so a route
// can't pass by rejecting the input before it checks who is asking.
func request(t *testing.T, method, uri string) *http.Request {
	t.Helper()

	var body io.Reader
	if method != http.MethodGet && method != http.MethodDelete {
		body = strings.NewReader(url.Values{"channel_name": {"private-users.1"}, "socket_id": {"1234.5678"}}.Encode())
	}
	req, err := http.NewRequest(method, param.ReplaceAllString(uri, "x"), body)
	if err != nil {
		t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}

	return req
}

func signedOnly(uri string) bool {
	return strings.HasPrefix(uri, "/storage/")
}

var param = regexp.MustCompile(`\{[^}]+\}`)
