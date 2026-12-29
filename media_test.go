//go:build media

// Regenerates the README screenshots and the intro video from the real UI:
//
//	just media
//
// Wallpapers are drawn here, so the media carry no third-party artwork.
package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"math"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"golang.org/x/image/draw"
)

// ---------------------------------------------------------------- wallpapers

type palette struct {
	top, bottom, sun   color.RGBA
	layers             []color.RGBA // far to near
	sunX, sunY, sunR   float64      // fractions of width, height and the short side
	stars              bool
	peaks, baseH, ampH float64
}

func rgb(hex uint32) color.RGBA {
	return color.RGBA{uint8(hex >> 16), uint8(hex >> 8), uint8(hex), 255}
}

func mix(a, b color.RGBA, t float64) color.RGBA {
	t = max(0, min(1, t))
	f := func(x, y uint8) uint8 { return uint8(math.Round(float64(x) + (float64(y)-float64(x))*t)) }
	return color.RGBA{f(a.R, b.R), f(a.G, b.G), f(a.B, b.B), 255}
}

func hash(i int64, salt uint32) float64 {
	x := uint64(i)*0x9E3779B97F4A7C15 ^ uint64(salt)*0xBF58476D1CE4E5B9
	x ^= x >> 31
	x *= 0x94D049BB133111EB
	x ^= x >> 29
	return float64(x>>11) / float64(1<<53)
}

func valueNoise(u float64, salt uint32) float64 {
	i := math.Floor(u)
	f := u - i
	f = f * f * (3 - 2*f)
	return hash(int64(i), salt)*(1-f) + hash(int64(i)+1, salt)*f
}

func fractal(u float64, salt uint32) float64 {
	sum, amp, norm := 0.0, 1.0, 0.0
	for o := range 6 {
		sum += valueNoise(u*math.Pow(2, float64(o)), salt+uint32(o)*7919) * amp
		norm += amp
		amp *= 0.42
	}
	return sum / norm
}

func landscape(w, h int, p palette, seed uint32) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	n := len(p.layers)
	short := float64(min(w, h))
	ridges := make([][]float64, n)
	for l := range n {
		depth := float64(l) / float64(n-1)
		base := float64(h) * (p.baseH + (0.92-p.baseH)*depth*0.85)
		amp := float64(h) * p.ampH * (1 - 0.45*depth)
		ridges[l] = make([]float64, w)
		for x := range w {
			u := float64(x) / short * p.peaks * (1 + depth*0.8)
			v := fractal(u+float64(l)*13.7, seed+uint32(l)*101)
			ridges[l][x] = base - amp*math.Pow(v, 1.4)*1.6
		}
	}
	sx, sy, sr := p.sunX*float64(w), p.sunY*float64(h), p.sunR*short
	for y := range h {
		t := float64(y) / float64(h-1)
		sky := mix(p.top, p.bottom, t*t*(3-2*t))
		for x := range w {
			c := sky
			d := math.Hypot(float64(x)-sx, float64(y)-sy)
			c = mix(c, p.sun, 0.45*math.Exp(-max(0, d-sr)/(sr*2.2)))
			c = mix(c, p.sun, sr+0.5-d)
			for l := range n {
				cov := float64(y) + 1 - ridges[l][x]
				if cov <= 0 {
					continue
				}
				depth := float64(l) / float64(n-1)
				k := (float64(y) - ridges[l][x]) / (float64(h) * 0.3)
				layer := mix(mix(p.layers[l], p.bottom, 0.3*(1-depth)), p.layers[l], k)
				c = mix(c, layer, cov)
			}
			img.SetRGBA(x, y, c)
		}
	}
	if p.stars {
		rng := rand.New(rand.NewSource(int64(seed)))
		for range w * h / 900 {
			x, y := rng.Intn(w), rng.Intn(h*6/10)
			if float64(y) >= ridges[0][x]-4 || math.Hypot(float64(x)-sx, float64(y)-sy) < sr*2 {
				continue
			}
			a := 0.25 + 0.6*rng.Float64()*(1-float64(y)/float64(h))
			img.SetRGBA(x, y, mix(img.RGBAAt(x, y), rgb(0xffffff), a))
		}
	}
	return img
}

