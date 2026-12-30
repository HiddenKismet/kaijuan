package doc

type History struct {
	items []string
	i     int
}

func (h *History) Current() string {
	if h.i < 0 || h.i >= len(h.items) {
		return ""
	}
	return h.items[h.i]
}

func (h *History) Push(path string) {
	if path == "" {
		return
	}
	if h.Current() == path {
		return
	}
	if h.i < len(h.items)-1 {
		h.items = h.items[:h.i+1]
	}
	h.items = append(h.items, path)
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
