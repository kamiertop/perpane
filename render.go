package main

import (
	"fmt"
	"image"
	"image/color"
	_ "image/jpeg"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/ui"
	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

type Choice struct{ Path, Fit string }

func decode(path string, preview bool) (image.Image, error) {
	img, o, e := decodeRaw(path, preview)
	if e != nil {
		return nil, e
	}
	return orient(img, o), nil
}

// decodeRaw returns the stored pixels and the EXIF orientation to apply.
func decodeRaw(path string, preview bool) (image.Image, int, error) {
	f, e := os.Open(path)
	if e != nil {
		return nil, 1, e
	}
	defer f.Close()
	if strings.EqualFold(filepath.Ext(path), ".jxl") {
		img, e := decodeJXL(f, preview)
		return img, 1, e
	}
	cfg, format, e := image.DecodeConfig(f)
	if e != nil {
		return nil, 1, fmt.Errorf("无法识别图片，请选择 JPEG、PNG 或 WebP 图片")
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > 80_000_000/cfg.Height {
		return nil, 1, fmt.Errorf("图片尺寸超出限制（8000 万像素）")
	}
	o := 1
	if format == "jpeg" {
		if _, e = f.Seek(0, 0); e != nil {
			return nil, 1, e
		}
		o = jpegOrientation(f)
	}
	if _, e = f.Seek(0, 0); e != nil {
		return nil, 1, e
	}
	img, _, e := image.Decode(f)
	return img, o, e
}

func thumbnail(path string) (*ui.Bitmap, error) {
	img, o, e := decodeRaw(path, true)
	if e != nil {
		return nil, e
	}
	b := img.Bounds()
	factor := min(1, 720/float64(max(b.Dx(), b.Dy())))
	dst := image.NewRGBA(image.Rect(0, 0, max(1, int(float64(b.Dx())*factor)), max(1, int(float64(b.Dy())*factor))))
	draw.BiLinear.Scale(dst, dst.Bounds(), img, b, draw.Src, nil)
	// Rotate after scaling so a large photo is copied only at preview size.
	return ui.NewBitmap(orient(dst, o)), nil
}

// centeredFit returns the largest centered rectangle with the requested aspect ratio.
func centeredFit(bounds, aspect image.Rectangle) image.Rectangle {
	scale := min(float64(bounds.Dx())/float64(aspect.Dx()), float64(bounds.Dy())/float64(aspect.Dy()))
	w := max(1, int(math.Round(float64(aspect.Dx())*scale)))
	h := max(1, int(math.Round(float64(aspect.Dy())*scale)))
	offset := image.Pt((bounds.Dx()-w)/2, (bounds.Dy()-h)/2)
	return image.Rect(0, 0, w, h).Add(bounds.Min.Add(offset))
}

func paint(dst *image.RGBA, r image.Rectangle, img image.Image, fit string) error {
	src := img.Bounds()
	switch fit {
	case "cover":
		src = centeredFit(src, r)
	case "contain":
		r = centeredFit(r, src)
	case "fill":
	default:
		return fmt.Errorf("未知适配方式")
	}
	draw.BiLinear.Scale(dst, r, img, src, draw.Over, nil)
	return nil
}

func compose(screens []Screen, choices map[string]Choice) (*image.RGBA, error) {
	return composeLayer(screens, Layer{Choices: choices})
}
func composeLayer(screens []Screen, l Layer) (*image.RGBA, error) {
	w, h := 0, 0
	density := 1.0
	for _, s := range screens {
		w = max(w, s.X+s.W)
		h = max(h, s.Y+s.H)
		density = max(density, float64(s.PixelW)/float64(s.W), float64(s.PixelH)/float64(s.H))
	}
	// Use one scale for the entire desktop. Round shared edges only once.
	if w <= 0 || h <= 0 || w > 16384 || h > 16384 || w*h > 64_000_000 {
		return nil, fmt.Errorf("桌面尺寸超出限制")
	}
	density = min(density, 16384/float64(max(w, h)), math.Sqrt(64_000_000/float64(w*h)))
	px := func(n int) int { return int(math.Round(float64(n) * density)) }
	dst := image.NewRGBA(image.Rect(0, 0, px(w), px(h)))
	draw.Draw(dst, dst.Bounds(), image.NewUniform(color.Black), image.Point{}, draw.Src)
	rects := map[string]image.Rectangle{}
	for _, s := range screens {
		rects[s.ID] = image.Rect(px(s.X), px(s.Y), px(s.X+s.W), px(s.Y+s.H))
	}
	groups := map[string][]string{}
	for _, ids := range l.Groups {
		for _, id := range ids {
			groups[id] = ids
		}
	}
	done := map[string]bool{}
	for _, s := range screens {
		if done[s.ID] {
			continue
		}
		ids := groups[s.ID]
		if len(ids) == 0 {
			ids = []string{s.ID}
		}
		var area image.Rectangle
		for _, id := range ids {
			area = area.Union(rects[id])
		}
		c := l.Choices[s.ID]
		if c.Path == "" {
			return nil, fmt.Errorf("请为 %s 选择图片", s.Name)
		}
		img, err := decode(c.Path, false)
		if err != nil {
			return nil, fmt.Errorf("%s · %w", s.Name, err)
		}
		// Clip each projection to its member. Gaps may contain another group's monitors.
		for _, id := range ids {
			if rects[id].Empty() {
				continue
			}
			done[id] = true
			if err := paint(dst.SubImage(rects[id]).(*image.RGBA), area, img, c.Fit); err != nil {
				return nil, err
			}
		}
	}
	return dst, nil
}
