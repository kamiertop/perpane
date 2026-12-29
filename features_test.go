package main

import (
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func threeScreens() []Screen {
	var screens []Screen
	for i, id := range []string{"A", "B", "C"} {
		screens = append(screens, Screen{ID: id, Name: id, X: i * 4, W: 4, H: 4, PixelW: 4, PixelH: 4, Scale: 1})
	}
	return screens
}

func TestPanoramaClipsToMembers(t *testing.T) {
	red := color.RGBA{255, 0, 0, 255}
	blue := color.RGBA{0, 0, 255, 255}
	green := color.RGBA{0, 255, 0, 255}
	src := image.NewRGBA(image.Rect(0, 0, 12, 4))
	for y := range 4 {
		for x := range 12 {
			if x < 6 {
				src.Set(x, y, red)
			} else {
				src.Set(x, y, blue)
			}
		}
	}
	f, err := os.CreateTemp(t.TempDir(), "*.png")
	if err != nil {
		t.Fatal(err)
	}
	if err = png.Encode(f, src); err != nil {
		t.Fatal(err)
	}
	f.Close()
	c := Choice{f.Name(), "cover"}
	l := Layer{map[string]Choice{"A": c, "C": c, "B": {solid(t, green), "cover"}}, [][]string{{"A", "C"}}}
	dst, err := composeLayer(threeScreens(), l)
	if err != nil {
		t.Fatal(err)
	}
	for x := range 12 {
		if got := dst.RGBAAt(x, 1); got != []color.RGBA{red, green, blue}[x/4] {
			t.Fatal(x, got)
		}
	}
}

func TestFeatureWorkflow(t *testing.T) {
	m := &Manager{dir: t.TempDir(), screens: threeScreens()}
	e := newEditor(m)
	e.update(State{Screens: m.screens})
	tt := ui.NewTester(e.view, 720, 540)
	defer tt.Close()
	tt.Frame()
	wait := func() {
		t.Helper()
		deadline := time.Now().Add(2 * time.Second)
		for e.busy.Peek() {
			tt.Frame()
			if time.Now().After(deadline) {
				t.Fatal(e.message.Peek())
			}
			time.Sleep(time.Millisecond)
		}
		tt.Frame()
	}
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err, tt.Texts())
		}
		wait()
	}
	click("浅色")
	path := solid(t, color.RGBA{255, 0, 0, 255})
	box, _ := tt.Find("C")
	if !tt.DropFiles(ui.Point{X: box.X + box.W/2, Y: box.Y + box.H/2}, path) {
		t.Fatal("drop refused", box)
	}
	wait()
	if e.selected.Peek().ID != "C" || e.selected.Peek().choice().Path != path {
		t.Fatal(e.message.Peek())
	}
	click("跨屏幕")
	if tt.HasText("✓  起始屏") || !tt.HasText("已选 0 块屏幕") || tt.HasText("选择跨屏壁纸…") {
		t.Fatal(tt.Texts())
	}
	click("C")
	click("C")
	if !tt.HasText("已选 0 块屏幕") {
		t.Fatal("previously active screen cannot be deselected")
	}
	click("C")
	click("A")
	if !tt.HasText("✓  已选") || !tt.HasText("已选 2 块屏幕") || !tt.HasText("选择跨屏壁纸…") {
		t.Fatal(tt.Texts())
	}
	click("完成")
	if e.marks.Peek() == nil {
		t.Fatal("committed without choosing a wallpaper")
	}
	spanPath := solid(t, color.RGBA{0, 0, 255, 255})
	dropSpan := func(id string) {
		t.Helper()
		box, _ := tt.Find(id)
		if !tt.DropFiles(ui.Point{X: box.X + box.W/2, Y: box.Y + box.H/2}, spanPath) {
			t.Fatal("drop refused")
		}
		wait()
	}
	dropSpan("A")
	if e.snapshot().Choices["C"].Path != path || len(e.snapshot().Groups) != 0 {
		t.Fatal("preview changed original")
	}
	click("完成")
	if e.snapshot().Choices["C"].Path != spanPath || e.snapshot().Choices["B"].Path != "" {
		t.Fatal("wrong span image")
	}
	click("深色")
	click("跨屏幕")
	click("全选")
	dropSpan("B")
	click("完整显示")
	click("完成")
	plan := e.snapshot()
	if len(plan.Groups[0]) != 2 || len(plan.Dark.Groups[0]) != 3 || plan.Choices["A"].Fit != "cover" || plan.Dark.Choices["C"].Fit != "contain" {
		t.Fatal(plan)
	}
	m.settings.Initial = &Background{Light: uri(path), Dark: uri(path), Options: "'spanned'"}
	click("另存为")
	e.profiles[darkMode].newName.Set("测试")
	tt.Frame()
	click("创建")
	data, err := os.ReadFile(filepath.Join(m.dir, "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	var settings Settings
	if err = json.Unmarshal(data, &settings); err != nil || settings.Libraries.Dark["测试"].Choices["C"].Fit != "contain" {
		t.Fatal(err, string(data))
	}
	click("跨屏幕")
	if !tt.HasText("已选 0 块屏幕") {
		t.Fatal(tt.Texts())
	}
	click("全选")
	click("清空")
	click("B")
	click("C")
	dropSpan("B")
	click("取消")
	if len(e.snapshot().Dark.Groups[0]) != 3 {
		t.Fatal("cancel changed group")
	}
	if _, ok := tt.Find("解除跨屏"); ok {
		t.Fatal("unexpected ungroup button")
	}
	click("B")
	click("填满裁剪")
	if groups := e.snapshot().Dark.Groups; len(groups) != 1 || len(groups[0]) != 2 {
		t.Fatal(groups)
	}
	click("C")
	click("填满裁剪")
	if len(e.snapshot().Dark.Groups) != 0 {
		t.Fatal("group still active")
	}
	click("浅色")
	if !tt.HasText("默认方案") {
		t.Fatal(tt.Texts())
	}
	click("另存为")
	e.profiles[lightMode].newName.Set("测试")
	tt.Frame()
	click("创建")
	click("深色")
	click("测试")
	click("默认方案")
	plan = e.snapshot()
	if e.mode.Peek() != darkMode || len(plan.Groups[0]) != 2 || len(plan.Dark.Groups[0]) != 3 {
		t.Fatal(plan)
	}
	click("默认方案")
	click("测试")
	if len(e.snapshot().Dark.Groups) != 0 {
		t.Fatal("lost edits switching profiles")
	}
	click("删除")
	click("删除")
	if len(m.settings.Libraries.Dark) != 0 || len(m.settings.Libraries.Light) != 1 {
		t.Fatal("delete affected another mode")
	}
	click("浅色")

	if e.snapshot().Dark.Choices["C"].Fit != "cover" {
		t.Fatal("light profile replaced dark draft")
	}
}

func TestRestoreBackup(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	t.Setenv("OUT", filepath.Join(dir, "out"))
	for name, script := range map[string]string{"gsettings": "echo \"'$3'\"", "dconf": "/usr/bin/cat > \"$OUT\""} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+script), 0700); err != nil {
			t.Fatal(err)
		}
	}
	b, err := readBackground()
	if err != nil {
		t.Fatal(err)
	}
	m := Manager{dir: dir, settings: Settings{Original: &b}}
	if err = m.restore(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(os.Getenv("OUT"))
	if err != nil || string(data) != "[/]\npicture-uri='picture-uri'\npicture-uri-dark='picture-uri-dark'\npicture-options='picture-options'\n" || m.settings.Original != nil {
		t.Fatal(err, string(data))
	}
}

