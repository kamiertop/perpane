package main

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type appearance int

const (
	sharedMode appearance = iota
	lightMode
	darkMode
)

func (e *editor) locked() bool { return e.busy.Get() || e.marks.Get() != nil }

// Each tab owns a draft. Switching tabs never merges or discards edits.
func (e *editor) editMode(target appearance) {
	if e.mode.Peek() == target || e.busy.Peek() {
		return
	}
	e.mode.Set(target)
	e.show(e.drafts[target])
	e.message.Set("")

}

func (e *editor) inactive() []*panel {
	if e.mode.Get() == darkMode {
		return e.drafts[lightMode]
	}
	return e.drafts[darkMode]
}

func readyCount(ps []*panel) int {
	n := 0
	for _, p := range ps {
		if p.photo.Get().Preview != nil {
			n++
		}
	}
	return n
}

func (e *editor) complete() bool {
	ps := e.panels.Get()
	return len(ps) > 0 && readyCount(ps) == len(ps) && (e.mode.Get() == sharedMode || readyCount(e.inactive()) == len(ps))
}

type side struct {
	name  string
	ready int
}

// sides lists how many screens have a picture, light before dark.
func (e *editor) sides() []side {
	current := readyCount(e.panels.Get())
	switch e.mode.Get() {
	case sharedMode:
		return []side{{"共用", current}}
	case lightMode:
		return []side{{"浅色", current}, {"深色", readyCount(e.inactive())}}
	}
	return []side{{"浅色", readyCount(e.inactive())}, {"深色", current}}
}

func (e *editor) progress() {
	ui.Dynamic(func() {
		n := len(e.panels.Get())
		if n == 0 {
			return
		}
		ui.Row().Style(s.Gap(6)).Children(func() {
			for _, sd := range e.sides() {
				done := sd.ready == n
				bg, fg := s.Palette.SurfaceHover, s.Palette.TextMuted
				if done {
					bg, fg = accentTint, s.Palette.Text
				}
				ui.Row().Style(s.Height(26), s.Padding(0, 10), s.Gap(4), s.Radius(13), s.Align(s.Center), s.Background(bg)).Children(func() {
					if done {
						ui.Text("✓").Style(s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(fg))
					}
					ui.Text(fmt.Sprintf("%s %d/%d", sd.name, sd.ready, n)).Style(s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(fg), s.SingleLine(true))
				})
			}
		})
	})
}

// applyLabel names the tab being edited; the other side, already
// complete, is applied along with it.
func (e *editor) applyLabel() string {
	switch e.mode.Get() {
	case lightMode:
		return "应用浅色壁纸"
	case darkMode:
		return "应用深色壁纸"
	}
	return "应用壁纸"
}

var modeNames = [...]string{"深浅共用", "浅色", "深色"}

func (e *editor) appearanceBar() {
	ui.Dynamic(func() {
		modeSwitch(modeNames[:], int(e.mode.Get()), 82,
			func(int) bool { return e.busy.Get() || len(e.panels.Get()) == 0 },
			func(index int) { e.editMode(appearance(index)) })
	})
}
