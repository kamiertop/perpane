package main

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func modeSwitch(labels []string, selected int, width float32, disabled func(int) bool, choose func(int)) {
	ui.Row().Style(s.Padding(3), s.Radius(10), s.Background(s.Palette.SurfaceHover)).Children(func() {
		for i, label := range labels {
			bg, fg := s.Palette.SurfaceHover, s.Palette.Text
			if i == selected {
				bg, fg = accent, s.Hex("#ffffff")
			}
			ui.ButtonBase().Label(label).
				Disabled(func() bool { return disabled(i) }).
				Style(s.Width(width), s.Height(32), s.Radius(8), s.Align(s.Center), s.Justify(s.Center), s.Background(bg)).
				OnClick(func() {
					if i != selected {
						choose(i)
					}
				}).
				Children(func() { ui.Text(label).Style(s.FontSize(14), s.FontWeight(s.Bold), s.TextColor(fg)) })
		}
	})
}

func (e *editor) screenSwitch() {
	selected := 0
	if e.marks.Get() != nil {
		selected = 1
	}
	modeSwitch([]string{"单屏幕", "跨屏幕"}, selected, 78,
		func(index int) bool { return e.busy.Get() || len(e.panels.Get()) <= index },
		func(index int) {
			if index == 1 {
				e.startSpan()
			} else {
				e.cancelSpan()
			}
		})
}

func (e *editor) tools() {
	ui.Row().Style(s.Gap(8), s.Height(38)).Children(func() {
		ui.Dynamic(func() {
			e.screenSwitch()
			if marks := e.marks.Get(); marks != nil {
				ui.Text(fmt.Sprintf("已选 %d 块屏幕", len(marks))).Style(s.FontWeight(s.Bold))
				ui.Spacer()
				ui.Button("全选").Disabled(func() bool { return e.busy.Get() || len(marks) == len(e.panels.Get()) }).OnClick(func() { e.spanAll(true) })
				ui.Button("清空").Disabled(func() bool { return e.busy.Get() || len(marks) == 0 }).OnClick(func() { e.spanAll(false) })
				ui.PrimaryButton("完成").Disabled(func() bool { return e.busy.Get() || len(marks) < 2 || e.span.photo.Get().Preview == nil }).OnClick(e.finishSpan)
				ui.Button("取消").Disabled(e.busy).OnClick(e.cancelSpan)
				return
			}
			p := e.selected.Get()
			if p != nil && groupBounds(e.panels.Get(), p) != screenRect(p.Screen) {
				ui.Text("单屏编辑会将该屏移出组").Style(muted)
			} else {
				ui.Text("单屏独立设置，跨屏共享一张壁纸").Style(muted)
			}
			ui.Spacer()
			ui.Button("刷新布局").Disabled(e.locked).OnClick(e.reload)
		})
	})
}

func (e *editor) restore() {
	e.work("正在恢复…", func() (func(), error) {
		err := e.manager.restore()
		return func() { e.canRestore.Set(false); e.message.Set("已恢复原来的 GNOME 壁纸") }, err
	})
}