func TestDefaultProfileSelector(t *testing.T) {
	e := newEditor(&Manager{})
	e.update(State{Screens: threeScreens()})
	clicked := false
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			e.profileBar()
			ui.Button("外部按钮").OnClick(func() { clicked = true })
		})
	}, 720, 180)
	defer tt.Close()
	tt.Frame()
	if err := tt.Click("默认方案"); err != nil {
		t.Fatal(err)
	}
	// An open popup would consume this first outside click.
	if err := tt.Click("外部按钮"); err != nil || !clicked {
		t.Fatalf("空方案列表拦截了点击: %v", err)
	}
	if !tt.HasText("默认方案") {
		t.Fatal(tt.Texts())
	}
}

func TestAppearanceDrafts(t *testing.T) {
	e := newEditor(&Manager{})
	e.update(State{Screens: threeScreens()[:1]})
	tt := ui.NewTester(e.view, 720, 540)
	defer tt.Close()
	tt.Frame()
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err, tt.Texts())
		}
		tt.Frame()
	}
	for _, label := range modeNames {
		box, ok := tt.Find(label)
		if !ok || box.Y < 0 || box.Y+box.H > 55 {
			t.Fatal(label, box)
		}
	}
	click("浅色")
	day := photo(solid(t, color.RGBA{255, 255, 255, 255}))
	e.selected.Peek().photo.Set(day)
	tt.Frame()
	if !tt.HasText("请切到深色，补齐图片") || !tt.HasText("浅色 1/1") || !tt.HasText("深色 0/1") {
		t.Fatal(tt.Texts())
	}
	click("深色")
	if e.selected.Peek().choice().Path != "" {
		t.Fatal("light draft leaked")
	}
	night := photo(solid(t, color.RGBA{0, 0, 0, 255}))
	e.selected.Peek().photo.Set(night)
	tt.Frame()
	if !tt.HasText("应用深色壁纸") || !tt.HasText("浅色 1/1") || !tt.HasText("深色 1/1") {
		t.Fatal(tt.Texts())
	}
	click("深浅共用")
	click("深色")
	if e.snapshot().Dark.Choices["A"].Path != night.Path {
		t.Fatal("lost dark draft")
	}
	click("浅色")
	if e.selected.Peek().choice().Path != day.Path {
		t.Fatal("lost light draft")
	}
	click("深色")
	click("深浅共用")
	if e.snapshot().Dark != nil || e.selected.Peek().choice().Path != "" || !tt.HasText("应用壁纸") {
		t.Fatal(tt.Texts())
	}
}

