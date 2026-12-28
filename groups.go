package main

import (
	"image"
	"maps"
	"slices"

	"github.com/egoist/mygo/ui"
)

func screenRect(s Screen) image.Rectangle { return image.Rect(s.X, s.Y, s.X+s.W, s.Y+s.H) }

func layerOf(ps []*panel) Layer {
	l := Layer{Choices: map[string]Choice{}}
	groups := map[*ui.Signal[Photo]][]string{}
	for _, p := range ps {
		l.Choices[p.ID] = p.choice()
		groups[p.photo] = append(groups[p.photo], p.ID)
	}
	for _, p := range ps {
		if ids := groups[p.photo]; len(ids) > 1 {
			l.Groups = append(l.Groups, ids)
			delete(groups, p.photo)
		}
	}
	return l
}

// Rebuild panels so reactive controls bind to the new shared photo and fit.
func regroup(ps []*panel, ids []string, source *panel) []*panel {
	members := map[string]bool{}
	for _, id := range ids {
		members[id] = true
	}
	out := make([]*panel, len(ps))
	var shared *panel
	for i, p := range ps {
		q := *p
		if members[p.ID] {
			src := source
			if src == nil {
				src = p
			}
			if shared == nil || source == nil {
				q.photo = ui.NewSignal(src.photo.Peek())
				q.fit = ui.NewSignal(src.fit.Peek())
				shared = &q
			} else {
				q.photo = shared.photo
				q.fit = shared.fit
			}
		}
		out[i] = &q
	}
	return out
}

func restoreGroups(ps []*panel, groups [][]string) []*panel {
	for _, ids := range groups {
		for _, p := range ps {
			if slices.Contains(ids, p.ID) {
				ps = regroup(ps, ids, p)
				break
			}
		}
	}
	return ps
}

func groupBounds(ps []*panel, p *panel) image.Rectangle {
	var r image.Rectangle
	for _, q := range ps {
		if q.photo == p.photo {
			r = r.Union(screenRect(q.Screen))
		}
	}
	return r
}

// Preview and commit use the same projection. The original panels stay intact
// until the user confirms, including groups that lose only some members.
func spanPreview(ps []*panel, source *panel, marks map[string]bool) []*panel {
	var selected []string
	for _, p := range ps {
		if marks[p.ID] {
			selected = append(selected, p.ID)
		}
	}
	return regroup(ps, selected, source)
}

// Detach only on edit. Selecting a screen or cancelling the picker keeps the group.
func (e *editor) editTarget(p *panel) *panel {
	if p == e.span {
		return p
	}
	ps := e.panels.Peek()
	e.selected.Set(p)
	if groupBounds(ps, p) != screenRect(p.Screen) {
		e.show(regroup(ps, []string{p.ID}, nil))
	}
	return e.selected.Peek()
}

func (e *editor) startSpan() {
	e.span = &panel{photo: ui.NewSignal(Photo{}), fit: ui.NewSignal(0)}
	e.marks.Set(map[string]bool{})
	e.message.Set("")
}

func (e *editor) finishSpan() {
	marks := e.marks.Peek()
	if len(marks) < 2 || e.span.photo.Peek().Preview == nil {
		return
	}
	ps := spanPreview(e.panels.Peek(), e.span, marks)
	e.show(ps)
	if !marks[e.selected.Peek().ID] {
		for _, p := range ps {
			if marks[p.ID] {
				e.selected.Set(p)
				break
			}
		}
	}
	e.message.Set("跨屏预览已更新，应用后生效")
}

func (e *editor) spanAll(all bool) {
	marks := map[string]bool{}
	if all {
		for _, p := range e.panels.Peek() {
			marks[p.ID] = true
		}
	}
	e.message.Set("")
	e.marks.Set(marks)
}

func (e *editor) mark(p *panel) {
	marks := maps.Clone(e.marks.Peek())
	if marks[p.ID] {
		delete(marks, p.ID)
	} else {
		marks[p.ID] = true
	}
	e.message.Set("")
	e.marks.Set(marks)
}

func (e *editor) cancelSpan() {
	e.marks.Set(nil)
	e.message.Set("")
}
