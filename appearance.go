package main

import (
	"fmt"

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

func (e *editor) progress() string {
	ps := e.panels.Get()
	n := len(ps)
	if n == 0 {
		return ""
	}
	day := readyCount(ps)
	if e.mode.Get() == sharedMode {
		return fmt.Sprintf("共用 %d/%d", day, n)
	}
	night := readyCount(e.inactive())
	if e.mode.Get() == darkMode {
		day, night = night, day
	}
	return fmt.Sprintf("浅色 %d/%d   深色 %d/%d", day, n, night, n)
}

var modeNames = [...]string{"深浅共用", "浅色", "深色"}

func (e *editor) appearanceBar() {
	ui.Dynamic(func() {
		modeSwitch(modeNames[:], int(e.mode.Get()), 82,
			func(int) bool { return e.busy.Get() || len(e.panels.Get()) == 0 },
			func(index int) { e.editMode(appearance(index)) })
	})
}
