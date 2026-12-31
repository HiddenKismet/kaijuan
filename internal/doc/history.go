package doc

import "strings"

// Place is a reading position: the section heading at the top of the
// view, and how far the view sits below that heading.
type Place struct {
	Anchor string
	Offset float32
}

type histEntry struct {
	path  string
	y     float32
	place Place
}

type History struct {
	items []histEntry
	i     int
}

// Clone returns a copy with its own backing store, so a later Push on
// either history cannot rewrite the other.
func (h History) Clone() History {
	return History{items: append([]histEntry(nil), h.items...), i: h.i}
}

// Snapshot returns the path, index and scroll of each history entry.
func (h History) Snapshot() (paths []string, index int, scrolls []float32) {
	paths = make([]string, len(h.items))
	scrolls = make([]float32, len(h.items))
	for i, it := range h.items {
		paths[i] = it.path
		scrolls[i] = it.y
	}
	return paths, h.i, scrolls
}

// Load replaces h with the entries Snapshot wrote. An empty path list
// clears h. An index outside the list lands on the last entry.
func (h *History) Load(paths []string, index int, scrolls []float32) {
	h.items = h.items[:0]
	h.i = 0
	for i, p := range paths {
		if p == "" {
			continue
		}
		y := float32(0)
		if i < len(scrolls) {
			y = scrolls[i]
		}
		h.items = append(h.items, histEntry{path: p, y: y})
	}
	if len(h.items) == 0 {
		return
	}
	if index < 0 {
		index = 0
	}
	if index >= len(h.items) {
		index = len(h.items) - 1
	}
	h.i = index
}

func (h *History) Current() string {
	if h.i < 0 || h.i >= len(h.items) {
		return ""
	}
	return h.items[h.i].path
}

func (h *History) Scroll() float32 {
	if h.i < 0 || h.i >= len(h.items) {
		return 0
	}
	return h.items[h.i].y
}

func (h *History) SetScroll(y float32) {
	if h.i < 0 || h.i >= len(h.items) {
		return
	}
	h.items[h.i].y = y
}

func (h *History) Place() Place {
	if h.i < 0 || h.i >= len(h.items) {
		return Place{}
	}
	return h.items[h.i].place
}

func (h *History) SetPlace(p Place) {
	if h.i < 0 || h.i >= len(h.items) {
		return
	}
	h.items[h.i].place = p
}

// ReplacePath rewrites every history entry that names old so a renamed
// open file keeps the same back and forward trail.
func (h *History) ReplacePath(old, next string) {
	if old == "" || next == "" {
		return
	}
	for i := range h.items {
		if strings.EqualFold(h.items[i].path, old) {
			h.items[i].path = next
		}
	}
}

func (h *History) MapPaths(fn func(string) string) {
	if fn == nil {
		return
	}
	for i := range h.items {
		h.items[i].path = fn(h.items[i].path)
	}
}

func (h *History) Push(path string) {
	if path == "" {
		return
	}
	if strings.EqualFold(h.Current(), path) {
		return
	}
	h.push(histEntry{path: path})
}

// PushAt records a visit to path at place. A second visit to the same
// path is kept when the place changed, so an in-document jump can go
// back to the prior place.
func (h *History) PushAt(path string, p Place) {
	if path == "" {
		return
	}
	if strings.EqualFold(h.Current(), path) && samePlace(h.Place(), p) {
		return
	}
	cur := h.Scroll()
	if !strings.EqualFold(h.Current(), path) {
		cur = 0
	}
	h.push(histEntry{path: path, y: cur, place: p})
}

func (h *History) push(e histEntry) {
	if h.i < len(h.items)-1 {
		h.items = h.items[:h.i+1]
	}
	h.items = append(h.items, e)
	h.i = len(h.items) - 1
}

func samePlace(a, b Place) bool {
	if !strings.EqualFold(a.Anchor, b.Anchor) {
		return false
	}
	d := a.Offset - b.Offset
	if d < 0 {
		d = -d
	}
	return d < 2
}

func (h *History) CanBack() bool { return h.i > 0 }

func (h *History) CanForward() bool { return h.i >= 0 && h.i < len(h.items)-1 }

func (h *History) Back() string {
	if !h.CanBack() {
		return h.Current()
	}
	h.i--
	return h.Current()
}

func (h *History) Forward() string {
	if !h.CanForward() {
		return h.Current()
	}
	h.i++
	return h.Current()
}
