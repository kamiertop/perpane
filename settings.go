package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
)

// Embedded fields preserve the original top-level Choices and Last JSON keys.
type Layer struct {
	Choices map[string]Choice
	Groups  [][]string
}
type Plan struct {
	Layer
	Dark *Layer
}
type Settings struct {
	Plan
	Last, LastDark string
	Profiles       map[string]Plan `json:"Profiles,omitempty"` // Legacy combined profiles
	Libraries      profileLibraries
	Original       *Background
	Initial        *Background
}

type profileLibraries struct {
	Shared, Light, Dark map[string]Layer
}

func (l *profileLibraries) forMode(mode appearance) *map[string]Layer {
	switch mode {
	case lightMode:
		return &l.Light
	case darkMode:
		return &l.Dark
	default:
		return &l.Shared
	}
}

func (s *Settings) migrateProfiles() {
	for name, plan := range s.Profiles {
		add := func(mode appearance, layer Layer) {
			library := s.Libraries.forMode(mode)
			if *library == nil {
				*library = make(map[string]Layer)
			}
			if _, ok := (*library)[name]; !ok {
				(*library)[name] = layer
			}
		}
		if plan.Dark == nil {
			add(sharedMode, plan.Layer)
		} else {
			add(lightMode, plan.Layer)
			add(darkMode, *plan.Dark)
		}
	}
	s.Profiles = nil
}

func (m *Manager) loadProfile(mode appearance, name string) (State, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if name == defaultProfile && m.settings.Initial != nil {
		return makeState(m.screens, Plan{Layer: m.settings.Initial.layer(mode, m.screens)}), nil
	}
	layer, ok := (*m.settings.Libraries.forMode(mode))[name]
	if !ok {
		return State{}, fmt.Errorf("找不到方案「%s」", name)
	}
	return makeState(m.screens, Plan{Layer: layer}), nil
}

func (m *Manager) editProfile(mode appearance, name string, layer *Layer) ([]string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := os.MkdirAll(m.dir, 0700); err != nil {
		return nil, err
	}
	if name == defaultProfile {
		return nil, fmt.Errorf("默认方案只读，请另存为新方案")
	}
	library := m.settings.Libraries.forMode(mode)
	old := *library
	next := maps.Clone(old)
	if next == nil {
		next = map[string]Layer{}
	}
	if layer == nil {
		delete(next, name)
	} else {
		next[name] = *layer
	}
	*library = next
	if err := m.save(); err != nil {
		*library = old
		return nil, err
	}
	return slices.Sorted(maps.Keys(next)), nil
}

func retainDisconnected(old, next Layer) Layer {
	merged := maps.Clone(old.Choices)
	if merged == nil {
		merged = map[string]Choice{}
	}
	maps.Copy(merged, next.Choices)
	for _, group := range old.Groups {
		var offline []string
		for _, id := range group {
			if _, ok := next.Choices[id]; !ok {
				offline = append(offline, id)
			}
		}
		if len(offline) > 1 {
			next.Groups = append(next.Groups, offline)
		}
	}
	next.Choices = merged
	return next
}

func (m *Manager) save() error {
	data, e := json.MarshalIndent(m.settings, "", "  ")
	if e != nil {
		return e
	}
	f, e := os.CreateTemp(m.dir, "settings-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(data)
	closeErr := f.Close()
	if e != nil {
		return e
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), filepath.Join(m.dir, "settings.json"))
}