type wallpaper struct {
	name string
	w, h int
	p    palette
}

var wallpapers = []wallpaper{
	{"晨曦.png", 1080, 1920, palette{top: rgb(0x6f58a8), bottom: rgb(0xf9b98a), sun: rgb(0xfff3c8),
		layers: []color.RGBA{rgb(0xec9a83), rgb(0xd77a77), rgb(0xb35d70), rgb(0x854463), rgb(0x52304f)},
		sunX:   0.5, sunY: 0.32, sunR: 0.1, peaks: 3.2, baseH: 0.56, ampH: 0.11}},
	{"远山.png", 1920, 1080, palette{top: rgb(0x5fb2b0), bottom: rgb(0xf4f1c6), sun: rgb(0xfdf6c8),
		layers: []color.RGBA{rgb(0x86bfb6), rgb(0x62a29d), rgb(0x438584), rgb(0x2b6568), rgb(0x1a4651)},
		sunX:   0.66, sunY: 0.33, sunR: 0.08, peaks: 2.6, baseH: 0.48, ampH: 0.2}},
	{"金色山脉.png", 4000, 1400, palette{top: rgb(0x4d6fa8), bottom: rgb(0xffd99a), sun: rgb(0xfff1c2),
		layers: []color.RGBA{rgb(0xe3a06e), rgb(0xc47c5a), rgb(0x9a5a4c), rgb(0x6a3f42), rgb(0x3a2a3c)},
		sunX:   0.7, sunY: 0.25, sunR: 0.09, peaks: 2.4, baseH: 0.52, ampH: 0.24}},
	{"暮色竖屏.png", 1080, 1920, palette{top: rgb(0x0c1230), bottom: rgb(0x3c4f86), sun: rgb(0xf0eedb),
		layers: []color.RGBA{rgb(0x34447a), rgb(0x283766), rgb(0x1d2a52), rgb(0x141d3c), rgb(0x0b1129)},
		sunX:   0.38, sunY: 0.3, sunR: 0.08, stars: true, peaks: 3, baseH: 0.56, ampH: 0.11}},
	{"暮色.png", 1920, 1080, palette{top: rgb(0x0c1230), bottom: rgb(0x3c4f86), sun: rgb(0xf0eedb),
		layers: []color.RGBA{rgb(0x34447a), rgb(0x283766), rgb(0x1d2a52), rgb(0x141d3c), rgb(0x0b1129)},
		sunX:   0.28, sunY: 0.26, sunR: 0.07, stars: true, peaks: 2.6, baseH: 0.5, ampH: 0.2}},
	{"星河.png", 1080, 1920, palette{top: rgb(0x0b1d2b), bottom: rgb(0x58cdb0), sun: rgb(0xfdf6d0),
		layers: []color.RGBA{rgb(0x2f8a80), rgb(0x236f68), rgb(0x185552), rgb(0x0f3c3b), rgb(0x092628)},
		sunX:   0.42, sunY: 0.28, sunR: 0.1, stars: true, peaks: 3.2, baseH: 0.56, ampH: 0.12}},
	{"落日山脊.png", 1920, 1080, palette{top: rgb(0x1c1c42), bottom: rgb(0xe67c7c), sun: rgb(0xffe0a8),
		layers: []color.RGBA{rgb(0x9a5584), rgb(0x76426f), rgb(0x53315d), rgb(0x332347), rgb(0x1b1730)},
		sunX:   0.7, sunY: 0.33, sunR: 0.08, stars: true, peaks: 2.6, baseH: 0.5, ampH: 0.2}},
}

func writePNG(t *testing.T, path string, img image.Image) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err = (&png.Encoder{CompressionLevel: png.BestCompression}).Encode(f, img); err != nil {
		t.Fatal(err)
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
}

// paintWallpapers draws every wallpaper once into dir, keyed by file name.
func paintWallpapers(t *testing.T, dir string) map[string]string {
	t.Helper()
	paths := map[string]string{}
	for i, w := range wallpapers {
		path := filepath.Join(dir, w.name)
		writePNG(t, path, landscape(w.w, w.h, w.p, uint32(i*977+11)))
		paths[w.name] = path
	}
	return paths
}

