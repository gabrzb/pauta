package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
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

func TestMessagesAreChangedWhereTheServerExpects(t *testing.T) {
	var got []string
	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		got = append(got, r.Method+" "+strings.TrimPrefix(r.URL.Path, "/api/v1/w/atlas")+" "+string(body))
		w.WriteHeader(http.StatusNoContent)
	}))
	defer web.Close()
	s := newServer(memory{})
	s.session = session{Address: web.URL, Token: "t"}

	for _, err := range []error{
		s.Send(t.Context(), "atlas", "1", "", "oi", "a", nil),
		s.Send(t.Context(), "atlas", "1", "9", "oi", "b", []int64{7}),
		s.Edit(t.Context(), "atlas", "9", "corrigida"),
		s.React(t.Context(), "atlas", "9", "👍"),
		s.Delete(t.Context(), "atlas", "9"),
	} {
		if err != nil {
			t.Error(err)
		}
	}
	want := []string{
		`POST /c/1/messages {"attachment_ids":null,"body":"oi","client_id":"a","parent_id":null}`,
		`POST /c/1/messages {"attachment_ids":[7],"body":"oi","client_id":"b","parent_id":9}`,
		`PATCH /messages/9 {"body":"corrigida"}`,
		`POST /messages/9/reactions {"emoji":"👍"}`,
		`DELETE /messages/9 `,
	}
	if !slices.Equal(got, want) {
		t.Errorf("got\n%s", strings.Join(got, "\n"))
	}
}

func TestExplainKeepsTheServersReasonForADenial(t *testing.T) {
	for body, want := range map[string]string{
		`{"message":"Este canal está arquivado."}`:   "Este canal está arquivado.",
		`{"message":"This action is unauthorized."}`: "Você não tem acesso a isto.",
		`{"message":"Forbidden"}`:                    "Você não tem acesso a isto.",
		`<html>`:                                     "Você não tem acesso a isto.",
	} {
		if got := explain(http.StatusForbidden, []byte(body)); got != want {
			t.Errorf("explain(403, %s) = %q", body, got)
		}
	}
}
