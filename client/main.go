package main

import (
	"context"
	"errors"
	"fmt"
	"image/color"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/egoist/mygo"
)

const background = "light-dark(#fafaf9, #1c1917)"

func main() {
	server := &Server{}
	mygo.Bind(server)

	if runtime.GOOS == "android" {
		mygo.Power.OnSuspend(func() { go keepLogin() })
	}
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
			BackgroundColor: background,
			StateKey:        "main",
			URL:             start,
			Page:            mygo.PageOptions{UserAgentSuffix: "PautaApp", PreloadScript: preload()},
		})
		server.open = win.Page().LoadURL
		watch(win, server)
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

// WebKitGTK without OpenGL, as MyGo runs it, aborts on startViewTransition.
func preload() string {
	if runtime.GOOS != "linux" {
		return ""
	}

	return "Document.prototype.startViewTransition = undefined"
}

// Android keeps new cookies in memory for a while; deleting any cookie writes them all.
func keepLogin() {
	if err := mygo.Cookies.Delete(mygo.Cookie{Name: "none", Domain: "localhost", Path: "/"}); err != nil {
		log.Println("keeping the login:", err)
	}
}

func watch(win *mygo.Window, server *Server) {
	site := win.Page()
	site.OnThemeColorChanged(func(c color.NRGBA, ok bool) {
		behind, bars := background, mygo.BarStyleAuto
		if ok {
			behind = fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
			bars = mygo.BarStyleDark
			if color.GrayModel.Convert(c).(color.Gray).Y < 128 {
				bars = mygo.BarStyleLight
			}
		}
		mygo.SystemBars.SetStyle(bars)
		if err := win.SetBackgroundColor(behind); err != nil {
			log.Println("changing the background:", err)
		}
	})
	site.OnWillNavigate(func(e *mygo.NavigateEvent) {
		switch base := server.Status().Address; locate(base, e.URL) {
		case page:
		case connect:
			e.PreventDefault()
			show(site, "/")
		case file:
			e.PreventDefault()
			go openFile(win, e.URL)
		case outside:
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
			go openFile(win, req.URL)
		case outside:
			openOutside(req.URL)
		}

		return nil
	})
	site.OnDidFailLoad(func(e *mygo.LoadError) {
		log.Println("loading the site:", e)
		// iOS doesn't say which address failed.
		if base := server.Status().Address; base != "" && (e.URL == "" || locate(base, e.URL) != outside) {
			server.set(base, true)
			// WebKitGTK still shows its own error page after this.
			time.AfterFunc(200*time.Millisecond, func() { show(site, "/") })
		}
	})
	site.OnDownloadDone(func(d *mygo.Download) {
		if d.Err != nil {
			log.Println("downloading:", d.Err)
			go warn(win, errors.New("Couldn't download the file. Try again."))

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

func openFile(win *mygo.Window, link string) {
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
	phone := runtime.GOOS == "android" || runtime.GOOS == "ios"
	dir, err := folder(phone)
	if err != nil {
		log.Println("finding where to download:", err)
		warn(win, errors.New("Couldn't download the file. Try again."))

		return
	}
	path, err := download(context.Background(), dir, signed)
	if err != nil {
		warn(win, err)

		return
	}
	if !phone {
		mygo.Shell.ShowItemInFolder(path)

		return
	}
	if strings.HasSuffix(link, "#share") {
		err = mygo.Share(mygo.ShareOptions{Files: []string{path}})
	} else {
		_, err = mygo.Dialog.SaveCopy(path, filepath.Base(path))
	}
	if err != nil {
		log.Println("handing over a file:", err)
		warn(win, errors.New("Couldn't save or share the file. Try again."))
	}
}

func folder(phone bool) (string, error) {
	if !phone {
		dir, err := mygo.App.Path(mygo.PathDownloads)
		if err != nil {
			return "", err
		}

		return dir, os.MkdirAll(dir, 0o755)
	}
	temp, err := mygo.App.Path(mygo.PathTemp)
	if err != nil {
		return "", err
	}
	dir := filepath.Join(temp, "files")
	if err := os.RemoveAll(dir); err != nil {
		return "", err
	}

	return dir, os.MkdirAll(dir, 0o700)
}

func warn(win *mygo.Window, err error) {
	language, _ := win.Page().Eval("document.documentElement.lang")
	tag, _ := language.(string)
	_, _ = mygo.Dialog.Message(mygo.MessageOptions{Parent: win, Type: mygo.MessageWarning, Title: "Pauta", Message: translate(tag, err.Error())})
}
