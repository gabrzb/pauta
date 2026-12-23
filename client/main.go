// Pauta for desktops and phones: a window that talks to a company's own server.
package main

import (
	"log"
	"os"

	"github.com/egoist/mygo"
)

func main() {
	server := newServer(mygo.Secrets)
	server.signedOut = func() { SignedOut.Broadcast(true) }
	mygo.Bind(server)
	if dir, err := downloads(); err == nil {
		if err := os.RemoveAll(dir); err != nil {
			log.Println("clearing old downloads:", err)
		}
	}

	mygo.App.WhenReady(func() {
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:           "Pauta",
			Width:           1100,
			Height:          720,
			MinWidth:        360,
			MinHeight:       480,
			BackgroundColor: "light-dark(#fafaf9, #1c1917)",
			StateKey:        "main",
			URL:             "/",
		})
		win.OnFileDrop(func(e *mygo.FileDropEvent) { _ = FilesDropped.Emit(win, server.dropped(e)) })
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
