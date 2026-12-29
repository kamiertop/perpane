package main

import (
	"maps"
	"slices"

	"github.com/egoist/mygo/ui"
)

// The slider, preview and persisted settings share the same order.
var fitOptions = [...]struct {
	key         string
	preview     ui.Fit
	label, hint string
}{
	{"cover", ui.Cover, "填满裁剪", "等比铺满，居中裁掉超出屏幕的部分"},
	{"contain", ui.Contain, "完整显示", "等比显示整张图片，空白处留黑边"},
	{"fill", ui.FillBox, "拉伸铺满", "拉伸至屏幕大小，图片可能变形"},
}

func fitIndex(key string) int {
	for i, option := range fitOptions {
		if option.key == key {
			return i
		}
	}
	return 0
}

type panel struct {
	Screen
	photo *ui.Signal[Photo]
	fit   *ui.Signal[int]
}

func (p *panel) choice() Choice {
	return Choice{Path: p.photo.Peek().Path, Fit: fitOptions[p.fit.Peek()].key}
}

type editor struct {
	manager    *Manager
	profiles   [len(modeNames)]profileFields
	mode       *ui.Signal[appearance]
	canRestore *ui.Signal[bool]
	drafts     [len(modeNames)][]*panel
	span       *panel
	marks      *ui.Signal[map[string]bool]
	panels     *ui.Signal[[]*panel]
	selected   *ui.Signal[*panel]
	busy       *ui.Signal[bool]
	message    *ui.Signal[string]
}

func newEditor(m *Manager) *editor {
	e := &editor{
		manager: m,
		mode:    ui.NewSignal(sharedMode),

		canRestore: ui.NewSignal(false),
		marks:      ui.NewSignalFunc(map[string]bool(nil), nil),
		panels:     ui.NewSignalFunc([]*panel{}, nil),
		selected:   ui.NewSignal[*panel](nil),
		busy:       ui.NewSignal(false),
		message:    ui.NewSignal(""),
	}
	for i := range e.profiles {
		e.profiles[i] = newProfileFields()
	}
	return e
}

func panelsFor(screens []Screen, l Layer, photos map[string]Photo) []*panel {
	var ps []*panel
	for _, screen := range screens {
		ps = append(ps, &panel{Screen: screen, photo: ui.NewSignal(photos[screen.ID]), fit: ui.NewSignal(fitIndex(l.Choices[screen.ID].Fit))})
	}
	return restoreGroups(ps, l.Groups)
}

func (e *editor) show(ps []*panel) {
	current := e.selected.Peek()
	var selected *panel
	for _, p := range ps {
		if current != nil && current.ID == p.ID {
			selected = p
			break
		}
		if selected == nil || p.Primary {
			selected = p
		}
	}
	e.marks.Set(nil)
	e.drafts[e.mode.Peek()] = ps
	e.panels.Set(ps)
	e.selected.Set(selected)
}

func (e *editor) update(state State) {
	for i, names := range state.Names {
		fields := &e.profiles[i]
		names = profileNames(names)
		fields.names.Set(names)
		if !slices.Contains(names, fields.profileName.Peek()) {
			fields.active = defaultProfile
			fields.profileName.Set(defaultProfile)
		}
	}
	e.canRestore.Set(e.manager.settings.Original != nil)
	initial := len(e.panels.Peek()) == 0
	// What GNOME shows now comes first; the first-launch snapshot fills only
	// the tabs Perpane has never applied.
	applied := hasChoices(state.Layer, state.Screens)
	originalDay, originalNight := state.Defaults[lightMode], state.Defaults[darkMode]
	separate := originalDay != nil && originalNight != nil && len(originalNight.Choices) > 0 && !maps.Equal(originalDay.Choices, originalNight.Choices)
	if initial && (applied && state.Dark != nil || !applied && separate) {
		e.mode.Set(lightMode)
	}
	refresh := func(old []*panel, l Layer, photos map[string]Photo) []*panel {
		ps := panelsFor(state.Screens, l, photos)
		for i, p := range ps {
			for _, prev := range old {
				if p.ID == prev.ID {
					q := *prev
					q.Screen = p.Screen
					if q.photo.Peek().Path == photos[p.ID].Path {
						q.photo.Set(photos[p.ID])
					}
					ps[i] = &q
					break
				}
			}
		}
		return ps
	}
	var shared, dark Layer
	var common map[string]Photo
	if state.Dark != nil {
		dark = *state.Dark
	} else {
		shared, common = state.Layer, state.Photos
	}
	layers := [...]Layer{shared, state.Layer, dark}
	images := [...]map[string]Photo{common, state.Photos, state.Night}
	for i, saved := range state.Defaults {
		if saved != nil && e.profiles[i].active == defaultProfile && !hasChoices(layers[i], state.Screens) {
			layers[i], images[i] = saved.Layer, saved.Photos
		}
		if e.profiles[i].active == defaultProfile {
			// Without a picture, reopening the default reloads the snapshot.
			e.profiles[i].baseline = nil
			if hasChoices(layers[i], state.Screens) {
				baseline := layers[i]
				e.profiles[i].baseline = &baseline
			}
		}
		e.drafts[i] = refresh(e.drafts[i], layers[i], images[i])
	}
	e.show(e.drafts[e.mode.Peek()])
}