// ---------------------------------------------------------------- editor

func mainScreens() []Screen {
	return []Screen{
		{ID: "DP-1", Name: "DP-1", W: 1080, H: 1920, PixelW: 1080, PixelH: 1920, Scale: 1},
		{ID: "DP-2", Name: "DP-2", X: 1080, Y: 192, W: 3072, H: 1728, PixelW: 3840, PixelH: 2160, Scale: 1.25, Primary: true},
	}
}

func twoLandscapes() []Screen {
	return []Screen{
		{ID: "DP-1", Name: "DP-1", W: 2560, H: 1440, PixelW: 2560, PixelH: 1440, Scale: 1, Primary: true},
		{ID: "DP-2", Name: "DP-2", X: 2560, W: 2560, H: 1440, PixelW: 2560, PixelH: 1440, Scale: 1},
	}
}

func pair(a, b string) Layer {
	return Layer{Choices: map[string]Choice{"DP-1": {a, "cover"}, "DP-2": {b, "cover"}}}
}

func demoEditor(t *testing.T, screens []Screen, libs profileLibraries) *editor {
	t.Helper()
	m := &Manager{dir: t.TempDir(), screens: screens}
	m.settings.Libraries = libs
	e := newEditor(m)
	var names [len(modeNames)][]string
	for i := range names {
		for name := range *libs.forMode(appearance(i)) {
			names[i] = append(names[i], name)
		}
		slices.Sort(names[i])
	}
	e.update(State{Screens: screens, Names: names})
	return e
}

func setPhotos(ps []*panel, paths map[string]string) {
	for _, p := range ps {
		if path, ok := paths[p.ID]; ok {
			p.photo.Set(photo(path))
		}
	}
}

func panelByID(ps []*panel, id string) *panel {
	for _, p := range ps {
		if p.ID == id {
			return p
		}
	}
	return nil
}

func activate(e *editor, mode appearance, name string) {
	f := &e.profiles[mode]
	f.active = name
	f.profileName.Set(name)
}

func settle(e *editor, tt *ui.Tester) {
	for tt.Frame(); e.busy.Peek(); tt.Frame() {
		time.Sleep(time.Millisecond)
	}
	for range 30 {
		tt.Frame()
	}
}

// ---------------------------------------------------------------- screenshots

func screenshots(t *testing.T, w map[string]string, out string) {
	// Light appearance, light tab of a saved profile.
	libs := profileLibraries{
		Light: map[string]Layer{"春日远山": pair(w["晨曦.png"], w["远山.png"])},
		Dark:  map[string]Layer{"暮色": pair(w["暮色竖屏.png"], w["暮色.png"]), "星河": pair(w["星河.png"], w["暮色.png"]), "夜航": pair(w["星河.png"], w["落日山脊.png"])},
	}
	e := demoEditor(t, mainScreens(), libs)
	setPhotos(e.drafts[lightMode], map[string]string{"DP-1": w["晨曦.png"], "DP-2": w["远山.png"]})
	setPhotos(e.drafts[darkMode], map[string]string{"DP-1": w["星河.png"], "DP-2": w["落日山脊.png"]})
	e.editMode(lightMode)
	activate(e, lightMode, "春日远山")
	activate(e, darkMode, "夜航")
	e.selected.Set(panelByID(e.panels.Peek(), "DP-2"))
	e.canRestore.Set(true)
	tt := ui.NewTester(e.view, 1000, 710)
	tt.SetDark(false)
	settle(e, tt)
	writePNG(t, filepath.Join(out, "perpane.png"), tt.Image())
	tt.Close()

	// Dark appearance with the profile list open.
	e = demoEditor(t, mainScreens(), libs)
	setPhotos(e.drafts[lightMode], map[string]string{"DP-1": w["晨曦.png"], "DP-2": w["远山.png"]})
	setPhotos(e.drafts[darkMode], map[string]string{"DP-1": w["星河.png"], "DP-2": w["落日山脊.png"]})
	e.editMode(darkMode)
	activate(e, lightMode, "春日远山")
	activate(e, darkMode, "夜航")
	e.selected.Set(panelByID(e.panels.Peek(), "DP-2"))
	e.canRestore.Set(true)
	tt = ui.NewTester(e.view, 1000, 710)
	tt.SetDark(true)
	settle(e, tt)
	if err := tt.Click("夜航"); err != nil {
		t.Fatal(err)
	}
	if box, ok := tt.Find("星河"); ok {
		tt.MoveTo(ui.Point{X: box.X + box.W/2, Y: box.Y + box.H/2})
	}
	settle(e, tt)
	writePNG(t, filepath.Join(out, "profiles.png"), tt.Image())
	tt.Close()

	// A panorama across two side-by-side monitors, before committing.
	e = demoEditor(t, twoLandscapes(), profileLibraries{})
	setPhotos(e.panels.Peek(), map[string]string{"DP-1": w["远山.png"], "DP-2": w["暮色.png"]})
	e.startSpan()
	e.spanAll(true)
	e.span.photo.Set(photo(w["金色山脉.png"]))
	tt = ui.NewTester(e.view, 1000, 710)
	tt.SetDark(false)
	settle(e, tt)
	writePNG(t, filepath.Join(out, "panorama.png"), tt.Image())
	tt.Close()
}

