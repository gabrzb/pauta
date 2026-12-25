//go:build e2e

package e2e

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"regexp"
	"sync"
	"testing"
	"time"
)

const (
	site     = "http://127.0.0.1:8001"
	mailpit  = "http://127.0.0.1:8025"
	password = "senha-forte-dev"
)

// door stands between the app and the server, so a test can take the server away.
type door struct {
	mu       sync.Mutex
	listener net.Listener
	open     map[net.Conn]bool
}

func (d *door) unlock(t *testing.T) {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:8001")
	if err != nil {
		t.Fatal(err)
	}
	d.listener, d.open = l, map[net.Conn]bool{}
	go func() {
		for {
			from, err := l.Accept()
			if err != nil {
				return
			}
			to, err := net.Dial("tcp", "127.0.0.1:8002")
			if err != nil {
				from.Close()

				continue
			}
			d.mu.Lock()
			d.open[from], d.open[to] = true, true
			d.mu.Unlock()
			go pipe(from, to)
			go pipe(to, from)
		}
	}()
}

func pipe(to, from net.Conn) {
	_, _ = io.Copy(to, from)
	to.Close()
	from.Close()
}

func (d *door) lock() {
	d.listener.Close()
	d.mu.Lock()
	defer d.mu.Unlock()
	for c := range d.open {
		c.Close()
	}
}

// person uses the site from outside the app.
type person struct {
	t      *testing.T
	client *http.Client
}

func logIn(t *testing.T, email string) *person {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	p := &person{t, &http.Client{Jar: jar, Timeout: 20 * time.Second}}
	p.get("/login")
	since := time.Now()
	p.post("/login", map[string]any{"email": email, "password": password})
	p.post("/verify", map[string]any{"method": "email", "code": codeFor(t, email, since)})

	return p
}

func (p *person) get(path string) string {
	p.t.Helper()
	res, err := p.client.Get(site + path)
	if err != nil {
		p.t.Fatal(err)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil || res.StatusCode != http.StatusOK {
		p.t.Fatalf("GET %s: %s %v", path, res.Status, err)
	}

	return string(data)
}

func (p *person) post(path string, body any) {
	p.t.Helper()
	data, err := json.Marshal(body)
	if err != nil {
		p.t.Fatal(err)
	}
	req, err := http.NewRequest(http.MethodPost, site+path, bytes.NewReader(data))
	if err != nil {
		p.t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	for _, c := range p.client.Jar.Cookies(req.URL) {
		if c.Name == "XSRF-TOKEN" {
			token, _ := url.QueryUnescape(c.Value)
			req.Header.Set("X-XSRF-TOKEN", token)
		}
	}
	res, err := p.client.Do(req)
	if err != nil {
		p.t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode >= 400 {
		answer, _ := io.ReadAll(res.Body)
		p.t.Fatalf("POST %s: %s\n%.500s", path, res.Status, answer)
	}
}

var sixDigits = regexp.MustCompile(`\b\d{6}\b`)

func codeFor(t *testing.T, email string, since time.Time) string {
	t.Helper()
	query := url.QueryEscape(fmt.Sprintf(`to:"%s" subject:"código para entrar"`, email))
	for end := time.Now().Add(30 * time.Second); time.Now().Before(end); time.Sleep(300 * time.Millisecond) {
		var found struct {
			Messages []struct {
				ID      string
				Created time.Time
			}
		}
		fetch(t, "/api/v1/search?query="+query, &found)
		if len(found.Messages) == 0 || found.Messages[0].Created.Before(since.Add(-time.Second)) {
			continue
		}
		var mail struct{ Text string }
		fetch(t, "/api/v1/message/"+found.Messages[0].ID, &mail)
		if code := sixDigits.FindString(mail.Text); code != "" {
			return code
		}
	}
	t.Fatalf("no login code reached %s", email)

	return ""
}

func fetch(t *testing.T, path string, into any) {
	t.Helper()
	res, err := http.Get(mailpit + path)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if err := json.NewDecoder(res.Body).Decode(into); err != nil {
		t.Fatal(err)
	}
}
