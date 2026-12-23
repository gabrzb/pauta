package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/egoist/mygo"
)

type memory map[string][]byte

func (m memory) Get(key string) ([]byte, error) {
	if value, ok := m[key]; ok {
		return value, nil
	}

	return nil, mygo.ErrSecretNotFound
}

func (m memory) Set(key string, value []byte, _ ...mygo.SecretOptions) error {
	m[key] = value

	return nil
}

func TestNormalize(t *testing.T) {
	for typed, want := range map[string]string{
		"chat.empresa.com.br":           "https://chat.empresa.com.br",
		" https://Chat.Empresa.com.br/": "https://chat.empresa.com.br",
		"https://chat.empresa.com.br/w": "https://chat.empresa.com.br",
		"http://localhost:8000":         "http://localhost:8000",
		"http://chat.empresa.com.br":    "",
		"http://localhost.mau.example":  "",
		"ftp://chat.empresa.com.br":     "",
		"":                              "",
	} {
		if got, err := normalize(typed); got != want || (err == nil) != (want != "") {
			t.Errorf("normalize(%q) = %q, %v; want %q", typed, got, err, want)
		}
	}
}

func TestLoginIsKeptUntilTheServerRefusesIt(t *testing.T) {
	refuse := false
	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		answer := func(code int, body any) {
			w.WriteHeader(code)
			json.NewEncoder(w).Encode(body)
		}
		switch r.Method + " " + strings.TrimPrefix(r.URL.Path, "/api/v1") {
		case "GET /server":
			answer(200, map[string]any{"product": "pauta", "name": "Pauta"})
		case "POST /tokens":
			answer(202, map[string]any{"challenge": "c", "methods": []string{"email"}})
		case "PUT /challenges":
			answer(201, map[string]any{"token": "t", "device": "d"})
		case "GET /workspaces":
			if refuse || r.Header.Get("Authorization") != "Bearer t" {
				answer(401, nil)

				return
			}
			answer(200, map[string]any{"user": map[string]string{"id": "1", "name": "Ana"}})
		default:
			answer(404, nil)
		}
	}))
	defer web.Close()
	store := memory{}
	open := func() (*Server, *int) {
		ended := 0
		s := newServer(store)
		s.signedOut = func() { ended++ }

		return s, &ended
	}

	s, _ := open()
	if _, err := s.Connect(t.Context(), web.URL); err != nil {
		t.Fatal(err)
	}
	login, err := s.Login(t.Context(), "ana@empresa.com.br", "senha-forte")
	if err != nil || len(login.Methods) != 1 {
		t.Fatalf("Login = %+v, %v", login, err)
	}
	if status, _ := s.Status(); status.LoggedIn {
		t.Fatal("the password alone logged in")
	}
	if err := s.Confirm(t.Context(), "email", "123456"); err != nil {
		t.Fatal(err)
	}

	again, ended := open()
	if status, _ := again.Status(); !status.LoggedIn {
		t.Fatal("the login was lost when the app closed")
	}
	if me, err := again.Me(t.Context()); err != nil || me.User.Name != "Ana" {
		t.Fatalf("Me = %+v, %v", me, err)
	}
	refuse = true
	if _, err := again.Me(t.Context()); err == nil || *ended != 1 {
		t.Fatalf("a refused token: err %v, signed out %d times", err, *ended)
	}
	if last, _ := open(); true {
		if status, _ := last.Status(); status.LoggedIn || status.Address != web.URL {
			t.Fatalf("after the refusal: %+v", status)
		}
	}
}

func TestConnectRefusesOtherSites(t *testing.T) {
	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("<html>")) }))
	defer web.Close()
	store := memory{}
	if _, err := newServer(store).Connect(t.Context(), web.URL); err == nil || len(store) != 0 {
		t.Fatalf("connected to a site that isn't Pauta: %v", err)
	}
}
