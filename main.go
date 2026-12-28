package main

import (
	_ "embed"
	"encoding/json"
	"flag"
	"log"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

//go:embed packaging/perpane.svg
var logo []byte

func main() {
	list := flag.Bool("list", false, "输出 GNOME 显示器布局")
	flag.Parse()
	if *list {
		screens, e := detect()
		if e != nil {
			log.Fatal(e)
		}
		if err := json.NewEncoder(os.Stdout).Encode(screens); err != nil {
			log.Fatal(err)
		}
		return
	}
	dir, e := os.UserConfigDir()
	if e != nil {
		log.Fatal(e)
	}
	m := &Manager{dir: filepath.Join(dir, "perpane")}
	mygo.App.SetName("Perpane")
	mygo.App.WhenReady(func() {
		m.window = mygo.NewWindow(mygo.WindowOptions{
			Title: "Perpane", Width: 1000, Height: 710, MinWidth: 720, MinHeight: 540,
			TitleBarStyle: mygo.TitleBarHidden, HideWindowButtons: true,
			DisableShadow: true, Transparent: true, CornerRadius: windowRadius,
			Content: ui.View(m.mount),
		})
	})
	if e = mygo.App.Run(); e != nil {
		log.Fatal(e)
	}
}

func (m *Manager) mount() {
	editor := newEditor(m)
	editor.view()
	ui.Current().Post(editor.reload)
}
