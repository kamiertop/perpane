package main

import (
	"encoding/json"
	"fmt"
	"image/png"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sync"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type Photo struct {
	Path, Error string
	Preview     *ui.Bitmap
}

type layerPreview struct {
	Layer
	Photos map[string]Photo
}

type State struct {
	Screens []Screen
	Plan
	Names    [len(modeNames)][]string
	Defaults [len(modeNames)]*layerPreview
	Night    map[string]Photo
	Photos   map[string]Photo
}

type Manager struct {
	mu       sync.Mutex
	dir      string
	screens  []Screen
	settings Settings
	window   *mygo.Window
}

func photo(path string) Photo {
	p := Photo{Path: path}
	preview, e := thumbnail(path)
	if e != nil {
		p.Error = e.Error()
	} else {
		p.Preview = preview
	}
	return p
}

func (m *Manager) Load() (State, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	screens, e := detect()
	if e != nil {
		return State{}, e
	}
	var settings Settings
	data, e := os.ReadFile(filepath.Join(m.dir, "settings.json"))
	if e == nil {
		e = json.Unmarshal(data, &settings)
	}
	if e != nil && !os.IsNotExist(e) {
		return State{}, e
	}
	if settings.Choices == nil {
		settings.Choices = map[string]Choice{}
	}
	settings.migrateProfiles()
	m.settings = settings
	if err := m.captureInitial(); err != nil {
		return State{}, fmt.Errorf("保存系统默认方案失败：%w", err)
	}
	m.screens = screens
	cache := photoCache{}
	state := cache.state(screens, settings.Plan)
	for i := range state.Names {
		library := *settings.Libraries.forMode(appearance(i))
		state.Names[i] = slices.Sorted(maps.Keys(library))
		l := m.settings.Initial.layer(appearance(i), screens)
		state.Defaults[i] = &layerPreview{l, cache.photos(screens, l)}
	}
	return state, nil
}

func makeState(screens []Screen, plan Plan) State {
	return photoCache{}.state(screens, plan)
}

type photoCache map[string]Photo

func (cache photoCache) photos(screens []Screen, l Layer) map[string]Photo {
	result := map[string]Photo{}
	for _, s := range screens {
		path := l.Choices[s.ID].Path
		if path != "" {
			if _, ok := cache[path]; !ok {
				cache[path] = photo(path)
			}
			result[s.ID] = cache[path]
		}
	}
	return result
}
func (cache photoCache) state(screens []Screen, plan Plan) State {
	state := State{Screens: screens, Plan: plan, Photos: cache.photos(screens, plan.Layer)}
	if plan.Dark != nil {
		state.Night = cache.photos(screens, *plan.Dark)
	}
	return state
}

func (m *Manager) Pick() (Photo, error) {
	paths, e := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent:  m.window,
		Title:   "选择壁纸",
		Filters: []mygo.FileFilter{{Name: "图片", Extensions: []string{"jpg", "jpeg", "png", "webp", "jxl"}}},
	})
	if e != nil || len(paths) == 0 {
		return Photo{}, e
	}
	return photo(paths[0]), nil
}

func (m *Manager) render(layer Layer) (string, error) {
	img, e := composeLayer(m.screens, layer)
	if e != nil {
		return "", e
	}
	f, e := os.CreateTemp(m.dir, "desktop-*.png")
	if e != nil {
		return "", e
	}
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	e = enc.Encode(f, img)
	if err := f.Close(); e == nil {
		e = err
	}
	if e != nil {
		os.Remove(f.Name())
		return "", e
	}
	return f.Name(), nil
}

func (m *Manager) Apply(plan Plan) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := os.MkdirAll(m.dir, 0700); err != nil {
		return err
	}
	light, e := m.render(plan.Layer)
	if e != nil {
		return e
	}
	dark := light
	keep := false
	defer func() {
		if !keep {
			os.Remove(light)
			if dark != light && dark != "" {
				os.Remove(dark)
			}
		}
	}()
	if plan.Dark != nil {
		dark, e = m.render(*plan.Dark)
		if e != nil {
			return fmt.Errorf("深色壁纸：%w", e)
		}
	}
	current, e := detect()
	if e != nil {
		return e
	}
	if !slices.Equal(current, m.screens) {
		return fmt.Errorf("显示器布局已变化，请刷新布局后重试")
	}
	if m.settings.Original == nil {
		original, err := readBackground()
		if err != nil {
			return err
		}
		m.settings.Original = &original
		if err = m.save(); err != nil {
			m.settings.Original = nil
			return err
		}
	}
	if e = writeBackground(Background{uri(light), uri(dark), "'spanned'"}); e != nil {
		return e
	}
	keep = true
	old := m.settings
	plan.Layer = retainDisconnected(old.Layer, plan.Layer)
	if plan.Dark != nil {
		// A shared plan was GNOME's dark wallpaper too.
		previous := old.Layer
		if old.Dark != nil {
			previous = *old.Dark
		}
		night := retainDisconnected(previous, *plan.Dark)
		plan.Dark = &night
	}
	m.settings.Plan = plan
	m.settings.Last = filepath.Base(light)
	m.settings.LastDark = filepath.Base(dark)
	if e = m.save(); e != nil {
		return fmt.Errorf("壁纸已应用，但保存配置失败（%w）", e)
	}
	m.removeRendered([]string{old.Last, old.LastDark}, light, dark)
	return nil
}

// restorable reports whether a pre-Perpane wallpaper is on record.
func (m *Manager) restorable() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.settings.Original != nil
}

// removeRendered deletes composed desktops that GNOME no longer shows and
// that no backup refers to.
func (m *Manager) removeRendered(names []string, keep ...string) {
	for _, name := range names {
		path := filepath.Join(m.dir, name)
		if ok, _ := filepath.Match("desktop-*.png", name); !ok || slices.Contains(keep, path) {
			continue
		}
		if b := m.settings.Original; b != nil && b.references(path) {
			continue
		}
		if b := m.settings.Initial; b != nil && b.references(path) {
			continue
		}
		os.Remove(path)
	}
}
