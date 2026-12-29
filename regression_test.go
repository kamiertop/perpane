package main

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func layerWith(path string) Layer {
	return Layer{Choices: map[string]Choice{"A": {path, "cover"}}}
}

func TestRestartShowsApplied(t *testing.T) {
	screens := threeScreens()[:1]
	applied := photo(solid(t, color.RGBA{255, 0, 0, 255}))
	night := photo(solid(t, color.RGBA{0, 0, 255, 255}))
	initial := photo(solid(t, color.RGBA{0, 255, 0, 255}))
	def := &layerPreview{layerWith(initial.Path), map[string]Photo{"A": initial}}
	defaults := [3]*layerPreview{def, def, def}

	// Shared plan applied: the shared tab shows it, not the first-launch snapshot.
	e := newEditor(&Manager{})
	e.update(State{Screens: screens, Plan: Plan{Layer: layerWith(applied.Path)}, Photos: map[string]Photo{"A": applied}, Defaults: defaults})
	if e.mode.Peek() != sharedMode || e.panels.Peek()[0].choice().Path != applied.Path {
		t.Fatal(e.mode.Peek(), e.panels.Peek()[0].choice())
	}
	if e.drafts[darkMode][0].choice().Path != initial.Path {
		t.Fatal("unapplied dark tab should start from the snapshot")
	}

	// Light and dark applied: open on the light tab with both.
	dark := layerWith(night.Path)
	e = newEditor(&Manager{})
	e.update(State{Screens: screens, Plan: Plan{Layer: layerWith(applied.Path), Dark: &dark}, Photos: map[string]Photo{"A": applied}, Night: map[string]Photo{"A": night}, Defaults: defaults})
	if e.mode.Peek() != lightMode || e.panels.Peek()[0].choice().Path != applied.Path || e.drafts[darkMode][0].choice().Path != night.Path {
		t.Fatal(e.mode.Peek(), e.snapshot())
	}
	if e.drafts[sharedMode][0].choice().Path != initial.Path {
		t.Fatal("unapplied shared tab should start from the snapshot")
	}
}

