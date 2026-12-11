// Command memtest is a bare MyGo window, to compare RunDeck's footprint
// with the toolkit's own baseline.
//
//	go run ./dev/memtest
package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "baseline",
			Width:   1180,
			Height:  820,
			Content: ui.View(func() { ui.Text("baseline") }),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
