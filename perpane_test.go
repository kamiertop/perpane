package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/godbus/dbus/v5"
)

type fakeMutter struct {
	dbus.BusObject
	reply *dbus.Call
}

func (f fakeMutter) CallWithContext(_ context.Context, method string, _ dbus.Flags, _ ...any) *dbus.Call {
	if method != displayConfig+".GetCurrentState" {
		panic(method)
	}
	return f.reply
}

func monitor(id string, w, h int32) physical {
	return physical{Spec: spec{Connector: id}, Modes: []mode{{W: 800, H: 600}, {W: w, H: h, Properties: props{"is-current": dbus.MakeVariant(true)}}}}
}

func TestDisplayConfig(t *testing.T) {
	a, b := monitor("DP-2", 2560, 1440), monitor("DP-1", 1920, 1080)
	groups := []logical{{X: 0, Y: 200, Scale: 1.25, Primary: true, Outputs: []spec{a.Spec}}, {X: -1080, Scale: 1, Transform: 3, Outputs: []spec{b.Spec}}}
	body := []any{uint32(1), []physical{a, b}, groups, props{"layout-mode": dbus.MakeVariant(uint32(1))}}
	sig := dbus.SignatureOf(body...)
	if sig.String() != "ua((ssss)a(siiddada{sv})a{sv})a(iiduba(ssss)a{sv})a{sv}" {
		t.Fatal(sig)
	}
	msg := dbus.Message{Type: dbus.TypeMethodReply, Body: body, Headers: map[dbus.HeaderField]dbus.Variant{dbus.FieldReplySerial: dbus.MakeVariant(uint32(1)), dbus.FieldSignature: dbus.MakeVariant(sig)}}
	var buf bytes.Buffer
	if e := msg.EncodeTo(&buf, binary.LittleEndian); e != nil {
		t.Fatal(e)
	}
	decoded, e := dbus.DecodeMessage(&buf)
	if e != nil {
		t.Fatal(e)
	}
	s, e := readLayout(fakeMutter{reply: &dbus.Call{Body: decoded.Body}})
	if e != nil {
		t.Fatal(e)
	}
	if len(s) != 2 || s[0].ID != "DP-1" || s[0].X != 0 || s[0].W != 1080 || s[0].H != 1920 || s[1].W != 2048 || s[1].H != 1152 || s[1].X != 1080 || s[1].Y != 200 || !s[1].Primary {
		t.Fatal(s)
	}
}

func TestMirror(t *testing.T) {
	a, b := monitor("B", 1920, 1080), monitor("A", 1920, 1080)
	s, e := layout([]physical{a, b}, []logical{{Scale: 2, Transform: 5, Outputs: []spec{a.Spec, b.Spec}}}, true)
	if e != nil || len(s) != 1 || s[0].ID != "A+B" || s[0].W != 1080 {
		t.Fatal(s, e)
	}
	if _, e = layout(nil, []logical{{Scale: 1, Outputs: []spec{a.Spec}}}, false); e == nil {
		t.Fatal("missing mode accepted")
	}
}

func solid(t *testing.T, c color.RGBA) string {
	f, e := os.CreateTemp(t.TempDir(), "*.png")
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	img := image.NewRGBA(image.Rect(0, 0, 4, 2))
	for y := range 2 {
		for x := range 4 {
			img.SetRGBA(x, y, c)
		}
	}
	if e = png.Encode(f, img); e != nil {
		t.Fatal(e)
	}
	return f.Name()
}

func TestComposition(t *testing.T) {
	red, blue, black := color.RGBA{255, 0, 0, 255}, color.RGBA{0, 0, 255, 255}, color.RGBA{0, 0, 0, 255}
	screens := []Screen{{ID: "L", W: 4, H: 8, PixelW: 8, PixelH: 16}, {ID: "R", X: 4, Y: 2, W: 8, H: 4}}
	choices := map[string]Choice{"L": {solid(t, red), "cover"}, "R": {solid(t, blue), "fill"}}
	img, e := compose(screens, choices)
	if e != nil {
		t.Fatal(e)
	}
	if img.Bounds() != image.Rect(0, 0, 24, 16) || img.RGBAAt(7, 5) != red || img.RGBAAt(8, 5) != blue || img.RGBAAt(8, 3) != black {
		t.Fatal("incorrect screen boundary")
	}
	choices["L"] = Choice{choices["L"].Path, "contain"}
	img, e = compose(screens, choices)
	if e != nil || img.RGBAAt(0, 5) != black || img.RGBAAt(0, 6) != red {
		t.Fatal("letterboxing", e)
	}
	if p := photo(choices["L"].Path); p.Preview == nil {
		t.Fatal(p.Error)
	}
	delete(choices, "R")
	if _, e = compose(screens, choices); e == nil {
		t.Fatal("missing image accepted")
	}
}

func TestBackgroundCommand(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	t.Setenv("OUT", filepath.Join(dir, "input"))
	if e := os.WriteFile(filepath.Join(dir, "dconf"), []byte("#!/bin/sh\n[ \"$*\" = 'load /org/gnome/desktop/background/' ] || exit 1\n/usr/bin/cat > \"$OUT\"\n"), 0700); e != nil {
		t.Fatal(e)
	}
	if e := writeBackground(Background{uri("/tmp/a b.png"), uri("/tmp/a b.png"), "'spanned'"}); e != nil {
		t.Fatal(e)
	}
	got, e := os.ReadFile(os.Getenv("OUT"))
	if e != nil || strings.Count(string(got), "'file:///tmp/a%20b.png'") != 2 || !strings.Contains(string(got), "picture-options='spanned'") {
		t.Fatal(string(got), e)
	}
}

func TestCenteredFit(t *testing.T) {
	bounds := image.Rect(10, 20, 110, 80)
	for _, tc := range []struct{ aspect, want image.Rectangle }{
		{image.Rect(0, 0, 1, 2), image.Rect(45, 20, 75, 80)},
		{image.Rect(0, 0, 2, 1), image.Rect(10, 25, 110, 75)},
		{image.Rect(0, 0, 5, 3), bounds},
	} {
		if got := centeredFit(bounds, tc.aspect); got != tc.want {
			t.Errorf("fit %v in %v: got %v, want %v", tc.aspect, bounds, got, tc.want)
		}
	}
}
