package main

import (
	"fmt"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const defaultProfile = "默认方案"

type profileFields struct {
	names                *ui.Signal[[]string]
	profileName, newName *ui.Signal[string]
	creating             *ui.Signal[bool]
	active               string
	drafts               map[string]Layer
	// baseline is what the default profile opened with: the applied
	// wallpaper, or the first-launch snapshot before any apply.
	baseline *Layer
}

func profileNames(names []string) []string {
	result := []string{defaultProfile}
	for _, name := range names {
		if name != defaultProfile {
			result = append(result, name)
		}
	}
	return result
}

func newProfileFields() profileFields {
	return profileFields{
		names:       ui.NewSignalFunc(profileNames(nil), nil),
		profileName: ui.NewSignal(defaultProfile),
		newName:     ui.NewSignal(""),
		creating:    ui.NewSignal(false),
		active:      defaultProfile,
		drafts:      map[string]Layer{},
	}
}

// selectProfile previews a profile. Every profile, the default included,
// keeps its unsaved edits when left; reset drops them and reloads.
func (e *editor) selectProfile(mode appearance, name string, reset bool) {
	f := &e.profiles[mode]
	if mode != e.mode.Peek() || e.locked() {
		return
	}
	f.drafts[f.active] = layerOf(e.panels.Peek())
	if reset {
		delete(f.drafts, name)
	}
	draft, ok := f.drafts[name]
	if !ok && !reset && name == defaultProfile && f.baseline != nil {
		draft, ok = *f.baseline, true
	}
	e.work("正在读取方案…", func() (func(), error) {
		var state State
		var err error
		if ok {
			state = makeState(e.manager.screens, Plan{Layer: draft})
		} else {
			state, err = e.manager.loadProfile(mode, name)
		}
		return func() {
			if err != nil {
				f.profileName.Set(f.active)
				e.message.Set(err.Error())
				return
			}
			f.active = name
			e.show(panelsFor(state.Screens, state.Layer, state.Photos))
			e.message.Set("正在预览「" + name + "」，应用后生效")
		}, nil
	})
}

func (e *editor) saveProfile(remove bool) {
	mode := e.mode.Peek()
	f := &e.profiles[mode]
	name := f.active
	if remove {
		if name == defaultProfile {
			return
		}
		prompt := fmt.Sprintf("再次点击删除以确认删除「%s」", name)
		if e.message.Peek() != prompt {
			e.message.Set(prompt)
			return
		}
	} else if f.creating.Peek() {
		name = strings.TrimSpace(f.newName.Peek())
		if name == "" || slices.Contains(f.names.Peek(), name) {
			e.message.Set("请输入未使用的方案名")
			return
		}
	}
	current := layerOf(e.panels.Peek())
	var value *Layer
	if !remove {
		value = &current
	}
	defaultDraft, hasDefaultDraft := f.drafts[defaultProfile]
	if !hasDefaultDraft && f.baseline != nil {
		defaultDraft, hasDefaultDraft = *f.baseline, true
	}
	e.work("正在更新方案…", func() (func(), error) {
		var fallback State
		if remove && hasDefaultDraft {
			fallback = makeState(e.manager.screens, Plan{Layer: defaultDraft})
		} else if remove {
			var err error
			fallback, err = e.manager.loadProfile(mode, defaultProfile)
			if err != nil {
				return nil, err
			}
		}
		names, err := e.manager.editProfile(mode, name, value)
		return func() {
			f.names.Set(profileNames(names))
			delete(f.drafts, name)
			if remove {
				f.active = defaultProfile
				f.profileName.Set(defaultProfile)
				e.show(panelsFor(fallback.Screens, fallback.Layer, fallback.Photos))
				e.message.Set("已删除方案，已切回默认方案")
			} else {
				// The edits went into the new profile; the source shows what it
				// had saved when visited again.
				delete(f.drafts, f.active)
				f.active = name
				f.profileName.Set(name)
				f.creating.Set(false)
				f.newName.Set("")
				e.message.Set("已保存「" + name + "」")
			}
		}, err
	})
}

func (e *editor) profileBar() {
	ui.Dynamic(func() {
		mode := e.mode.Get()
		f := &e.profiles[mode]
		ui.Watch(f.profileName.Get, func(name, _ string) {
			if name != f.active {
				e.selectProfile(mode, name, false)
			}
		})
		disabled := func() bool { return e.locked() || len(e.panels.Get()) == 0 }
		ui.Row().Style(s.Gap(8), s.Height(36)).Children(func() {
			// Fixed to the longest name so the picker keeps its width across tabs.
			ui.Text(modeNames[mode]+"方案").Style(heading, s.Width(112), s.SingleLine(true))
			ui.Select(f.profileName, f.names).Style(s.Width(0), s.Grow(1)).Disabled(func() bool { return disabled() || f.creating.Get() || len(f.names.Get()) < 2 })
			ui.Dynamic(func() {
				if f.profileName.Get() == defaultProfile {
					ui.Button("重置预览").Disabled(disabled).OnClick(func() { e.selectProfile(mode, defaultProfile, true) })
				} else {
					ui.Button("删除").Disabled(func() bool { return disabled() || f.creating.Get() }).OnClick(func() { e.saveProfile(true) })
				}
			})
			e.progress()
		})
	})
}

func (e *editor) saveControls() {
	ui.Dynamic(func() {
		f := &e.profiles[e.mode.Get()]
		disabled := func() bool { return e.locked() || len(e.panels.Get()) == 0 }
		if f.creating.Get() && e.marks.Get() == nil {
			ui.TextInput(f.newName).Placeholder("新方案名").Style(s.Width(160)).Disabled(disabled)
			ui.PrimaryButton("创建").Disabled(disabled).OnClick(func() { e.saveProfile(false) })
			ui.Button("取消").Disabled(disabled).OnClick(func() { f.creating.Set(false); f.newName.Set(""); e.message.Set("") })
			return
		}
		if f.profileName.Get() != defaultProfile {
			ui.Button("保存").Disabled(disabled).OnClick(func() { e.saveProfile(false) })
		}
		ui.Button("另存为").Disabled(disabled).OnClick(func() { f.creating.Set(true); e.message.Set("") })
	})
}