func hasChoices(l Layer, screens []Screen) bool {
	for _, s := range screens {
		if l.Choices[s.ID].Path != "" {
			return true
		}
	}
	return false
}

func (e *editor) snapshot() Plan {
	if e.mode.Peek() == sharedMode {
		return Plan{Layer: layerOf(e.drafts[sharedMode])}
	}
	dark := layerOf(e.drafts[darkMode])
	return Plan{Layer: layerOf(e.drafts[lightMode]), Dark: &dark}
}

// Only the worker touches disk or D-Bus. Signal updates run on the UI thread.
func (e *editor) work(message string, job func() (func(), error)) {
	if e.busy.Peek() {
		return
	}
	e.busy.Set(true)
	e.message.Set(message)
	ctx := ui.Current()
	go func() {
		done, err := job()
		ctx.Post(func() {
			e.busy.Set(false)
			e.message.Set("")
			if err != nil {
				e.message.Set(err.Error())
				return
			}
			done()
		})
	}()
}

func (e *editor) reload() {
	e.work("正在读取显示器…", func() (func(), error) {
		state, err := e.manager.Load()
		return func() { e.update(state) }, err
	})
}

func (e *editor) pick(p *panel) {
	e.work("正在选择图片…", func() (func(), error) {
		photo, err := e.manager.Pick()
		return func() {
			if photo.Error != "" {
				e.message.Set(photo.Error)
			} else if photo.Path != "" {
				e.editTarget(p).photo.Set(photo)
			}
		}, err
	})
}

func (e *editor) apply() {
	plan := e.snapshot()
	done := "壁纸已应用到所有屏幕"
	if plan.Dark != nil {
		done = "浅色和深色壁纸已应用，将随 GNOME 外观切换"
	}
	e.work("正在合成壁纸…", func() (func(), error) {
		err := e.manager.Apply(plan)
		// GNOME may already show the new desktop when a later step fails,
		// with the backup on record, so refresh restore either way.
		restorable := e.manager.restorable()
		return func() {
			e.canRestore.Set(restorable)
			if err != nil {
				e.message.Set(err.Error())
				return
			}
			e.message.Set(done)
		}, nil
	})
}

func (e *editor) status() string {
	if msg := e.message.Get(); msg != "" {
		return msg
	}
	if marks := e.marks.Get(); marks != nil {
		if len(marks) < 2 {
			return "请点击至少两块屏幕"
		}
		if e.span.photo.Get().Preview == nil {
			return "选择跨屏壁纸，或拖入图片到已选屏幕"
		}
		return "检查跨屏预览，点击完成保留修改"
	}
	n := len(e.panels.Get())
	if n == 0 {
		return "请在 GNOME 桌面中刷新布局"
	}
	if e.mode.Get() == darkMode && readyCount(e.panels.Get()) == 0 {
		return "尚未设置深色壁纸，请选择或拖入图片"
	}
	if !e.complete() {
		if readyCount(e.panels.Get()) == n {
			if e.mode.Get() == darkMode {
				return "请切到浅色，补齐图片"
			}
			return "请切到深色，补齐图片"
		}
		return "选中屏幕后选择图片，或直接拖入"
	}
	switch e.mode.Get() {
	case lightMode:
		return "深色壁纸会一并应用，随 GNOME 外观自动切换"
	case darkMode:
		return "浅色壁纸会一并应用，随 GNOME 外观自动切换"
	}
	return "浅色和深色将使用相同壁纸"
}
