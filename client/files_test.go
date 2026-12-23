package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCleanName(t *testing.T) {
	for name, want := range map[string]string{
		"relatório final.pdf": "relatório final.pdf",
		"../../.bashrc":       "-..-.bashrc",
		`C:\x\fatura.pdf`:     "C--x-fatura.pdf",
		"fatura.pdf\x00.bat":  "fatura.pdf-.bat",
		"fatura.bat. .":       "fatura.bat",
		"..":                  "arquivo",
	} {
		if got := cleanName(name); got != want {
			t.Errorf("cleanName(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestOnlyDocumentsAreOpened(t *testing.T) {
	s := newServer(memory{})
	for _, name := range []string{"fatura.bat", "fatura.pdf.desktop", "fatura.bat. ", "leia-me", "pagina.html"} {
		if err := s.OpenFile(t.Context(), "atlas", "1", name); err == nil || !strings.Contains(err.Error(), "não abre este tipo") {
			t.Errorf("OpenFile(%q) = %v", name, err)
		}
	}
}

func TestAPickedFileGoesUpAndComesBackWithoutTheTokenLeaving(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	stored := ""
	storage := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			t.Error("the token went to the storage")
		}
		if r.Method == http.MethodPut {
			data, _ := io.ReadAll(r.Body)
			if r.Header.Get("Content-Type") != "text/plain" || r.ContentLength != int64(len(data)) {
				t.Errorf("uploaded as %q with length %d", r.Header.Get("Content-Type"), r.ContentLength)
			}
			stored = string(data)
		}
		io.WriteString(w, stored)
	}))
	defer storage.Close()
	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		answer := map[string]any{"url": storage.URL}
		if r.Method == http.MethodPost {
			answer = map[string]any{"id": 7, "url": storage.URL, "method": "PUT", "headers": map[string][]string{"Host": {"x"}, "Content-Type": {"text/plain"}}}
		}
		json.NewEncoder(w).Encode(answer)
	}))
	defer web.Close()
	path := filepath.Join(t.TempDir(), "ata.txt")
	if err := os.WriteFile(path, []byte("ata da reunião"), 0o600); err != nil {
		t.Fatal(err)
	}
	s := newServer(memory{})
	s.session = session{Address: web.URL, Token: "t"}

	var sent []int
	progress := func(percent int) { sent = append(sent, percent) }
	if _, err := s.upload(t.Context(), "atlas", "1", path, progress); err == nil {
		t.Error("a path that nobody picked was sent")
	}
	picked, err := s.pick([]string{path})
	if err != nil || picked[0].Name != "ata.txt" {
		t.Fatalf("pick = %+v, %v", picked, err)
	}
	if id, err := s.upload(t.Context(), "atlas", "1", picked[0].ID, progress); err != nil || id != 7 {
		t.Fatalf("upload = %d, %v", id, err)
	}
	if len(sent) == 0 || sent[len(sent)-1] != 100 {
		t.Errorf("progress = %v", sent)
	}
	copied, err := s.download(t.Context(), "atlas", "7", "../ata.txt")
	if err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(copied); string(data) != "ata da reunião" || !strings.HasPrefix(copied, os.Getenv("XDG_CACHE_HOME")) {
		t.Errorf("%s holds %q", copied, data)
	}
}

func TestProgressTellsEachPercentOnce(t *testing.T) {
	var sent []int
	r := &progress{Reader: strings.NewReader(strings.Repeat("a", 1000)), size: 1000, report: func(percent int) { sent = append(sent, percent) }}
	if _, err := io.CopyBuffer(struct{ io.Writer }{io.Discard}, r, make([]byte, 3)); err != nil {
		t.Fatal(err)
	}
	if len(sent) != 100 || sent[0] != 1 || sent[99] != 100 {
		t.Errorf("progress = %v", sent)
	}
}

func TestAPasteAttachesFilesOrAnImageButNeverText(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	path := filepath.Join(t.TempDir(), "ata.txt")
	if err := os.WriteFile(path, []byte("ata"), 0o600); err != nil {
		t.Fatal(err)
	}
	s := newServer(memory{})

	files, err := s.paste([]string{path}, path, nil)
	if err != nil || len(files) != 1 || files[0].Name != "ata.txt" {
		t.Errorf("pasting a file = %+v, %v", files, err)
	}
	files, err = s.paste(nil, "", []byte("png"))
	if err != nil || len(files) != 1 || files[0].Name != "imagem.png" || files[0].Size != 3 {
		t.Errorf("pasting an image = %+v, %v", files, err)
	}
	// Spreadsheets copy cells as text and as a picture of them.
	files, err = s.paste(nil, "a\tb", []byte("png"))
	if err != nil || len(files) != 0 {
		t.Errorf("pasting cells = %+v, %v", files, err)
	}
	if _, err := s.pick([]string{t.TempDir()}); err == nil {
		t.Error("a folder was taken as a file")
	}
}
