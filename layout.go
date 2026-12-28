package main

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/godbus/dbus/v5"
)

const displayConfig = "org.gnome.Mutter.DisplayConfig"
const objectPath = "/org/gnome/Mutter/DisplayConfig"

// Field order follows Mutter's GetCurrentState D-Bus tuples.
type props = map[string]dbus.Variant
type spec struct{ Connector, Vendor, Product, Serial string }

type mode struct {
	ID              string
	W, H            int32
	Rate, Preferred float64
	Scales          []float64
	Properties      props
}

type physical struct {
	Spec       spec
	Modes      []mode
	Properties props
}

type logical struct {
	X, Y       int32
	Scale      float64
	Transform  uint32
	Primary    bool
	Outputs    []spec
	Properties props
}

type Screen struct {
	ID, Name       string
	X, Y, W, H     int
	PixelW, PixelH int
	Scale          float64
	Primary        bool
}

func detect() ([]Screen, error) {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return nil, fmt.Errorf("无法连接 GNOME 会话，请在桌面下启动应用（%w）", err)
	}
	defer conn.Close()
	return readLayout(conn.Object(displayConfig, objectPath))
}

func readLayout(obj dbus.BusObject) ([]Screen, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var serial uint32
	var monitors []physical
	var groups []logical
	var properties props
	err := obj.CallWithContext(ctx, displayConfig+".GetCurrentState", 0).Store(&serial, &monitors, &groups, &properties)
	if err != nil {
		return nil, fmt.Errorf("读取 GNOME 显示器失败（%w）", err)
	}
	return layout(monitors, groups, properties["layout-mode"].Value() == uint32(2))
}

func layout(monitors []physical, groups []logical, physicalUnits bool) ([]Screen, error) {
	active := map[string]mode{}
	for _, m := range monitors {
		for _, v := range m.Modes {
			if v.Properties["is-current"].Value() == true {
				active[m.Spec.Connector] = v
			}
		}
	}
	var screens []Screen
	for _, g := range groups {
		if len(g.Outputs) == 0 || g.Scale <= 0 {
			return nil, fmt.Errorf("显示器配置无效")
		}
		var names []string
		for _, o := range g.Outputs {
			names = append(names, o.Connector)
		}
		sort.Strings(names)
		m := active[names[0]]
		w, h := int(m.W), int(m.H)
		if g.Transform%2 == 1 {
			w, h = h, w
		}
		scale := g.Scale
		if physicalUnits {
			scale = 1
		}
		s := Screen{
			ID: strings.Join(names, "+"), Name: strings.Join(names, " / "),
			X: int(g.X), Y: int(g.Y),
			W:      int(math.Round(float64(w) / scale)),
			H:      int(math.Round(float64(h) / scale)),
			PixelW: w, PixelH: h,
			Scale: scale, Primary: g.Primary,
		}
		if s.W <= 0 || s.H <= 0 {
			return nil, fmt.Errorf("无法确定 %s 的当前分辨率", s.Name)
		}
		screens = append(screens, s)
	}
	if len(screens) == 0 {
		return nil, fmt.Errorf("未检测到启用的显示器")
	}
	sort.Slice(screens, func(i, j int) bool { a, b := screens[i], screens[j]; return a.X < b.X || a.X == b.X && a.Y < b.Y })
	x, y := screens[0].X, screens[0].Y
	for _, s := range screens {
		y = min(y, s.Y)
	}
	for i := range screens {
		screens[i].X -= x
		screens[i].Y -= y
	}
	return screens, nil
}
