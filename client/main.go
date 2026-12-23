// Pauta for desktops and phones: a window that talks to a company's own server.
package main

import (
	"log"

	"github.com/egoist/mygo"
)

func main() {
	server := newServer(mygo.Secrets)
	server.signedOut = func() { SignedOut.Broadcast(true) }
	mygo.Bind(server)

	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:           "Pauta",
			Width:           1100,
			Height:          720,
			MinWidth:        360,
			MinHeight:       480,
			BackgroundColor: "light-dark(#fafaf9, #1c1917)",
			StateKey:        "main",
			URL:             "/",
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