func profileTester(t *testing.T) (*editor, *ui.Tester, func(), func(string)) {
	t.Helper()
	initial := solid(t, color.RGBA{0, 255, 0, 255})
	m := &Manager{dir: t.TempDir(), screens: threeScreens()[:1]}
	m.settings.Initial = &Background{Light: uri(initial), Dark: uri(initial), Options: "'zoom'"}
	e := newEditor(m)
	e.update(State{Screens: m.screens})
	tt := ui.NewTester(e.view, 720, 540)
	wait := func() {
		t.Helper()
		deadline := time.Now().Add(2 * time.Second)
		for tt.Frame(); e.busy.Peek(); tt.Frame() {
			if time.Now().After(deadline) {
				t.Fatal(e.message.Peek())
			}
			time.Sleep(time.Millisecond)
		}
	}
	saveAs := func(name string) {
		t.Helper()
		if err := tt.Click("另存为"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		e.profiles[e.mode.Peek()].newName.Set(name)
		tt.Frame()
		if err := tt.Click("创建"); err != nil {
			t.Fatal(err)
		}
		wait()
	}
	return e, tt, wait, saveAs
}

func TestSaveAsKeepsSource(t *testing.T) {
	e, tt, wait, saveAs := profileTester(t)
	defer tt.Close()
	f := &e.profiles[sharedMode]
	red := photo(solid(t, color.RGBA{255, 0, 0, 255}))
	blue := photo(solid(t, color.RGBA{0, 0, 255, 255}))
	e.selected.Peek().photo.Set(red)
	saveAs("A")
	e.selected.Peek().photo.Set(blue)
	saveAs("B")
	f.profileName.Set("A")
	wait()
	if got := e.selected.Peek().choice().Path; f.active != "A" || got != red.Path {
		t.Fatal("source profile shows the copy's edits", f.active, got)
	}
	f.profileName.Set("B")
	wait()
	if got := e.selected.Peek().choice().Path; got != blue.Path {
		t.Fatal("lost the new profile", got)
	}
}

func TestDefaultProfileKeepsDraft(t *testing.T) {
	e, tt, wait, saveAs := profileTester(t)
	defer tt.Close()
	f := &e.profiles[sharedMode]
	red := photo(solid(t, color.RGBA{255, 0, 0, 255}))
	saveAs("A")
	f.profileName.Set(defaultProfile)
	wait()
	e.selected.Peek().photo.Set(red)
	f.profileName.Set("A")
	wait()
	f.profileName.Set(defaultProfile)
	wait()
	if got := e.selected.Peek().choice().Path; got != red.Path {
		t.Fatal("default profile lost its edits", got)
	}
	if err := tt.Click("重置预览"); err != nil {
		t.Fatal(err)
	}
	wait()
	initial := e.manager.settings.Initial.layer(sharedMode, e.manager.screens).Choices["A"].Path
	if got := e.selected.Peek().choice().Path; got != initial {
		t.Fatal("reset kept the edits", got)
	}
}

// jpegWithOrientation encodes img and inserts an EXIF APP1 segment.
func jpegWithOrientation(t *testing.T, img image.Image, o uint16) string {
	t.Helper()
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 100}); err != nil {
		t.Fatal(err)
	}
	tiff := []byte{'M', 'M', 0, 42, 0, 0, 0, 8, 0, 1, 0x01, 0x12, 0, 3, 0, 0, 0, 1, byte(o >> 8), byte(o), 0, 0, 0, 0, 0, 0, 0, 0}
	payload := append([]byte("Exif\x00\x00"), tiff...)
	app1 := append([]byte{0xff, 0xe1, byte((len(payload) + 2) >> 8), byte(len(payload) + 2)}, payload...)
	data := append(append([]byte{0xff, 0xd8}, app1...), buf.Bytes()[2:]...)
	path := filepath.Join(t.TempDir(), "photo.jpg")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestJPEGOrientation(t *testing.T) {
	// 32x16, left half red, right half blue.
	src := image.NewRGBA(image.Rect(0, 0, 32, 16))
	for y := range 16 {
		for x := range 32 {
			c := color.RGBA{255, 0, 0, 255}
			if x >= 16 {
				c = color.RGBA{0, 0, 255, 255}
			}
			src.SetRGBA(x, y, c)
		}
	}
	red := func(c color.Color) bool { r, _, b, _ := c.RGBA(); return r > 0xc000 && b < 0x4000 }
	for _, tc := range []struct {
		o       uint16
		w, h    int
		redAt   image.Point
		blueAt  image.Point
		comment string
	}{
		{1, 32, 16, image.Pt(2, 8), image.Pt(29, 8), "upright"},
		{3, 32, 16, image.Pt(29, 8), image.Pt(2, 8), "180°"},
		{6, 16, 32, image.Pt(8, 2), image.Pt(8, 29), "90° clockwise: left edge goes to the top"},
		{8, 16, 32, image.Pt(8, 29), image.Pt(8, 2), "90° counter-clockwise"},
	} {
		path := jpegWithOrientation(t, src, tc.o)
		img, err := decode(path, false)
		if err != nil {
			t.Fatal(err)
		}
		b := img.Bounds()
		if b.Dx() != tc.w || b.Dy() != tc.h || !red(img.At(tc.redAt.X, tc.redAt.Y)) || red(img.At(tc.blueAt.X, tc.blueAt.Y)) {
			t.Fatal(tc.comment, b)
		}
		preview, err := thumbnail(path)
		if err != nil {
			t.Fatal(err)
		}
		if w, h := preview.Size(); int(w) != tc.w || int(h) != tc.h {
			t.Fatal(tc.comment, "preview", w, h)
		}
	}
}

func TestRemoveRendered(t *testing.T) {
	m := &Manager{dir: t.TempDir()}
	touch := func(name string) string {
		path := filepath.Join(m.dir, name)
		if err := os.WriteFile(path, nil, 0600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	stale, kept, backup, other := touch("desktop-1.png"), touch("desktop-2.png"), touch("desktop-3.png"), touch("settings.json")
	m.settings.Original = &Background{Light: uri(backup), Dark: uri(backup)}
	m.removeRendered([]string{"desktop-1.png", "desktop-2.png", "desktop-3.png", "settings.json", ""}, kept)
	for path, want := range map[string]bool{stale: false, kept: true, backup: true, other: true} {
		if _, err := os.Stat(path); (err == nil) != want {
			t.Fatal(path, want)
		}
	}
}

func TestRestoreRemovesRendered(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	if err := os.WriteFile(filepath.Join(dir, "dconf"), []byte("#!/bin/sh\n/usr/bin/cat > /dev/null"), 0700); err != nil {
		t.Fatal(err)
	}
	rendered := filepath.Join(dir, "desktop-1.png")
	if err := os.WriteFile(rendered, nil, 0600); err != nil {
		t.Fatal(err)
	}
	m := Manager{dir: dir, settings: Settings{Original: &Background{"'a'", "'b'", "'zoom'"}, Last: "desktop-1.png", LastDark: "desktop-1.png"}}
	if err := m.restore(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(rendered); !os.IsNotExist(err) || m.settings.Last != "" || m.settings.LastDark != "" {
		t.Fatal("composed desktop left behind", err)
	}
}