// ---------------------------------------------------------------- video

const stageW, stageH = 1280, 840
const appX, appY = 140, 28

type stage struct {
	caption                           *ui.Signal[string]
	captionA, titleA, desktopA, darkA *ui.Signal[float32]
	ending                            *ui.Signal[bool]
	background                        *ui.Bitmap
	desktop                           []monitorShot
}

type monitorShot struct {
	x, y, w, h  float32
	light, dark *ui.Bitmap
}

var appShadow = s.BoxShadow{Y: 22, Blur: 60, Color: s.RGBA(0, 0, 0, 0.5)}

func backdrop() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, stageW, stageH))
	a, b, glow := rgb(0x0e2a2f), rgb(0x1b2142), rgb(0x1f6f66)
	rng := rand.New(rand.NewSource(7))
	for y := range stageH {
		for x := range stageW {
			t := (float64(x)/stageW + float64(y)/stageH) / 2
			c := mix(a, b, t)
			d := math.Hypot(float64(x)-stageW*0.3, float64(y)-stageH*0.2) / stageW
			c = mix(c, glow, 0.35*math.Exp(-d*d*6))
			// Dither so the encoder does not band the dark gradient.
			n := func(v uint8) uint8 { return uint8(max(0, min(255, int(v)+rng.Intn(3)-1))) }
			img.SetRGBA(x, y, color.RGBA{n(c.R), n(c.G), n(c.B), 255})
		}
	}
	return img
}

func (st *stage) view(e *editor) func() {
	return func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Image(st.background).Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(stageW), s.Height(stageH))
			ui.Box().Style(s.Position(s.Absolute), s.Left(appX), s.Top(appY), s.Width(1000), s.Height(710), s.Radius(windowRadius), s.Shadow(appShadow)).Children(e.view)
			ui.Dynamic(func() {
				if st.desktopA.Get() > 0 {
					st.desktopView()
				}
			})
			ui.Dynamic(func() {
				if st.titleA.Get() > 0 {
					st.titleView()
				}
			})
			ui.Row().Style(s.Position(s.Absolute), s.Left(0), s.Top(764), s.Width(stageW), s.Justify(s.Center), s.Opacity(st.captionA)).Children(func() {
				ui.Dynamic(func() {
					if text := st.caption.Get(); text != "" {
						ui.Text(text).Style(s.FontSize(22), s.FontWeight(s.Bold), s.TextColor(s.Hex("#ffffff")), s.Background(s.Hex("#00000059")), s.Radius(22), s.Padding(9, 22))
					}
				})
			})
		})
	}
}

