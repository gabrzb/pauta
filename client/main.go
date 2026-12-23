// Pauta for desktops and phones: a window onto the site of a company's own server.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/egoist/mygo"
)

func main() {
	server := &Server{}
	mygo.Bind(server)

	mygo.App.WhenReady(func() {
		dir, err := mygo.App.Path(mygo.PathUserData)
		if err != nil {
			log.Fatal(err)
		}
		server.file = filepath.Join(dir, "server")
		server.load()
		start := server.Status().Address
		if start == "" {
			start = "/"
		}
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:           "Pauta",
			Width:           1280,
			Height:          800,
			MinWidth:        360,
			MinHeight:       480,
			BackgroundColor: "light-dark(#fafaf9, #1c1917)",
			StateKey:        "main",
			URL:             start,
			// The site offers "Trocar de servidor" to this name.
			Page: mygo.PageOptions{UserAgentSuffix: "PautaApp", PreloadScript: preload()},
		})
		server.open = win.Page().LoadURL
		watch(win, server)
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

// preload spares WebKitGTK the site's page transitions: MyGo has it draw without
// OpenGL, where startViewTransition aborts the web process.
func preload() string {
	if runtime.GOOS != "linux" {
		return ""
	}

	return "Document.prototype.startViewTransition = undefined"
}

// watch keeps the window on the server's site and gives the site what a
// browser would.
func watch(win *mygo.Window, server *Server) {
	site := win.Page()
	site.OnWillNavigate(func(e *mygo.NavigateEvent) {
		switch base := server.Status().Address; locate(base, e.URL) {
		case page:
		case connect:
			e.PreventDefault()
			show(site, "/")
		case file:
			// Only the site's "Baixar" leads here: every other link to a file
			// opens a new window. The web view would follow its redirect to
			// the storage's page instead of downloading.
			e.PreventDefault()
			go openFile(win, e.URL, runtime.GOOS != "android" && runtime.GOOS != "ios")
		case outside:
			// The connection page itself, which vite reloads in development.
			if u, err := url.Parse(site.URL()); err == nil && locate(u.Scheme+"://"+u.Host, e.URL) != outside {
				return
			}
			e.PreventDefault()
			openOutside(e.URL)
		}
	})
	site.SetWindowOpenHandler(func(req mygo.WindowOpenRequest) *mygo.WindowOptions {
		switch locate(server.Status().Address, req.URL) {
		case page:
			show(site, req.URL)
		case connect:
			show(site, "/")
		case file:
			go openFile(win, req.URL, false)
		case outside:
			openOutside(req.URL)
		}

		return nil
	})
	site.OnDidFailLoad(func(e *mygo.LoadError) {
		if base := server.Status().Address; locate(base, e.URL) != outside {
			log.Println("loading the site:", e)
			server.set(base, true)
			// WebKitGTK still puts its own error page up after this, over
			// whatever loads before it.
			time.AfterFunc(200*time.Millisecond, func() { show(site, "/") })
		}
	})
	site.OnDownloadDone(func(d *mygo.Download) {
		if d.Err != nil {
			log.Println("downloading:", d.Err)
			go warn(win, errors.New("Não foi possível baixar o arquivo. Tente de novo."))

			return
		}
		go mygo.Shell.ShowItemInFolder(d.Path)
	})
	site.SetPermissionHandler(func(req mygo.PermissionRequest) bool {
		return locate(server.Status().Address, req.Origin) != outside &&
			len(req.Permissions) == 1 && req.Permissions[0] == mygo.PermissionNotifications
	})
	if runtime.GOOS == "linux" {
		win.OnFileDrop(func(e *mygo.FileDropEvent) {
			if locate(server.Status().Address, site.URL()) == outside {
				return
			}
			go func() {
				script, err := dropScript(e.Paths, e.X, e.Y)
				if err != nil {
					warn(win, err)
				} else if _, err := site.Eval(script); err != nil {
					log.Println("handing a drop to the page:", err)
				}
			}()
		})
	}
}

func show(site *mygo.Page, address string) {
	if err := site.LoadURL(address); err != nil {
		log.Println("loading:", err)
	}
}

func openOutside(address string) {
	if !isWeb(address) {
		return
	}
	go func() {
		if err := mygo.Shell.OpenExternal(address); err != nil {
			log.Println("opening the browser:", err)
		}
	}()
}

// openFile shows a file of the site in the browser, or saves it in Downloads,
// which phones don't share with apps.
func openFile(win *mygo.Window, link string, save bool) {
	cookies, err := mygo.Cookies.List(mygo.CookieFilter{URL: link})
	if err != nil {
		log.Println("reading the login:", err)
	}
	var login []*http.Cookie
	for _, c := range cookies {
		login = append(login, &http.Cookie{Name: c.Name, Value: c.Value})
	}
	signed, err := signedLink(context.Background(), link, login)
	if err != nil {
		warn(win, err)

		return
	}
	if !save {
		openOutside(signed)

		return
	}
	dir, err := mygo.App.Path(mygo.PathDownloads)
	if err == nil {
		err = os.MkdirAll(dir, 0o755)
	}
	if err != nil {
		log.Println("finding Downloads:", err)
		openOutside(signed)

		return
	}
	path, err := download(context.Background(), dir, signed)
	if err != nil {
		warn(win, err)

		return
	}
	mygo.Shell.ShowItemInFolder(path)
}

func warn(win *mygo.Window, err error) {
	_, _ = mygo.Dialog.Message(mygo.MessageOptions{Parent: win, Type: mygo.MessageWarning, Title: "Pauta", Message: err.Error()})
}
