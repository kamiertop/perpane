package main

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (e *editor) layout(size ui.Size) {
	panels := e.panels.Get()
	if len(panels) == 0 {
		ui.Text(func() string {
			if e.busy.Get() {
				return "正在读取显示器…"
			}
			return "未连接到 GNOME 显示器服务"
		}).Style(muted)
		return
	}
	if size.Width < 64 || size.Height < 64 {
		return
	}
	if marks := e.marks.Get(); len(marks) >= 2 && e.span.photo.Get().Preview != nil {
		panels = spanPreview(panels, e.span, marks)
	}
	var width, height int
	for _, p := range panels {
		width = max(width, p.X+p.W)
		height = max(height, p.Y+p.H)
	}
	k := min((size.Width-52)/float32(width), (size.Height-44)/float32(height))
	left, top := (size.Width-float32(width)*k)/2, (size.Height-float32(height)*k)/2
	for i, p := range panels {
		x, y := left+float32(p.X)*k, top+float32(p.Y)*k
		w, h := float32(p.W)*k-6, float32(p.H)*k-6
		e.monitor(panels, p, i+1, x+3, y+3, max(1, w), max(1, h))
	}
}

func (e *editor) monitor(panels []*panel, p *panel, number int, x, y, w, h float32) {
	resolution := fmt.Sprintf("%d × %d", p.PixelW, p.PixelH)
	label := fmt.Sprintf("%d   %s", number, p.Name)
	for i, q := range panels {
		if q != p && q.photo == p.photo {
			label += fmt.Sprintf(" · 组 %d", min(i+1, number))
			break
		}
	}
	if p.Primary {
		label += "  ·  主屏"
	}
	ui.ButtonBase().Label(p.ID).Disabled(e.busy).Style(
		s.Position(s.Absolute), s.Left(x), s.Top(y), s.Width(w), s.Height(h), s.Radius(11), s.BorderWidth(3), s.Overflow(s.Clip),
		s.Dynamic(func() s.Attr {
			if marks := e.marks.Get(); marks != nil {
				if marks[p.ID] {
					return s.Of(s.BorderColor(s.Hex("#00ba99")), s.Background(s.Hex("#c8e7df")))
				}
				return s.Of(s.BorderColor(s.Hex("#8999a2")), s.Background(s.Hex("#dce5eb")), s.Hover(s.BorderColor(s.Hex("#58a79d"))))
			}
			if e.selected.Get() == p {
				return s.Of(s.BorderColor(s.Hex("#00bd9b")), s.Background(s.Hex("#c8e7df")))
			}
			return s.Of(s.BorderColor(s.Hex("#9cabb4")), s.Background(s.Hex("#dce5eb")), s.Hover(s.BorderColor(s.Hex("#58a79d"))))
		}),
	).OnFileDrop(func(paths []string) { e.drop(p, paths) }).OnClick(func() {

		if e.marks.Peek() != nil {
			e.mark(p)
			return
		}
		e.selected.Set(p)
		e.message.Set("")
	}).Children(func() {
		ui.Dynamic(func() {
			if img := p.photo.Get().Preview; img != nil {
				area := groupBounds(panels, p)
				kx, ky := w/float32(p.W), h/float32(p.H)
				ui.Image(img).Fit(fitOptions[p.fit.Get()].preview).Style(s.Position(s.Absolute), s.Left(float32(area.Min.X-p.X)*kx), s.Top(float32(area.Min.Y-p.Y)*ky), s.Width(float32(area.Dx())*kx), s.Height(float32(area.Dy())*ky), s.Background(s.Hex("#000000")))
			} else if h > 116 && w > 90 && e.marks.Get() == nil {
				ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Text("拖入图片").Style(s.FontSize(14), s.TextColor(s.Hex("#365c55")))
				})
			}
		})
		ui.Dynamic(func() {
			if marks := e.marks.Get(); marks != nil {
				groupOverlay(marks[p.ID], w, len(marks) >= 2 && e.span.photo.Get().Preview != nil)
			} else if e.selected.Get() == p {
				// Draw inside the photo without resizing or tinting the preview.
				ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(s.Fill), s.Height(s.Fill), s.Radius(8), s.BorderWidth(2), s.BorderColor(s.Hex("#ffffff")))

			}
		})
		ui.Dynamic(func() {
			if e.marks.Get() != nil && h < 124 && !(len(e.marks.Get()) >= 2 && e.span.photo.Get().Preview != nil) {
				return
			}
			ui.Column().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(8, 2)).Children(func() {
				badge := s.Of(s.Background(s.Hex("#162e36dd")), s.Radius(6), s.Padding(4, 7), s.TextColor(s.Hex("#ffffff")), s.MaxLines(1))
				selected := e.marks.Get() == nil && e.selected.Get() == p
				highlight := s.Of(s.Background(s.Hex("#006553")), s.BorderWidth(1), s.BorderColor(s.Hex("#ffffff")), s.FontWeight(s.Bold))
				if h > 72 {
					title := label
					if w < 148 {
						title = fmt.Sprintf("%d", number)
						if p.Primary {
							title += " · 主屏"
						}
					}
					if e.marks.Get()[p.ID] && len(e.marks.Get()) >= 2 && e.span.photo.Get().Preview != nil {
						ui.Text(fmt.Sprintf("✓  %d", number)).Style(badge, highlight, s.FontSize(13))
					} else if selected {
						title = fmt.Sprintf("✓  正在编辑 · %d", number)
						if w >= 248 {
							title = "✓  正在编辑  ·  " + label
						} else if w < 132 {
							title = fmt.Sprintf("✓  %d", number)
						}
						ui.Text(title).Style(badge, highlight, s.FontSize(13))
					} else {
						ui.Text(title).Style(badge, s.FontSize(12))
					}
					ui.Spacer()
				} else if selected {
					badge = s.Of(badge, highlight)
				}
				ui.Text(resolution).Style(badge, s.FontWeight(s.Bold), s.FontSize(min(float32(17), max(float32(9), (w-24)/7))))
			})
		})
	})
}

// Paint above the image so the selection stays visible even on full-bleed photos.
func groupOverlay(marked bool, w float32, preview bool) {
	frame := s.Of(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(s.Fill), s.Height(s.Fill), s.Radius(8), s.Align(s.Center), s.Justify(s.Center))
	if !marked {
		ui.Box().Style(frame, s.Background(s.Hex("#10232e66")))
		return
	}
	if preview {
		ui.Box().Style(frame, s.BorderWidth(2), s.BorderColor(s.Hex("#ffffff")))
		return
	}
	label := "✓  已选"
	if w < 108 {
		label = "✓"
	}
	ui.Box().Style(frame, s.Background(s.Hex("#00bb9b36")), s.BorderWidth(2), s.BorderColor(s.Hex("#ffffffed"))).Children(func() {
		ui.Text(label).Style(s.FontSize(14), s.FontWeight(s.Bold), s.SingleLine(true), s.TextColor(s.Hex("#ffffff")), s.Background(s.Hex("#006555")), s.BorderWidth(1), s.BorderColor(s.Hex("#ffffff")), s.Radius(18), s.Padding(5, 10))
	})
}
