// Package security holds the HTTP protections that apply to every response.
package security

import (
	"crypto/rand"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/vite"
	"go.laravel.com/web"
)

// Headers adds the Content Security Policy, with a per-request nonce for the
// scripts Vite writes, and the headers that block framing and referrer leaks.
type Headers struct{}

func (Headers) Handle(r *web.Request, next web.Next) *web.Response {
	nonce := rand.Text()

	res := next(r.WithContext(vite.WithCSPNonce(r.Context(), nonce)))

	cfg := config.From(r)
	res.Header.Set("Content-Security-Policy", policy(nonce, cfg.App.Env == config.Local, websocket(cfg)))
	res.Header.Set("X-Content-Type-Options", "nosniff")
	res.Header.Set("X-Frame-Options", "DENY")
	res.Header.Set("Referrer-Policy", "strict-origin-when-cross-origin")

	return res
}

// websocket is the Reverb server Echo connects to, when broadcasting goes through it.
func websocket(cfg *config.Config) string {
	conn := cfg.Broadcasting.Connections[cfg.Broadcasting.Connection]
	if conn.Driver != "reverb" {
		return ""
	}

	return " " + strings.Replace(conn.URL, "http", "ws", 1)
}

func policy(nonce string, local bool, websocket string) string {
	// In local development Vite serves scripts, styles, and fonts from its own port and pushes updates over a websocket...
	dev := ""
	if local {
		dev = " http://localhost:* ws://localhost:*"
	}

	return strings.Join([]string{
		"default-src 'self'",
		"script-src 'nonce-" + nonce + "' 'strict-dynamic'",
		"style-src 'self' 'unsafe-inline'" + dev,
		"img-src 'self' data: blob:" + dev,
		"font-src 'self' data:" + dev,
		"connect-src 'self'" + websocket + dev,
		"object-src 'none'",
		"base-uri 'none'",
		"form-action 'self'",
		"frame-ancestors 'none'",
	}, "; ")
}
