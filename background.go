package main

import (
	"context"
	"fmt"
	"net/url"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Keep GNOME's serialized GVariant strings, including quoting.
type Background struct{ Light, Dark, Options string }

func uri(path string) string {
	return "'" + strings.ReplaceAll((&url.URL{Scheme: "file", Path: path}).String(), "'", "%27") + "'"
}
func (b Background) references(path string) bool {
	value := strings.Trim(uri(path), "'")
	return strings.Trim(b.Light, "'\"") == value || strings.Trim(b.Dark, "'\"") == value
}

func readBackground() (Background, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	var b Background
	for key, target := range map[string]*string{"picture-uri": &b.Light, "picture-uri-dark": &b.Dark, "picture-options": &b.Options} {
		data, err := exec.CommandContext(ctx, "gsettings", "get", "org.gnome.desktop.background", key).Output()
		if err != nil {
			return b, fmt.Errorf("无法备份 %s：%w", key, err)
		}
		*target = strings.TrimSpace(string(data))
	}
	return b, nil
}

func writeBackground(b Background) error {
	for _, value := range []string{b.Light, b.Dark, b.Options} {
		if value == "" || strings.ContainsAny(value, "\r\n") {
			return fmt.Errorf("壁纸配置无效")
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "dconf", "load", "/org/gnome/desktop/background/")
	cmd.Stdin = strings.NewReader(fmt.Sprintf("[/]\npicture-uri=%s\npicture-uri-dark=%s\npicture-options=%s\n", b.Light, b.Dark, b.Options))
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("GNOME 壁纸设置失败（%w）%s", err, out)
	}
	return nil
}

func (m *Manager) restore() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	original := m.settings.Original
	if original == nil {
		return fmt.Errorf("暂无恢复记录")
	}
	if err := writeBackground(*original); err != nil {
		return err
	}
	last, lastDark := m.settings.Last, m.settings.LastDark
	m.settings.Original, m.settings.Last, m.settings.LastDark = nil, "", ""
	if err := m.save(); err != nil {
		m.settings.Original, m.settings.Last, m.settings.LastDark = original, last, lastDark
		return fmt.Errorf("已恢复，但保存配置失败：%w", err)
	}
	// GNOME shows the original again; keep anything it still points to.
	var keep []string
	for _, name := range []string{last, lastDark} {
		if path := filepath.Join(m.dir, name); original.references(path) {
			keep = append(keep, path)
		}
	}
	m.removeRendered([]string{last, lastDark}, keep...)
	return nil
}
