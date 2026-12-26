//go:build e2e

package e2e

import (
	"bufio"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

const identifier = "app.pauta.client"

// platform is android or ios for a phone; otherwise the system the test runs on.
func platform() string {
	if p := os.Getenv("PAUTA_PLATFORM"); p != "" {
		return p
	}

	return runtime.GOOS
}

type app struct {
	t    *testing.T
	path string
	home string
	stop func()
	dial func() (net.Conn, error)
	conn net.Conn
	in   *bufio.Reader
}

func newApp(t *testing.T, ports ...string) *app {
	path := os.Getenv("PAUTA_APP")
	if path == "" {
		t.Fatal("PAUTA_APP must name the app to test")
	}
	a := &app{t: t, path: path, home: t.TempDir()}
	switch platform() {
	case "android":
		run(t, "adb", "install", "-r", "-t", path)
		run(t, "adb", "shell", "pm", "clear", identifier)
		for _, port := range ports {
			run(t, "adb", "reverse", "tcp:"+port, "tcp:"+port)
		}
	case "ios":
		_ = exec.Command("xcrun", "simctl", "uninstall", "booted", identifier).Run()
		run(t, "xcrun", "simctl", "install", "booted", path)
	}
	t.Cleanup(func() {
		if t.Failed() {
			a.screenshot()
		}
		a.close()
	})

	return a
}

func (a *app) open() {
	a.t.Helper()
	network, address := "unix", filepath.Join(os.TempDir(), fmt.Sprintf("pauta-%d.sock", time.Now().UnixNano()))
	switch platform() {
	case "android":
		run(a.t, "adb", "shell", "am start -W -n "+identifier+"/dev.mygo.MyGoActivity --es mygo.env 'MYGO_AUTOMATION=@pauta'")
		network, address = "tcp", "127.0.0.1:"+run(a.t, "adb", "forward", "tcp:0", "localabstract:pauta")
		a.stop = func() {
			_ = exec.Command("adb", "shell", "input", "keyevent", "HOME").Run()
			time.Sleep(5 * time.Second)
			_ = exec.Command("adb", "shell", "am", "force-stop", identifier).Run()
		}
	case "ios":
		cmd := exec.Command("xcrun", "simctl", "launch", "booted", identifier)
		cmd.Env = append(os.Environ(), "SIMCTL_CHILD_MYGO_AUTOMATION="+address)
		if out, err := cmd.CombinedOutput(); err != nil {
			a.t.Fatalf("launching: %v\n%s", err, out)
		}
		a.stop = func() { _ = exec.Command("xcrun", "simctl", "terminate", "booted", identifier).Run() }
	default:
		a.stop = start(a.t, a.path, a.env("MYGO_AUTOMATION="+address))
	}
	a.dial = func() (net.Conn, error) { return net.Dial(network, address) }
	for end := time.Now().Add(time.Minute); ; time.Sleep(300 * time.Millisecond) {
		_, err := a.call("windows", nil)
		if err == nil {
			return
		}
		if time.Now().After(end) {
			a.t.Fatalf("the app didn't open: %v", err)
		}
	}
}

func (a *app) hangUp() {
	if a.conn != nil {
		a.conn.Close()
		a.conn = nil
	}
}

func (a *app) close() {
	a.hangUp()
	if a.stop != nil {
		a.stop()
		a.stop = nil
	}
}

func (a *app) env(more ...string) []string {
	env := append(os.Environ(), more...)
	if runtime.GOOS == "linux" {
		env = append(env, "HOME="+a.home, "XDG_CONFIG_HOME="+a.home+"/.config",
			"XDG_DATA_HOME="+a.home+"/.local/share", "XDG_CACHE_HOME="+a.home+"/.cache")
	}

	return env
}

func start(t *testing.T, path string, env []string) func() {
	t.Helper()
	cmd := exec.Command(path)
	cmd.Env, cmd.Stdout, cmd.Stderr = env, os.Stderr, os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() { _ = cmd.Wait(); close(done) }()

	return func() {
		if runtime.GOOS == "windows" {
			_ = exec.Command("taskkill", "/PID", fmt.Sprint(cmd.Process.Pid)).Run()
		} else {
			_ = cmd.Process.Signal(os.Interrupt)
		}
		select {
		case <-done:
		case <-time.After(10 * time.Second):
			_ = cmd.Process.Kill()
			<-done
		}
	}
}

func (a *app) call(method string, params any) (json.RawMessage, error) {
	line, err := json.Marshal(map[string]any{"id": 1, "method": method, "params": params})
	if err != nil {
		return nil, err
	}
	answer, err := a.ask(append(line, '\n'))
	if err != nil {
		// A page that leaves never answers, and holds up what its connection asks next.
		a.hangUp()

		return nil, err
	}
	var res struct {
		Result json.RawMessage
		Error  *struct{ Message string }
	}
	if err := json.Unmarshal(answer, &res); err != nil {
		return nil, err
	}
	if res.Error != nil {
		return nil, errors.New(res.Error.Message)
	}

	return res.Result, nil
}

func (a *app) ask(line []byte) ([]byte, error) {
	if a.conn == nil {
		conn, err := a.dial()
		if err != nil {
			return nil, err
		}
		a.conn, a.in = conn, bufio.NewReader(conn)
	}
	if err := a.conn.SetDeadline(time.Now().Add(10 * time.Second)); err != nil {
		return nil, err
	}
	if _, err := a.conn.Write(line); err != nil {
		return nil, err
	}

	return a.in.ReadBytes('\n')
}

// until runs a script until what it returns is true; %q arguments fill the script.
func (a *app) until(what, script string, args ...any) {
	a.t.Helper()
	quoted := make([]any, len(args))
	for i, arg := range args {
		data, _ := json.Marshal(arg)
		quoted[i] = string(data)
	}
	script = fmt.Sprintf(script, quoted...)
	var last string
	for end := time.Now().Add(90 * time.Second); time.Now().Before(end); time.Sleep(300 * time.Millisecond) {
		result, err := a.call("eval", map[string]any{"script": script})
		var res struct{ Value any }
		if err == nil {
			err = json.Unmarshal(result, &res)
		}
		if err == nil && res.Value == true {
			return
		}
		last = fmt.Sprint(res.Value, " ", err)
	}
	page, _ := a.call("eval", map[string]any{"script": "location.href + '\\n' + document.body.innerText.slice(0, 1500)"})
	a.t.Fatalf("%s: gave up (%s)\n%s", what, last, page)
}

// The connection page is in the device's language, so each language's text is given.
func (a *app) sees(texts ...string) {
	a.t.Helper()
	a.until("waiting for "+texts[0], `%s.some((text) => document.body.innerText.includes(text))`, texts)
}

func (a *app) at(path string) {
	a.t.Helper()
	a.until("waiting for the page "+path, `location.pathname.startsWith(%s)`, path)
}

func (a *app) fill(selector, value string) {
	a.t.Helper()
	a.until("filling "+selector, `(() => {
	const el = document.querySelector(%s);
	if (!el) return false;
	Object.getOwnPropertyDescriptor(Object.getPrototypeOf(el), 'value').set.call(el, %s);
	el.dispatchEvent(new Event('input', { bubbles: true }));
	return true;
})()`, selector, value)
}

func (a *app) press(labels ...string) {
	a.t.Helper()
	a.until("pressing "+labels[0], `(() => {
	const labels = %s;
	const el = [...document.querySelectorAll('button, a')].find(
		(b) => !b.disabled && labels.includes(b.getAttribute('aria-label') ?? b.textContent.trim()),
	);
	el?.click();
	return !!el;
})()`, labels)
}

func (a *app) screenshot() {
	dir := os.Getenv("PAUTA_SCREENSHOTS")
	if a.stop == nil || dir == "" {
		return
	}
	result, err := a.call("capture", nil)
	var shot struct{ PNG string }
	if err != nil || json.Unmarshal(result, &shot) != nil {
		a.t.Log("no screenshot:", err)

		return
	}
	png, _ := base64.StdEncoding.DecodeString(shot.PNG)
	if err := errors.Join(os.MkdirAll(dir, 0o755), os.WriteFile(filepath.Join(dir, platform()+".png"), png, 0o644)); err != nil {
		a.t.Log("no screenshot:", err)
	}
}

// downloaded is what the app saved under name. A phone keeps it for the system's save sheet.
func (a *app) downloaded(name string) ([]byte, error) {
	switch platform() {
	case "android":
		return exec.Command("adb", "exec-out", "run-as", identifier, "cat", "cache/files/"+name).Output()
	case "ios":
		data, err := exec.Command("xcrun", "simctl", "get_app_container", "booted", identifier, "data").Output()
		if err != nil {
			return nil, err
		}

		return os.ReadFile(filepath.Join(strings.TrimSpace(string(data)), "tmp", "files", name))
	case "linux":
		return os.ReadFile(filepath.Join(a.home, "Downloads", name))
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	return os.ReadFile(filepath.Join(home, "Downloads", name))
}

func run(t *testing.T, name string, args ...string) string {
	t.Helper()
	out, err := exec.Command(name, args...).CombinedOutput()
	if err != nil {
		t.Fatalf("%s %s: %v\n%s", name, strings.Join(args, " "), err, out)
	}

	return strings.TrimSpace(string(out))
}
