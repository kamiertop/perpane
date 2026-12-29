package main

import (
	"fmt"
	"path/filepath"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const windowRadius = 14

var (
	appIcon     = ui.MustParseSVG(logo)
	minIcon     = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><path d="M3.5 8h9" fill="none" stroke="#000" stroke-width="1.5" stroke-linecap="round"/></svg>`))
	maxIcon     = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><rect x="3.75" y="3.75" width="8.5" height="8.5" rx="1.5" fill="none" stroke="#000" stroke-width="1.5"/></svg>`))
	restoreIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><path d="M6 3.75h5a1.25 1.25 0 0 1 1.25 1.25v5" fill="none" stroke="#000" stroke-width="1.5" stroke-linecap="round"/><rect x="3.75" y="6" width="6.25" height="6.25" rx="1.25" fill="none" stroke="#000" stroke-width="1.5"/></svg>`))
	closeIcon   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><path d="M4.75 4.75l6.5 6.5M11.25 4.75l-6.5 6.5" fill="none" stroke="#000" stroke-width="1.5" stroke-linecap="round"/></svg>`))
)

var (
	muted   = s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	heading = s.Of(s.FontSize(17), s.FontWeight(s.Bold))
	card    = s.Of(s.Radius(14), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	accent  = s.Hex("#117568")
	// accentTint marks chosen or finished states without a solid fill.
	accentTint = s.Hex("#27b49b35")
)

func (e *editor) view() {
	// Primary buttons share the teal of the switches instead of the desktop accent.
	ui.Current().SetThemes(ui.LightTheme().WithAccent(accent), ui.DarkTheme().WithAccent(accent))
	maximized := ui.NewSignal(false)
	radius := func() float32 {
		if maximized.Get() {
			return 0
		}
		return windowRadius
	}
	if w := e.manager.window; w != nil {
		update := func() { maximized.Set(w.IsMaximized() || w.IsFullScreen()) }
		ui.OnCleanup(w.OnMaximize(update))
		ui.OnCleanup(w.OnUnmaximize(update))
		ui.OnCleanup(w.OnEnterFullScreen(update))
		ui.OnCleanup(w.OnLeaveFullScreen(update))
		ui.Current().Post(update)
	}
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background),
		s.Radius(radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip),
	).Children(func() {
		e.titlebar(maximized)
		ui.Divider()
		ui.Column().Style(s.Grow(1), s.Padding(12, 20), s.Gap(10)).Children(func() {
			e.profileBar()
			e.tools()
			stage := ui.Box().Style(card, s.Height(0), s.Grow(1), s.Overflow(s.Clip), s.Align(s.Center), s.Justify(s.Center))
			size := stage.Size()
			stage.Children(func() { ui.Dynamic(func() { e.layout(size.Get()) }) })
			ui.Dynamic(func() {
				if marks := e.marks.Get(); marks != nil {
					if len(marks) >= 2 {
						e.controls(e.span)
					} else {
						ui.Column().Style(card, s.Padding(16), s.Gap(6), s.Height(96), s.Justify(s.Center)).Children(func() {
							ui.Text("第 1 步  ·  选择屏幕").Style(heading)
							ui.Text("选择至少两块屏幕，让一张壁纸横跨这些屏幕。未选屏幕保留原图。").Style(muted)
						})
					}
				} else if p := e.selected.Get(); p != nil {
					e.controls(p)
				}
			})
			ui.Row().Style(s.Gap(8)).Children(func() {
				ui.Button("恢复原壁纸").Disabled(func() bool { return e.locked() || !e.canRestore.Get() }).OnClick(e.restore)
				ui.Text(e.status).Style(muted, s.Width(0), s.Grow(1), s.MaxLines(2)).TooltipTruncated()
				e.saveControls()
				ui.PrimaryButton(e.applyLabel).Style(s.Width(146), s.Height(38)).Disabled(func() bool {
					return e.locked() || !e.complete()
				}).OnClick(e.apply)
			})
		})
	})
}