func (st *stage) desktopView() {
	ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(stageW), s.Height(stageH), s.Opacity(st.desktopA)).Children(func() {
		ui.Image(st.background).Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(stageW), s.Height(stageH))
		for _, m := range st.desktop {
			bezel := float32(7)
			ui.Box().Style(s.Position(s.Absolute), s.Left(m.x+m.w/2-9), s.Top(m.y+m.h+bezel), s.Width(18), s.Height(34), s.Background(s.Hex("#2a2d33")))
			ui.Box().Style(s.Position(s.Absolute), s.Left(m.x+m.w/2-64), s.Top(m.y+m.h+bezel+32), s.Width(128), s.Height(9), s.Radius(4), s.Background(s.Hex("#34383f")))
			ui.Box().Style(s.Position(s.Absolute), s.Left(m.x-bezel), s.Top(m.y-bezel), s.Width(m.w+2*bezel), s.Height(m.h+2*bezel), s.Radius(10),
				s.Background(s.Hex("#0b0c0f")), s.Shadow(appShadow), s.Padding(bezel), s.Overflow(s.Clip)).Children(func() {
				ui.Box().Style(s.Width(m.w), s.Height(m.h), s.Overflow(s.Clip), s.Radius(3)).Children(func() {
					ui.Image(m.light).Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(m.w), s.Height(m.h))
					ui.Image(m.dark).Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(m.w), s.Height(m.h), s.Opacity(st.darkA))
				})
			})
		}
	})
}

func (st *stage) titleView() {
	ui.Column().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(stageW), s.Height(stageH), s.Align(s.Center), s.Justify(s.Center), s.Gap(14), s.Opacity(st.titleA)).Children(func() {
		ui.Image(st.background).Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(stageW), s.Height(stageH))
		ui.Image(appIcon).Style(s.Width(104), s.Height(104))
		ui.Text("Perpane").Style(s.FontSize(58), s.FontWeight(s.Bold), s.TextColor(s.Hex("#ffffff")))
		ui.Text("为 GNOME 的每块显示器单独选壁纸，或让一张全景图跨越多块屏幕").Style(s.FontSize(22), s.TextColor(s.Hex("#ffffffd9")))
		ui.Dynamic(func() {
			if st.ending.Get() {
				ui.Text("github.com/kamiertop/perpane").Style(s.FontSize(18), s.TextColor(s.Hex("#7fe0cf")), s.MarginTop(10))
			}
		})
	})
}

// desktopShots composes the plan at a small scale and lays the monitors out
// within the stage, as GNOME would show them.
func desktopShots(t *testing.T, screens []Screen, light, dark Layer) []monitorShot {
	t.Helper()
	const k = 4
	small := slices.Clone(screens)
	var w, h int
	for i := range small {
		sc := &small[i]
		sc.X, sc.Y, sc.W, sc.H = sc.X/k, sc.Y/k, sc.W/k, sc.H/k
		sc.PixelW, sc.PixelH = sc.W, sc.H
		w, h = max(w, sc.X+sc.W), max(h, sc.Y+sc.H)
	}
	lightImg, err := composeLayer(small, light)
	if err != nil {
		t.Fatal(err)
	}
	darkImg, err := composeLayer(small, dark)
	if err != nil {
		t.Fatal(err)
	}
	const gap = 28
	scale := min(float32(980-gap)/float32(w), 560/float32(h))
	left := (stageW - (float32(w)*scale + gap)) / 2
	top := float32(150)
	var shots []monitorShot
	for i, sc := range small {
		r := image.Rect(sc.X, sc.Y, sc.X+sc.W, sc.Y+sc.H)
		crop := func(src *image.RGBA) *ui.Bitmap {
			dst := image.NewRGBA(image.Rect(0, 0, r.Dx(), r.Dy()))
			draw.Copy(dst, image.Point{}, src, r, draw.Src, nil)
			return ui.NewBitmap(dst)
		}
		shots = append(shots, monitorShot{
			x: left + float32(sc.X)*scale + float32(i*gap), y: top + float32(sc.Y)*scale,
			w: float32(sc.W) * scale, h: float32(sc.H) * scale,
			light: crop(lightImg), dark: crop(darkImg),
		})
	}
	return shots
}

// recorder plays the scripted tour, compositing the pointer onto each frame.
type recorder struct {
	t       *testing.T
	tt      *ui.Tester
	e       *editor
	st      *stage
	out     io.WriteCloser
	pointer ui.Point
	shown   bool
	carry   *image.RGBA
	dragged bool
	rings   []ring
	arrow   *image.RGBA
}

type ring struct {
	at  ui.Point
	age int
}

const frameTime = 32 * time.Millisecond // two Tester frames

