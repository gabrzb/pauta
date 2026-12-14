// Package security holds the HTTP protections that apply to every response.
package security

import (
	"crypto/rand"
	"net/url"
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
	res.Header.Set("Content-Security-Policy", policy(nonce, cfg.App.Env == config.Local, websocket(cfg), bucket(cfg)))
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

// bucket is the origin of the S3 bucket the browser uploads attachments to
// and loads photos from, when the default disk is one.
func bucket(cfg *config.Config) string {
	disk, ok := cfg.Filesystems.Disks[cfg.Filesystems.Default].(config.S3Disk)
	switch {
	case !ok:
		return ""
	case disk.Endpoint == "":
		return " https://*.amazonaws.com"
	}
	endpoint, err := url.Parse(disk.Endpoint)
	if err != nil {
		return ""
	}
	if !disk.PathStyle {
		endpoint.Host = disk.Bucket + "." + endpoint.Host
	}

	return " " + endpoint.Scheme + "://" + endpoint.Host
}

func policy(nonce string, local bool, websocket, bucket string) string {
	// In local development Vite serves scripts, styles, and fonts from its own port and pushes updates over a websocket...
	dev := ""
	if local {
		dev = " http://localhost:* ws://localhost:*"
	}

	return strings.Join([]string{
		"default-src 'self'",
		"script-src 'nonce-" + nonce + "' 'strict-dynamic'",
		"style-src 'self' 'unsafe-inline'" + dev,
		"img-src 'self' data: blob:" + bucket + dev,
		"font-src 'self' data:" + dev,
		"connect-src 'self'" + websocket + bucket + dev,
		"object-src 'none'",
		"base-uri 'none'",
		"form-action 'self'",
		"frame-ancestors 'none'",
	}, "; ")
}
