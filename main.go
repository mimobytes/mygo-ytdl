package main

import (
	"context"
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/lrstanley/go-ytdlp"

	"ytdlr/internal/uiapp"
)

func main() {
	ytdlp.MustInstall(context.Background(), nil)

	a := uiapp.New()
	defer a.Cleanup()

	mygo.App.WhenReady(func() {
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:     "ytdlr",
			Width:     860,
			Height:    660,
			MinWidth:  620,
			MinHeight: 460,
			StateKey:  "main",
			Content:   ui.View(a.MainView),
		})
		a.SetWindow(win)
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
