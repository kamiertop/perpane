package main

import (
	"image/color"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestNativeEditor(t *testing.T) {
	e := newEditor(&Manager{})
	state := State{Screens: []Screen{
		{ID: "DP-1", Name: "DP-1", W: 1080, H: 1920, PixelW: 1080, PixelH: 1920, Scale: 1},
		{ID: "DP-2", Name: "DP-2", X: 1080, Y: 300, W: 2048, H: 1152, PixelW: 2560, PixelH: 1440, Scale: 1.25, Primary: true},
	}, Photos: map[string]Photo{}}
	state.Photos["DP-1"] = photo(solid(t, color.RGBA{54, 117, 164, 255}))
	e.update(state)
	tt := ui.NewTester(e.view, 1000, 710)
	defer tt.Close()
	tt.Frame()
	for _, label := range []string{"最小化", "最大化或还原", "关闭", "填满裁剪", "完整显示", "拉伸铺满"} {
		if _, ok := tt.Find(label); !ok {
			t.Fatal(label, tt.Texts())
		}
	}
	for id, res := range map[string]string{"DP-1": "1080 × 1920", "DP-2": "2560 × 1440"} {
		before := slices.Clone(tt.Texts())
		if err := tt.Hover(id); err != nil {
			t.Fatal(err)
		}
		tt.Advance(time.Second)
		if !slices.Equal(before, tt.Texts()) {
			t.Fatalf("hovering %s changed visible text: %v", id, tt.Texts())
		}
		box, ok := tt.Find(id)
		label, found := tt.Find(res)
		if !ok || !found || label.X < box.X || label.Y < box.Y || label.X+label.W > box.X+box.W || label.Y+label.H > box.Y+box.H {
			t.Fatal(id, box, label)
		}
	}
	slider, _ := tt.Find("适配方式")
	checkHint := func(index int) {
		t.Helper()
		for i, option := range fitOptions {
			if tt.HasText(option.hint) != (i == index) {
				t.Fatalf("unexpected description for %s: %v", fitOptions[index].label, tt.Texts())
			}
		}
		box, _ := tt.Find("适配方式")
		button, ok := tt.Find("选择图片…")
		if !ok || button.Y != box.Y || button.H != box.H {
			t.Fatalf("picker and slider misaligned: %v %v", button, box)
		}
		hint, _ := tt.Find(fitOptions[index].hint)
		if box != slider || hint.Y < box.Y+box.H || hint.X < box.X || hint.X+hint.W > box.X+box.W {
			t.Fatalf("slider or description misplaced: %v %v", box, hint)
		}
	}
	checkHint(0)
	if err := tt.Click("完整显示"); err != nil {
		t.Fatal(err)
	}
	if e.selected.Peek().choice().Fit != "contain" {
		t.Fatal("click did not select contain")
	}
	checkHint(1)
	from, _ := tt.Find("完整显示")
	to, _ := tt.Find("拉伸铺满")
	target := ui.Point{X: to.X + to.W/2, Y: to.Y + to.H/2}
	tt.Press(ui.Point{X: from.X + from.W/2, Y: from.Y + from.H/2}, 0)
	tt.MoveTo(target)
	tt.Frame()
	checkHint(2)
	tt.Release(target)
	if e.selected.Peek().choice().Fit != "fill" {
		t.Error("drag did not select fill")
	}
	checkHint(2)
	tt.Resize(720, 540)
	tt.Frame()
	tt.Advance(time.Second)

	slider, _ = tt.Find("适配方式")
	checkHint(2)
	if err := tt.Click("DP-1"); err != nil {
		t.Fatal(err)
	}
	if e.selected.Peek().ID != "DP-1" || e.selected.Peek().choice().Fit != "cover" {
		t.Fatal("fit changed on other screen")
	}
	checkHint(0)
	if err := tt.Click("完整显示"); err != nil {
		t.Fatal(err)
	}
	if e.selected.Peek().choice().Fit != "contain" {
		t.Fatal("could not change portrait fit")
	}
	tt.Advance(time.Second)
	if len(tt.Untracked()) > 0 {
		t.Error(tt.Untracked())
	}
}

func TestStartupSignalWrites(t *testing.T) {
	// Keep startup deterministic even on a machine running GNOME.
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", "unix:path="+t.TempDir()+"/missing-bus")
	m := &Manager{dir: t.TempDir()}
	tt := ui.NewTester(m.mount, 1000, 710)
	defer tt.Close()
	deadline := time.Now().Add(2 * time.Second)
	for {
		tt.Frame()
		if writes := tt.OwnedWrites(); len(writes) > 0 {
			t.Fatalf("signal writes during rendering: %v", writes)
		}
		if tt.HasText("未连接到 GNOME 显示器服务") && !tt.HasText("请在 GNOME 桌面中刷新布局") {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("startup did not finish: %v", tt.Texts())
		}
		time.Sleep(time.Millisecond)
	}
}

func TestEditingBadgeFollowsSelection(t *testing.T) {
	e := newEditor(&Manager{})
	e.update(State{Screens: threeScreens()})
	tt := ui.NewTester(e.view, 720, 540)
	defer tt.Close()
	tt.Frame()
	if !tt.HasText("✓  正在编辑 · 1") {
		t.Fatal(tt.Texts())
	}
	if err := tt.Click("B"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if tt.HasText("✓  正在编辑 · 1") || !tt.HasText("✓  正在编辑 · 2") {
		t.Fatal(tt.Texts())
	}
	if err := tt.Click("跨屏幕"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if tt.HasText("✓  正在编辑 · 2") || tt.HasText("✓  起始屏") || !tt.HasText("已选 0 块屏幕") {
		t.Fatal(tt.Texts())
	}
}

func TestSingleAndSpanSwitch(t *testing.T) {
	e := newEditor(&Manager{})
	e.update(State{Screens: threeScreens(), Plan: Plan{Layer: Layer{Groups: [][]string{{"A", "B", "C"}}}}})
	tt := ui.NewTester(e.view, 720, 540)
	defer tt.Close()
	tt.Frame()
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	click("跨屏幕")
	click("全选")
	click("单屏幕")
	if e.marks.Peek() != nil || len(e.snapshot().Groups[0]) != 3 {
		t.Fatal("switch lost group")
	}
	click("B")
	click("完整显示")
	l := e.snapshot()
	if len(l.Groups) != 1 || !slices.Equal(l.Groups[0], []string{"A", "C"}) || l.Choices["B"].Fit != "contain" || l.Choices["A"].Fit != "cover" {
		t.Fatal(l)
	}
	save, ok := tt.Find("另存为")
	apply, _ := tt.Find("应用壁纸")
	if !ok || save.Y < apply.Y-5 || save.X+save.W > apply.X {
		t.Fatal(save, apply)
	}
}
