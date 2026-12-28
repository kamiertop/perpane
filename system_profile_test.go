package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestFirstLaunchDefault(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	cmd := filepath.Join(dir, "gsettings")
	if err := os.WriteFile(cmd, []byte(`#!/bin/sh
case "$3" in
 picture-uri) echo "'file:///tmp/day%20one.png'" ;;
 picture-uri-dark) echo "'file:///tmp/night.png'" ;;
 picture-options) echo "'spanned'" ;;
 *) exit 1 ;;
esac
`), 0700); err != nil {
		t.Fatal(err)
	}
	m := Manager{dir: filepath.Join(dir, "perpane")}
	if err := m.captureInitial(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(m.dir, "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	next := Manager{dir: m.dir}
	if err = json.Unmarshal(data, &next.settings); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", t.TempDir())
	if err = next.captureInitial(); err != nil {
		t.Fatal(err)
	}
	for mode, want := range map[appearance]string{sharedMode: "/tmp/day one.png", lightMode: "/tmp/day one.png", darkMode: "/tmp/night.png"} {
		l := next.settings.Initial.layer(mode, threeScreens())
		if l.Choices["A"].Path != want || len(l.Groups) != 1 || len(l.Groups[0]) != 3 {
			t.Fatal(mode, l)
		}
	}
	if _, err = next.editProfile(lightMode, defaultProfile, &Layer{}); err == nil {
		t.Fatal("overwrote initial wallpaper")
	}
}
func TestUpgradeDefault(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	m := Manager{dir: t.TempDir()}
	m.settings.Original = &Background{uri("/tmp/旧图.png"), "''", "'scaled'"}
	m.settings.Libraries.Light = map[string]Layer{defaultProfile: {Choices: map[string]Choice{"A": {"saved", "fill"}}}}
	if err := m.captureInitial(); err != nil {
		t.Fatal(err)
	}
	day := m.settings.Initial.layer(lightMode, threeScreens())
	if day.Choices["A"] != (Choice{"/tmp/旧图.png", "contain"}) || len(day.Groups) > 0 || len(m.settings.Initial.layer(darkMode, threeScreens()).Choices) != 0 {
		t.Fatal(day)
	}
	if m.settings.Libraries.Light["旧默认方案"].Choices["A"].Path != "saved" {
		t.Fatal("lost profile")
	}
}

func TestFedoraWallpaperPreview(t *testing.T) {
	const xmlPath = "/usr/share/backgrounds/f45/default/f45.xml"
	if _, err := os.Stat(xmlPath); err != nil {
		t.Skip("Fedora example unavailable")
	}
	if _, err := exec.LookPath("magick"); err != nil {
		t.Skip("ImageMagick unavailable")
	}
	day, night := systemImage(uri(xmlPath), lightMode), systemImage(uri(xmlPath), darkMode)
	if day == night {
		t.Fatal(day, night)
	}
	if _, err := thumbnail(day); err != nil {
		t.Fatal(err)
	}
}