func frames(seconds float64) int { return int(math.Round(seconds / frameTime.Seconds())) }

func (r *recorder) frame() {
	if r.dragged {
		r.tt.DragFiles(r.pointer)
		r.tt.Frame()
	} else if r.shown {
		r.tt.MoveTo(r.pointer)
	} else {
		r.tt.Frame()
	}
	r.tt.Frame()
	img := r.tt.Image()
	if img.Rect.Dx() != stageW || img.Rect.Dy() != stageH {
		r.t.Fatalf("frame is %v", img.Rect)
	}
	for i := range r.rings {
		drawRing(img, r.rings[i])
		r.rings[i].age++
	}
	r.rings = slices.DeleteFunc(r.rings, func(g ring) bool { return g.age > 14 })
	if r.carry != nil {
		at := image.Pt(int(r.pointer.X)+14, int(r.pointer.Y)+18)
		draw.Draw(img, r.carry.Rect.Add(at), r.carry, image.Point{}, draw.Over)
	}
	if r.shown {
		at := image.Pt(int(r.pointer.X)-2, int(r.pointer.Y)-2)
		draw.Draw(img, r.arrow.Rect.Add(at), r.arrow, image.Point{}, draw.Over)
	}
	if _, err := r.out.Write(img.Pix); err != nil {
		r.t.Fatal(err)
	}
}

func (r *recorder) hold(seconds float64) {
	for range frames(seconds) {
		r.frame()
	}
}

func (r *recorder) idle() {
	for r.e.busy.Peek() {
		r.tt.Frame()
		time.Sleep(time.Millisecond)
	}
}

func (r *recorder) moveTo(p ui.Point, seconds float64) {
	from := r.pointer
	n := max(1, frames(seconds))
	for i := 1; i <= n; i++ {
		t := float32(i) / float32(n)
		t = t * t * (3 - 2*t)
		r.pointer = ui.Point{X: from.X + (p.X-from.X)*t, Y: from.Y + (p.Y-from.Y)*t}
		r.frame()
	}
}

func (r *recorder) center(label string) ui.Point {
	box, ok := r.tt.Find(label)
	if !ok {
		r.t.Fatalf("no %q in %v", label, r.tt.Texts())
	}
	return ui.Point{X: box.X + box.W/2, Y: box.Y + box.H/2}
}

func (r *recorder) click(label string) {
	r.moveTo(r.center(label), 0.55)
	r.hold(0.1)
	r.rings = append(r.rings, ring{at: r.pointer})
	if err := r.tt.Click(label); err != nil {
		r.t.Fatal(err)
	}
	r.idle()
	r.hold(0.35)
}

func (r *recorder) drop(path, label string) {
	img, err := decode(path, true)
	if err != nil {
		r.t.Fatal(err)
	}
	b := img.Bounds()
	tw := 92
	th := tw * b.Dy() / b.Dx()
	if th > 120 {
		th, tw = 120, 120*b.Dx()/b.Dy()
	}
	thumb := image.NewRGBA(image.Rect(0, 0, tw+6, th+6))
	draw.Draw(thumb, thumb.Rect, image.NewUniform(color.RGBA{255, 255, 255, 235}), image.Point{}, draw.Src)
	draw.BiLinear.Scale(thumb, image.Rect(3, 3, tw+3, th+3), img, b, draw.Src, nil)
	r.moveTo(ui.Point{X: 70, Y: 790}, 0.45)
	r.hold(0.15)
	r.carry = thumb
	r.dragged = true
	r.moveTo(r.center(label), 1.1)
	r.hold(0.1)
	if !r.tt.DropFiles(r.pointer, path) {
		r.t.Fatalf("%s refused the drop", label)
	}
	r.carry, r.dragged = nil, false
	r.rings = append(r.rings, ring{at: r.pointer})
	r.idle()
	r.hold(0.6)
}

func (r *recorder) fade(v *ui.Signal[float32], to float32, seconds float64) {
	from := v.Peek()
	n := max(1, frames(seconds))
	for i := 1; i <= n; i++ {
		t := float32(i) / float32(n)
		v.Set(from + (to-from)*t*t*(3-2*t))
		r.frame()
	}
}

