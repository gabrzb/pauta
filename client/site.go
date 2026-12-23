package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/idna"
)

// Server is the company's Pauta server, whose site the window shows. Only the
// connection page may call it: the site is another origin, which MyGo refuses.
type Server struct {
	file string
	open func(address string) error

	mu      sync.Mutex
	address string
	failed  bool
}

// Status is what the connection page starts from.
type Status struct {
	Address string `json:"address"`
	// Failed says that the server at Address didn't answer.
	Failed bool `json:"failed"`
}

func (s *Server) Status() Status {
	s.mu.Lock()
	defer s.mu.Unlock()

	return Status{Address: s.address, Failed: s.failed}
}

// Connect checks that a Pauta server answers at the address, keeps it and opens
// its site.
func (s *Server) Connect(ctx context.Context, address string) error {
	base, err := normalize(address)
	if err != nil {
		return err
	}
	if base, err = check(ctx, base); err != nil {
		return err
	}
	s.set(base, false)
	if err := os.MkdirAll(filepath.Dir(s.file), 0o700); err != nil {
		log.Println("keeping the address:", err)
	} else if err := os.WriteFile(s.file, []byte(base), 0o600); err != nil {
		log.Println("keeping the address:", err)
	}

	return s.open(base)
}

func (s *Server) set(address string, failed bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.address, s.failed = address, failed
}

func (s *Server) load() {
	data, err := os.ReadFile(s.file)
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			log.Println("reading the address:", err)
		}

		return
	}
	if base, err := normalize(string(data)); err == nil {
		s.set(base, false)
	}
}

// check returns the address the server answers at, which may have moved.
func check(ctx context.Context, base string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/api/v1/server", nil)
	if err != nil {
		return "", err
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Println("connecting:", err)

		return "", errors.New("Não foi possível falar com o servidor. Confira o endereço e sua conexão.")
	}
	defer res.Body.Close()
	var info struct {
		Product string `json:"product"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&info); err != nil || info.Product != "pauta" {
		return "", errors.New("Não há um servidor do Pauta neste endereço.")
	}

	return normalize(res.Request.URL.String())
}

// normalize takes what people type, such as "chat.empresa.com.br/", and only
// allows plain http to this same machine.
func normalize(address string) (string, error) {
	invalid := errors.New("Digite o endereço do servidor, como chat.empresa.com.br.")
	address = strings.TrimSpace(address)
	if address == "" {
		return "", invalid
	}
	if !strings.Contains(address, "://") {
		address = "https://" + address
	}
	u, err := url.Parse(address)
	if err != nil || u.Hostname() == "" || strings.ContainsAny(u.Host, " ") {
		return "", invalid
	}
	local := u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1"
	if u.Scheme != "https" && (u.Scheme != "http" || !local) {
		return "", errors.New("O endereço precisa começar com https://.")
	}
	// The web view reports addresses this way: without accents or the usual port.
	host, err := idna.Lookup.ToASCII(u.Hostname())
	if err != nil {
		return "", invalid
	}
	if port := u.Port(); port != "" && (u.Scheme != "https" || port != "443") {
		host += ":" + port
	}

	return u.Scheme + "://" + host, nil
}

// place is where an address leads, seen from the server's site.
type place int

const (
	outside place = iota
	page
	file
	// connect is the site's link back to the connection page.
	connect
)

var filePath = regexp.MustCompile(`^/w/[^/]+/files/\d+$`)

func locate(base, raw string) place {
	u, err := url.Parse(raw)
	if err != nil || base == "" || u.User != nil || u.Scheme+"://"+strings.ToLower(u.Host) != base {
		return outside
	}
	switch {
	case u.Path == "/connect":
		return connect
	case filePath.MatchString(u.Path):
		return file
	}

	return page
}

// signedLink exchanges a file's address in the site for the storage's short-lived
// one, which the browser opens without the login.
func signedLink(ctx context.Context, link string, login []*http.Cookie) (string, error) {
	failed := errors.New("Não foi possível abrir o arquivo. Tente de novo.")
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, link, nil)
	if err != nil {
		return "", failed
	}
	for _, c := range login {
		req.AddCookie(c)
	}
	client := http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(req)
	if err != nil {
		log.Println("opening a file:", err)

		return "", failed
	}
	res.Body.Close()
	target, err := res.Location()
	if err != nil || target.Path == "/login" || !isWeb(target.String()) {
		log.Println("opening a file: status", res.StatusCode)

		return "", failed
	}

	return target.String(), nil
}

// download saves a signed link's file in dir, under a name no file there has.
func download(ctx context.Context, dir, signed string) (string, error) {
	failed := errors.New("Não foi possível baixar o arquivo. Tente de novo.")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, signed, nil)
	if err != nil {
		return "", failed
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Println("downloading:", err)

		return "", failed
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		log.Println("downloading: status", res.StatusCode)

		return "", failed
	}

	name := filepath.Base(filepath.FromSlash(req.URL.Path))
	ext := filepath.Ext(name)
	path := filepath.Join(dir, name)
	out, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	for n := 1; errors.Is(err, fs.ErrExist); n++ {
		path = filepath.Join(dir, fmt.Sprintf("%s (%d)%s", strings.TrimSuffix(name, ext), n, ext))
		out, err = os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	}
	if err != nil {
		log.Println("downloading:", err)

		return "", failed
	}
	_, err = io.Copy(out, res.Body)
	if err = errors.Join(err, out.Close()); err != nil {
		log.Println("downloading:", errors.Join(err, os.Remove(path)))

		return "", failed
	}

	return path, nil
}

func isWeb(raw string) bool {
	return strings.HasPrefix(raw, "https://") || strings.HasPrefix(raw, "http://")
}

const maxDrop = 100 << 20

// dropScript repeats in the page a drop whose files WebKitGTK hides from it.
func dropScript(paths []string, x, y int) (string, error) {
	type dropped struct {
		Name string `json:"name"`
		Type string `json:"type"`
		Data []byte `json:"data"`
	}
	var files []dropped
	var total int64
	for _, path := range paths {
		info, err := os.Stat(path)
		if err != nil {
			log.Println("reading a dropped file:", err)

			return "", errors.New("Não foi possível ler o arquivo.")
		}
		if !info.Mode().IsRegular() {
			return "", errors.New("Não dá para anexar uma pasta. Arraste os arquivos dela.")
		}
		if total += info.Size(); total > maxDrop {
			return "", errors.New("Estes arquivos são grandes demais para arrastar. Use o botão de anexar.")
		}
		data, err := os.ReadFile(path)
		if err != nil {
			log.Println("reading a dropped file:", err)

			return "", errors.New("Não foi possível ler o arquivo.")
		}
		files = append(files, dropped{filepath.Base(path), mime.TypeByExtension(filepath.Ext(path)), data})
	}
	list, err := json.Marshal(files)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf(`((files, x, y) => {
	const data = new DataTransfer();
	for (const f of files)
		data.items.add(new File([Uint8Array.from(atob(f.data), (c) => c.charCodeAt(0))], f.name, { type: f.type }));
	const event = new DragEvent('drop', { bubbles: true, cancelable: true });
	Object.defineProperty(event, 'dataTransfer', { value: data });
	document.elementFromPoint(x, y)?.dispatchEvent(event);
})(%s, %d, %d)`, list, x, y), nil
}
