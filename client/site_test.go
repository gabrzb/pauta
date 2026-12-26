package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNormalize(t *testing.T) {
	for typed, want := range map[string]string{
		"chat.empresa.com.br":              "https://chat.empresa.com.br",
		" https://Chat.Empresa.com.br/":    "https://chat.empresa.com.br",
		"https://chat.empresa.com.br/w":    "https://chat.empresa.com.br",
		"https://chat.empresa.com.br:443":  "https://chat.empresa.com.br",
		"https://chat.empresa.com.br:8443": "https://chat.empresa.com.br:8443",
		"pauta.ação.com.br":                "https://pauta.xn--ao-siap.com.br",
		"http://localhost:8000":            "http://localhost:8000",
		"http://chat.empresa.com.br":       "",
		"http://localhost.mau.example":     "",
		"ftp://chat.empresa.com.br":        "",
		"":                                 "",
	} {
		if got, err := normalize(typed); got != want || (err == nil) != (want != "") {
			t.Errorf("normalize(%q) = %q, %v; want %q", typed, got, err, want)
		}
	}
}

func TestConnectKeepsOnlyAPautaServer(t *testing.T) {
	product := "outro"
	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/server" {
			http.NotFound(w, r)

			return
		}
		w.Write([]byte(`{"product":"` + product + `"}`))
	}))
	defer web.Close()
	file := filepath.Join(t.TempDir(), "pauta", "server")
	opened := ""
	s := &Server{file: file, open: func(address string) error { opened = address; return nil }}

	if err := s.Connect(context.Background(), web.URL); err == nil || opened != "" {
		t.Fatalf("connected to a site that isn't Pauta: %v", err)
	}
	product = "pauta"
	if err := s.Connect(context.Background(), web.URL+"/login"); err != nil || opened != web.URL {
		t.Fatalf("Connect = %v, opened %q", err, opened)
	}
	again := &Server{file: file}
	again.load()
	if got := again.Status(); got.Address != web.URL || got.Failed {
		t.Errorf("after a restart: %+v", got)
	}
}

func TestOnlyTheServersOwnPagesStayInTheWindow(t *testing.T) {
	const base = "https://chat.empresa.com.br"
	for raw, want := range map[string]place{
		base + "/w/atlas/c/2?from=1#m-1":            page,
		base:                                        page,
		base + "/w/atlas/files/7":                   file,
		base + "/superadmin/history/export":         page,
		base + "/connect":                           connect,
		"https://chat.empresa.com.br.mau.example/x": outside,
		"https://chat.empresa.com.br@mau.example/x": outside,
		"http://chat.empresa.com.br/w/atlas":        outside,
		"https://exemplo.com/connect":               outside,
		"file:///etc/passwd":                        outside,
		"mygo://localhost/":                         outside,
	} {
		if got := locate(base, raw); got != want {
			t.Errorf("locate(%q) = %v, want %v", raw, got, want)
		}
	}
}

func TestAFileLinkCarriesTheLoginOnlyToTheServer(t *testing.T) {
	storage := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("the app followed the link to the storage")
	}))
	defer storage.Close()
	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		target := storage.URL + "/ata.pdf?assinatura=1"
		if c, err := r.Cookie("session"); err != nil || c.Value != "abc" {
			target = "/login"
		}
		http.Redirect(w, r, target, http.StatusFound)
	}))
	defer web.Close()
	link := web.URL + "/w/atlas/files/7"

	got, err := signedLink(context.Background(), link, []*http.Cookie{{Name: "session", Value: "abc"}})
	if err != nil || got != storage.URL+"/ata.pdf?assinatura=1" {
		t.Errorf("signedLink = %q, %v", got, err)
	}
	if got, err := signedLink(context.Background(), link, nil); err == nil {
		t.Errorf("without a login it gave %q", got)
	}
}

func TestADropCarriesTheFilesAndRefusesFoldersAndHugeOnes(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "ata </script>.txt")
	if err := os.WriteFile(path, []byte("ata"), 0o600); err != nil {
		t.Skip("this system takes no such name")
	}
	script, err := dropScript([]string{path}, 10, 20)
	if err != nil || !strings.Contains(script, "YXRh") || !strings.HasSuffix(script, ", 10, 20)") {
		t.Errorf("dropScript = %q, %v", script, err)
	}
	if _, err := dropScript([]string{dir}, 0, 0); err == nil {
		t.Error("a folder was taken as a file")
	}
	huge := filepath.Join(dir, "video.mp4")
	if err := os.WriteFile(huge, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(huge, maxDrop+1); err != nil {
		t.Fatal(err)
	}
	if _, err := dropScript([]string{huge}, 0, 0); err == nil {
		t.Error("a file too large to hand to the page was read")
	}
}

func TestADownloadNeverReplacesAFileNorLeavesHalfOfOne(t *testing.T) {
	status := http.StatusOK
	storage := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/cortado.txt" {
			w.Header().Set("Content-Length", "100")
		}
		w.WriteHeader(status)
		w.Write([]byte("novo"))
	}))
	defer storage.Close()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "ata.txt"), []byte("antigo"), 0o600); err != nil {
		t.Fatal(err)
	}

	path, err := download(context.Background(), dir, storage.URL+"/pauta/1/ata.txt?assinatura=1")
	if err != nil || path != filepath.Join(dir, "ata (1).txt") {
		t.Fatalf("download = %q, %v", path, err)
	}
	if old, _ := os.ReadFile(filepath.Join(dir, "ata.txt")); string(old) != "antigo" {
		t.Errorf("the file already there became %q", old)
	}
	if _, err := download(context.Background(), dir, storage.URL+"/cortado.txt"); err == nil {
		t.Error("a download cut short passed")
	}
	status = http.StatusForbidden
	if _, err := download(context.Background(), dir, storage.URL+"/vencido.txt"); err == nil {
		t.Error("an expired link passed")
	}
	if left, _ := os.ReadDir(dir); len(left) != 2 {
		t.Errorf("left behind: %v", left)
	}
}

func TestConnectFollowsTheServerToItsRealAddress(t *testing.T) {
	real := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"product":"pauta"}`))
	}))
	defer real.Close()
	old := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, real.URL+r.URL.Path, http.StatusMovedPermanently)
	}))
	defer old.Close()
	s := &Server{file: filepath.Join(t.TempDir(), "server"), open: func(string) error { return nil }}

	if err := s.Connect(context.Background(), old.URL); err != nil || s.Status().Address != real.URL {
		t.Errorf("Connect = %v, kept %q", err, s.Status().Address)
	}
}

func TestWarningsAreInThePagesLanguage(t *testing.T) {
	const text = "Couldn't read the file."
	for tag, want := range map[string]string{"pt-BR": "Não foi possível ler o arquivo.", "es": "No se pudo leer el archivo.", "en": text, "": text} {
		if got := translate(tag, text); got != want {
			t.Errorf("translate(%q) = %q, want %q", tag, got, want)
		}
	}
	for text := range translations["pt"] {
		if translations["es"][text] == "" {
			t.Errorf("%q has no Spanish", text)
		}
	}
}