func (r *recorder) say(text string) {
	if r.st.caption.Peek() != "" {
		r.fade(r.st.captionA, 0, 0.2)
	}
	r.st.caption.Set(text)
	r.fade(r.st.captionA, 1, 0.25)
}

// pointerArrow rasterizes a white arrow with a dark outline.
func pointerArrow() *image.RGBA {
	poly := [][2]float64{{0, 0}, {0, 17}, {4.4, 13}, {7.4, 19.6}, {10, 18.5}, {7.1, 12.1}, {12.6, 12.1}}
	const scale, pad, ss = 1.25, 3.0, 4
	inside := func(x, y float64) bool {
		in := false
		for i, j := 0, len(poly)-1; i < len(poly); j, i = i, i+1 {
			xi, yi := poly[i][0]*scale+pad, poly[i][1]*scale+pad
			xj, yj := poly[j][0]*scale+pad, poly[j][1]*scale+pad
			if (yi > y) != (yj > y) && x < (xj-xi)*(y-yi)/(yj-yi)+xi {
				in = !in
			}
		}
		return in
	}
	near := func(x, y, r float64) (any, all bool) {
		all = true
		for a := 0.0; a < 2*math.Pi; a += math.Pi / 6 {
			v := inside(x+r*math.Cos(a), y+r*math.Sin(a))
			any, all = any || v, all && v
		}
		return
	}
	img := image.NewRGBA(image.Rect(0, 0, 24, 32))
	for py := range 32 {
		for px := range 24 {
			var white, dark float64
			for sy := range ss {
				for sx := range ss {
					x, y := float64(px)+(float64(sx)+0.5)/ss, float64(py)+(float64(sy)+0.5)/ss
					outer, _ := near(x, y, 1.4)
					_, core := near(x, y, 0.2)
					if core && inside(x, y) {
						white++
					} else if outer || inside(x, y) {
						dark++
					}
				}
			}
			white /= ss * ss
			dark /= ss * ss
			a := white + dark
			if a == 0 {
				continue
			}
			v := uint8(255 * white)
			img.SetRGBA(px, py, color.RGBA{v, v, v, uint8(255 * a)}) // premultiplied
		}
	}
	return img
}

func drawRing(img *image.RGBA, g ring) {
	t := float64(g.age) / 14
	radius := 8 + 20*t
	alpha := 0.6 * (1 - t)
	cx, cy := float64(g.at.X), float64(g.at.Y)
	for y := int(cy - radius - 3); y <= int(cy+radius+3); y++ {
		for x := int(cx - radius - 3); x <= int(cx+radius+3); x++ {
			if !(image.Point{x, y}).In(img.Rect) {
				continue
			}
			d := math.Abs(math.Hypot(float64(x)+0.5-cx, float64(y)+0.5-cy) - radius)
			a := alpha * max(0, min(1, 2.5-d))
			if a > 0 {
				img.SetRGBA(x, y, mix(img.RGBAAt(x, y), rgb(0x3ee0c2), a))
			}
		}
	}
}

