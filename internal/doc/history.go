package doc

import "strings"

type histEntry struct {
	path string
	y    float32
}

type History struct {
	items []histEntry
	i     int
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
	if h.i < len(h.items)-1 {
		h.items = h.items[:h.i+1]
	}
	h.items = append(h.items, histEntry{path: path})
	h.i = len(h.items) - 1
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
