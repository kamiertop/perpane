package main

import (
	"encoding/xml"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/godbus/dbus/v5"
)

// Capture the desktop once, before the first edit. Original may predate this
// version, so prefer it to a desktop already composed by Perpane.
func (m *Manager) captureInitial() error {
	if m.settings.Initial != nil {
		return nil
	}
	original := m.settings.Original
	if original == nil {
		b, err := readBackground()
		if err != nil {
			return err
		}
		original = &b
	}
	if err := os.MkdirAll(m.dir, 0700); err != nil {
		return err
	}
	m.settings.Initial = original
	for i := range modeNames {
		library := *m.settings.Libraries.forMode(appearance(i))
		if old, ok := library[defaultProfile]; ok {
			name := "旧默认方案"
			for n := 2; ; n++ {
				if _, exists := library[name]; !exists {
					break
				}
				name = fmt.Sprintf("旧默认方案 %d", n)
			}
			library[name] = old
			delete(library, defaultProfile)
		}
	}
	return m.save()
}

func variantText(raw string) string {
	v, err := dbus.ParseVariant(raw, dbus.SignatureOf(""))
	if err != nil {
		return ""
	}
	text, _ := v.Value().(string)
	return text
}

func systemImage(raw string, mode appearance) string {
	u, err := url.Parse(variantText(raw))
	if err != nil || u.Scheme != "file" || (u.Host != "" && u.Host != "localhost") || !filepath.IsAbs(u.Path) {
		return ""
	}
	path := u.Path
	if !strings.EqualFold(filepath.Ext(path), ".xml") {
		return path
	}
	// GNOME slideshows can contain different static images for day and night.
	f, err := os.Open(path)
	if err != nil {
		return path
	}
	defer f.Close()
	var slideshow struct {
		Files []string `xml:"static>file"`
	}
	if xml.NewDecoder(io.LimitReader(f, 1<<20)).Decode(&slideshow) != nil || len(slideshow.Files) == 0 {
		return path
	}
	file := slideshow.Files[0]
	if mode == darkMode {
		file = slideshow.Files[len(slideshow.Files)-1]
	}
	file = strings.TrimSpace(file)
	if file == "" {
		return path
	}
	if !filepath.IsAbs(file) {
		file = filepath.Join(filepath.Dir(path), file)
	}
	return file
}

func (b Background) layer(mode appearance, screens []Screen) Layer {
	raw := b.Light
	if mode == darkMode {
		raw = b.Dark
	}
	l := Layer{Choices: map[string]Choice{}}
	path := systemImage(raw, mode)
	options := variantText(b.Options)
	if path == "" || options == "none" {
		return l
	}
	fit := "cover"
	switch options {
	case "scaled", "centered":
		fit = "contain"
	case "stretched":
		fit = "fill"
	}
	var ids []string
	for _, s := range screens {
		l.Choices[s.ID] = Choice{path, fit}
		ids = append(ids, s.ID)
	}
	if options == "spanned" && len(ids) > 1 {
		l.Groups = [][]string{ids}
	}
	return l
}