func video(t *testing.T, w map[string]string, out string) {
	libs := profileLibraries{
		Light: map[string]Layer{"春日远山": pair(w["晨曦.png"], w["远山.png"])},
		Dark:  map[string]Layer{"暮色": pair(w["暮色竖屏.png"], w["暮色.png"]), "星河": pair(w["星河.png"], w["暮色.png"]), "夜航": pair(w["星河.png"], w["落日山脊.png"])},
	}
	screens := mainScreens()
	e := demoEditor(t, screens, libs)
	setPhotos(e.drafts[lightMode], map[string]string{"DP-1": w["晨曦.png"], "DP-2": w["远山.png"]})
	setPhotos(e.drafts[darkMode], map[string]string{"DP-1": w["暮色竖屏.png"], "DP-2": w["暮色.png"]})
	st := &stage{
		caption: ui.NewSignal(""), captionA: ui.NewSignal[float32](0), titleA: ui.NewSignal[float32](1),
		desktopA: ui.NewSignal[float32](0), darkA: ui.NewSignal[float32](0), ending: ui.NewSignal(false),
		background: ui.NewBitmap(backdrop()),
	}
	tt := ui.NewTester(st.view(e), stageW, stageH)
	defer tt.Close()
	tt.SetDark(false)
	settle(e, tt)

	file := filepath.Join(out, "perpane-intro.mp4")
	cmd := exec.Command("ffmpeg", "-y", "-loglevel", "error",
		"-f", "rawvideo", "-pix_fmt", "rgba", "-s", fmt.Sprintf("%dx%d", stageW, stageH), "-framerate", "31.25", "-i", "-",
		"-vf", "fps=30,format=yuv420p", "-c:v", "libx264", "-preset", "slow", "-crf", "20", "-tune", "animation",
		"-movflags", "+faststart", file)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	cmd.Stderr = os.Stderr
	if err = cmd.Start(); err != nil {
		t.Fatal(err)
	}
	r := &recorder{t: t, tt: tt, e: e, st: st, out: stdin, arrow: pointerArrow(), pointer: ui.Point{X: 1180, Y: 700}}

	// Title.
	r.hold(2.4)
	r.fade(st.titleA, 0, 0.6)

	// Layout and per-screen wallpapers.
	r.say("按 GNOME 中的实际位置、方向和缩放排列显示器")
	r.hold(1.6)
	r.shown = true
	r.say("把图片拖到屏幕上，每块屏幕单独设置")
	r.drop(w["晨曦.png"], "DP-1")
	r.drop(w["远山.png"], "DP-2")

	r.say("三种适配方式，预览即所见")
	r.click("完整显示")
	r.hold(0.5)
	r.click("拉伸铺满")
	r.hold(0.5)
	r.click("填满裁剪")
	r.hold(0.3)

	// Panorama.
	r.say("跨屏幕：一张全景图横跨多块屏幕")
	r.click("跨屏幕")
	r.click("全选")
	r.drop(w["金色山脉.png"], "DP-2")
	r.hold(0.6)
	r.click("完成")
	r.hold(0.8)

	// Light and dark.
	r.say("浅色、深色各设一套，随 GNOME 外观自动切换")
	r.click("浅色")
	r.hold(0.9)
	r.click("深色")
	r.hold(0.9)

	// Profiles.
	r.say("保存为方案，随时切换")
	r.click("默认方案")
	r.moveTo(r.center("星河"), 0.4)
	r.hold(0.2)
	r.click("夜航")
	r.hold(1.0)

	// Apply: shown, not run, so recording never touches the desktop.
	r.say("应用后即可退出，壁纸由 GNOME 管理")
	r.moveTo(r.center("应用深色壁纸"), 0.6)
	r.hold(0.1)
	r.rings = append(r.rings, ring{at: r.pointer})
	e.canRestore.Set(true)
	e.message.Set("浅色和深色壁纸已应用，将随 GNOME 外观切换")
	r.hold(1.3)

	st.desktop = desktopShots(t, screens, layerOf(e.drafts[lightMode]), layerOf(e.drafts[darkMode]))
	r.shown = false
	r.fade(st.desktopA, 1, 0.6)
	r.hold(1.2)
	r.say("GNOME 切到深色外观时，壁纸同步切换")
	r.hold(0.4)
	r.fade(st.darkA, 1, 1.2)
	r.hold(1.4)
	r.fade(st.darkA, 0, 1.0)
	r.hold(0.6)

	// End card.
	st.ending.Set(true)
	r.fade(st.captionA, 0, 0.25)
	st.caption.Set("")
	r.fade(st.titleA, 1, 0.6)
	r.hold(2.6)

	if err = stdin.Close(); err != nil {
		t.Fatal(err)
	}
	if err = cmd.Wait(); err != nil {
		t.Fatal(err)
	}
}

func TestMedia(t *testing.T) {
	out := os.Getenv("PERPANE_MEDIA")
	if out == "" {
		out = "docs"
	}
	w := paintWallpapers(t, t.TempDir())
	if dir := os.Getenv("PERPANE_WALLPAPERS"); dir != "" {
		for name, path := range w {
			data, _ := os.ReadFile(path)
			os.WriteFile(filepath.Join(dir, name), data, 0644)
		}
	}
	screenshots(t, w, out)
	if os.Getenv("PERPANE_NO_VIDEO") == "" {
		video(t, w, out)
	}
}