func TestLegacyProfiles(t *testing.T) {
	var settings Settings
	if err := json.Unmarshal([]byte(`{"Profiles":{"通用":{"Choices":{"A":{"Path":"shared"}}},"办公":{"Choices":{"A":{"Path":"light"}},"Dark":{"Choices":{"A":{"Path":"dark"}}}}}}`), &settings); err != nil {
		t.Fatal(err)
	}
	settings.migrateProfiles()
	data, err := json.Marshal(settings)
	if err != nil {
		t.Fatal(err)
	}
	var restored Settings
	if err = json.Unmarshal(data, &restored); err != nil {
		t.Fatal(err)
	}
	libs := restored.Libraries
	if restored.Profiles != nil || libs.Shared["通用"].Choices["A"].Path != "shared" || libs.Light["办公"].Choices["A"].Path != "light" || libs.Dark["办公"].Choices["A"].Path != "dark" {
		t.Fatal(string(data))
	}
}

func TestUnsetDarkPreview(t *testing.T) {
	screens := threeScreens()
	day := photo(solid(t, color.RGBA{220, 220, 220, 255}))
	state := State{Screens: screens, Plan: Plan{Layer: Layer{Groups: [][]string{{"A", "B"}}}}, Photos: map[string]Photo{"A": day, "B": day, "C": day}}
	e := newEditor(&Manager{})
	e.update(state)
	tt := ui.NewTester(e.view, 720, 540)
	defer tt.Close()
	tt.Frame()
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err, tt.Texts())
		}
		tt.Frame()
	}
	click("深色")
	e.update(state)
	tt.Frame()
	if !tt.HasText("尚未设置深色壁纸，请选择或拖入图片") || tt.HasText("取消") {
		t.Fatal(tt.Texts())
	}
	for _, p := range e.panels.Peek() {
		if p.photo.Peek().Preview != nil || p.choice().Path != "" || groupBounds(e.panels.Peek(), p) != screenRect(p.Screen) {
			t.Fatal("dark tab inherited shared image or group")
		}
	}
	click("浅色")
	if e.selected.Peek().choice().Path != day.Path {
		t.Fatal("lost light wallpaper")
	}
	click("深色")
	click("跨屏幕")
	click("浅色")
	if e.mode.Peek() != lightMode || e.marks.Peek() != nil {
		t.Fatal("group selection blocked tab switch")
	}
	click("深浅共用")
	if e.selected.Peek().choice().Path != day.Path {
		t.Fatal("lost shared draft")
	}
}