func (e *editor) titlebar(maximized *ui.Signal[bool]) {
	w := e.manager.window
	maxGlyph := func() *ui.SVG {
		if maximized.Get() {
			return restoreIcon
		}
		return maxIcon
	}
	ui.Row().Style(s.Padding(0, 16), s.Height(54), s.Gap(8)).Children(func() {
		ui.Row().DragWindow().Style(s.Grow(1), s.Height(s.Fill), s.Gap(10)).Children(func() {
			ui.Image(appIcon).Style(s.Width(28), s.Height(28))
			ui.Text("Perpane").Style(heading)
		})
		e.appearanceBar()
		ui.Box().DragWindow().Style(s.Grow(1), s.Height(s.Fill))
		for _, c := range []struct {
			glyph  func() *ui.SVG
			label  string
			action func()
		}{
			{func() *ui.SVG { return minIcon }, "最小化", w.Minimize},
			{maxGlyph, "最大化或还原", w.ToggleMaximize},
			{func() *ui.SVG { return closeIcon }, "关闭", w.Close},
		} {
			ui.ButtonBase().Label(c.label).Tooltip(c.label).Style(s.Width(29), s.Height(29), s.Radius(15), s.Align(s.Center), s.Justify(s.Center), s.Hover(s.Background(s.Palette.SurfaceHover)), s.Pressed(s.Background(s.Palette.SurfacePressed))).OnClick(c.action).Children(func() {
				ui.Icon(c.glyph).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.Text))
			})
		}
	})
}

func (e *editor) controls(p *panel) {
	ui.Row().Style(card, s.Padding(16), s.Gap(14)).Children(func() {
		ui.Column().Style(s.Width(0), s.Grow(1), s.Gap(5)).Children(func() {
			orientation := "横屏"
			if p.H > p.W {
				orientation = "竖屏"
			}
			title := fmt.Sprintf("%s  ·  %s  ·  %.0f%%", p.Name, orientation, p.Scale*100)
			if p == e.span {
				title = "第 2 步  ·  选择跨屏壁纸"
			}
			ui.Text(title).Style(s.FontWeight(s.Bold), s.MaxLines(1)).TooltipTruncated()
			ui.Text(func() string {
				f := p.photo.Get()
				if f.Error != "" {
					return f.Error
				}
				if f.Path == "" {
					return "拖入图片或点击选择图片"
				}
				return filepath.Base(f.Path)
			}).Style(muted, s.MaxLines(1)).TooltipTruncated()
		})
		action := "选择图片…"
		if p == e.span {
			action = "选择跨屏壁纸…"
		}
		ui.Button(action).Style(s.AlignSelf(s.Start), s.Height(38)).Disabled(e.busy).OnClick(func() { e.pick(p) })
		ui.Column().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
			fit := p.fit
			if p != e.span && groupBounds(e.panels.Get(), p) != screenRect(p.Screen) {
				fit = ui.NewSignal(p.fit.Peek())
				ui.Watch(fit.Get, func(index, _ int) {
					if e.selected.Peek() == p && index != p.fit.Peek() {
						e.editTarget(p).fit.Set(index)
					}
				})
			}
			e.fitSlider(fit)
			ui.Text(func() string { return fitOptions[fit.Get()].hint }).Style(muted, s.Height(19), s.SingleLine(true))
		})
	})
}

func (e *editor) fitSlider(fit *ui.Signal[int]) {
	const width = 92
	parts := ui.SegmentedBase(fit)
	parts.Group.Label("适配方式").Style(s.Padding(3), s.Radius(10), s.Background(s.Palette.SurfaceHover)).Children(func() {
		ui.Box().Style(s.Position(s.Absolute), s.Left(3), s.Top(3), s.Width(width), s.Height(32), s.Radius(8),
			s.Background(accentTint), s.BorderWidth(1), s.BorderColor(accent),
			s.X(func() float32 { return float32(fit.Get() * width) }), ui.Animate(&ui.Transition{Pose: true, Animation: ui.Snappy}))
		for i, option := range fitOptions {
			parts.Segment().Label(option.label).Disabled(e.busy).
				Style(s.Width(width), s.Height(32), s.Align(s.Center), s.Justify(s.Center)).
				OnPointer(func(ev ui.PointerEvent) {
					if ev.Kind == ui.PointerMove && ev.Button == 0 && ev.Pressure > 0 {
						fit.Set(min(len(fitOptions)-1, max(0, int((float32(i*width)+ev.X)/width))))
					}
				}).Children(func() { ui.Text(option.label).Style(s.FontSize(13), s.TextColor(s.Palette.Text)) })
		}
	})
	previous := fit.Peek()
	ui.Watch(fit.Get, func(index, _ int) {
		if index != previous {
			e.message.Set("")
			previous = index
		}
	})
}
