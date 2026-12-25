//go:build e2e

package e2e

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// The package people install has no automation, so a server tells whether its window opened the site.
func TestInstalledPackage(t *testing.T) {
	path := os.Getenv("PAUTA_APP")
	if platform() == "android" {
		_ = exec.Command("adb", "uninstall", identifier).Run()
		run(t, "adb", "install", path)
		run(t, "adb", "shell", "am", "start", "-W", "-n", identifier+"/dev.mygo.MyGoActivity")
		time.Sleep(10 * time.Second)
		run(t, "adb", "shell", "pidof", identifier)
		if front := run(t, "adb", "shell", "dumpsys activity activities | grep -i resumedactivity"); !strings.Contains(front, identifier) {
			t.Fatalf("in front: %s", front)
		}

		return
	}

	visited := make(chan struct{}, 100)
	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.UserAgent(), "PautaApp") {
			visited <- struct{}{}
		}
	}))
	defer web.Close()
	a := &app{t: t, home: t.TempDir()}
	config := filepath.Join(a.home, ".config")
	if runtime.GOOS != "linux" {
		var err error
		if config, err = os.UserConfigDir(); err != nil {
			t.Fatal(err)
		}
	}
	server := filepath.Join(config, "Pauta", "server")
	if err := os.MkdirAll(filepath.Dir(server), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(server, []byte(web.URL), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := exec.LookPath(path); err != nil {
		t.Fatal(err)
	}
	defer start(t, path, a.env())()
	select {
	case <-visited:
	case <-time.After(time.Minute):
		t.Fatal("the window never opened the site")
	}
}
