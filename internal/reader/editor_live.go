package reader

import (
	"sort"
	"strings"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown/parser"

	"mdreader/internal/theme"
)

type liveImageEntry struct {
	loading bool
	loaded  bool
	failed  bool
	src     ui.ImageSource
	waiters []func(ui.ImageSource, bool)
}

type liveImageCache struct {
	mu      sync.Mutex
	entries map[string]*liveImageEntry
}

func newLiveImageCache() *liveImageCache {
	return &liveImageCache{entries: map[string]*liveImageEntry{}}
}

func (c *liveImageCache) load(dest, dir string, fetch func(string, string) (ui.ImageSource, error), done func(ui.ImageSource, bool)) (started bool) {
	key := dir + "\x00" + dest
	c.mu.Lock()
	e := c.entries[key]
	if e == nil {
		e = &liveImageEntry{}
		c.entries[key] = e
	}
	if e.loaded {
		src, failed := e.src, e.failed
		c.mu.Unlock()
		if done != nil {
			done(src, failed)
		}
		return false
	}
	if done != nil {
		e.waiters = append(e.waiters, done)
	}
	if e.loading {
		c.mu.Unlock()
		return false
	}
	e.loading = true
	c.mu.Unlock()

	go func() {
		got, err := fetch(dest, dir)
		failed := err != nil || got == nil
		c.mu.Lock()
		e.loading = false
		e.loaded = true
		e.failed = failed
		e.src = got
		waiters := e.waiters
		e.waiters = nil
		c.mu.Unlock()
		for _, fn := range waiters {
			fn(got, failed)
		}
	}()
	return true
}

func (r *Reader) toggleTaskAt(start, end int, checked bool) {
	if r.edit == nil || r.edit.st == nil || r.edit.st.Buffer == nil {
		return
	}
	buf := r.edit.st.Buffer
	src := buf.String()
	if start < 0 || end > len(src) || start >= end {
		return
	}
	seg := src[start:end]
	idx := strings.IndexByte(seg, '[')
	if idx < 0 || idx+2 >= len(seg) || seg[idx+2] != ']' {
		return
	}
	next := "x"
	if checked {
		next = " "
	}
	buf.Edit(editor.Edit{
		Start: start + idx + 1,
		End:   start + idx + 2,
		Text:  next,
	})
	if r.edit.live != nil {
		r.edit.live.ready = false
	}
	r.bumpEdit()
}

func (r *Reader) liveImageBlock(dest, alt, dir string, line int, jumpLine func(int)) {
	if r.edit.liveImgs == nil {
		r.edit.liveImgs = newLiveImageCache()
	}
	c := ui.Current()
	shown := ui.NewSignal[ui.ImageSource](nil)
	failed := ui.NewSignal(false)
	r.edit.liveImgs.load(dest, dir, r.images.Load, func(got ui.ImageSource, isFailed bool) {
		c.Post(func() {
			if isFailed || got == nil {
				failed.Set(true)
				return
			}
			shown.Set(got)
			r.repaintLive()
		})
	})
	box := ui.Column().
		Style(s.Width(s.Fill), s.Padding(8, 0), s.Align(s.Center), s.Cursor(s.CursorPointer)).
		OnClick(func() {
			if jumpLine != nil {
				jumpLine(line)
			}
		})
	box.Children(func() {
		ui.Show(func() bool { return shown.Get() != nil }, func() {
			img := ui.Image(func() ui.ImageSource { return shown.Get() }).Fit(ui.Contain)
			img.Style(s.MaxWidth(s.Percent(100)), s.Radius(6))
			if alt != "" {
				img.Label(alt)
			}
		}, func() {
			label := alt
			if label == "" {
				label = dest
			}
			if failed.Get() {
				label = "无法加载图片：" + label
			}
			ui.Text(label).Style(s.FontSize(theme.SizeCaption), s.TextColor(s.Palette.TextMuted))
		})
	})
}

type lineIndex struct {
	starts []int
	total  int
}

func newLineIndex(src string) lineIndex {
	starts := []int{0}
	for i := 0; i < len(src); i++ {
		if src[i] == '\n' {
			starts = append(starts, i+1)
		}
	}
	return lineIndex{starts: starts, total: len(src)}
}

func (li lineIndex) lineOf(off int) int {
	if off <= 0 {
		return 0
	}
	if off >= li.total {
		return len(li.starts) - 1
	}
	idx := sort.SearchInts(li.starts, off+1) - 1
	if idx < 0 {
		return 0
	}
	return idx
}

func (li lineIndex) lineStart(line int) int {
	if line <= 0 {
		return 0
	}
	if line >= len(li.starts) {
		return li.total
	}
	return li.starts[line]
}

func (li lineIndex) lineEnd(src string, line int) int {
	if line < 0 {
		return 0
	}
	if line+1 < len(li.starts) {
		end := li.starts[line+1] - 1
		if end > 0 && end <= len(src) && src[end-1] == '\r' {
			return end - 1
		}
		return end
	}
	end := len(src)
	if end > 0 && src[end-1] == '\r' {
		return end - 1
	}
	return end
}

func standaloneImage(ins []parser.Inline) (parser.Inline, bool) {
	found := false
	var img parser.Inline
	for k := 0; k < len(ins); k++ {
		in := ins[k]
		if in.Kind == parser.Image {
			if found {
				return parser.Inline{}, false
			}
			img = in
			found = true
			if in.Next > k+1 {
				k = in.Next - 1
			}
			continue
		}
		if in.Kind == parser.Text && strings.TrimSpace(in.Text) == "" {
			continue
		}
		return parser.Inline{}, false
	}
	return img, found
}

func matchBulletPrefix(s string) int {
	if len(s) < 2 {
		return 0
	}
	if s[0] != '-' && s[0] != '*' && s[0] != '+' {
		return 0
	}
	if s[1] != ' ' && s[1] != '\t' {
		return 0
	}
	return 2
}

func matchTaskPrefix(s string) int {
	j := 0
	if len(s) >= 2 && (s[0] == '-' || s[0] == '*' || s[0] == '+') && (s[1] == ' ' || s[1] == '\t') {
		j = 2
	} else {
		// Ordered list prefix like "1. "
		for j < len(s) && s[j] >= '0' && s[j] <= '9' {
			j++
		}
		if j == 0 || j+1 >= len(s) || (s[j] != '.' && s[j] != ')') || (s[j+1] != ' ' && s[j+1] != '\t') {
			return 0
		}
		j += 2
	}
	for j < len(s) && (s[j] == ' ' || s[j] == '\t') {
		j++
	}
	if j+3 > len(s) || s[j] != '[' || s[j+2] != ']' {
		return 0
	}
	if s[j+1] != ' ' && s[j+1] != 'x' && s[j+1] != 'X' {
		return 0
	}
	end := j + 3
	if end < len(s) && (s[end] == ' ' || s[end] == '\t') {
		end++
	}
	return end
}

func findLinkLabelEnd(seg string) int {
	depth := 0
	for i := 0; i < len(seg); i++ {
		switch seg[i] {
		case '\\':
			i++
		case '[':
			depth++
		case ']':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

func sanitizeLineStyles(in []editor.LineStyle) []editor.LineStyle {
	if len(in) == 0 {
		return nil
	}
	sort.SliceStable(in, func(i, j int) bool { return in[i].Line < in[j].Line })
	out := in[:0]
	for _, st := range in {
		if st.Line < 0 {
			continue
		}
		if len(out) > 0 && out[len(out)-1].Line == st.Line {
			out[len(out)-1] = st
			continue
		}
		out = append(out, st)
	}
	return out
}

func sanitizeReplacements(in []editor.Replacement, maxLen int) []editor.Replacement {
	if len(in) == 0 || maxLen <= 0 {
		return nil
	}
	sort.SliceStable(in, func(i, j int) bool {
		if in[i].Start != in[j].Start {
			return in[i].Start < in[j].Start
		}
		return in[i].End > in[j].End
	})
	out := make([]editor.Replacement, 0, len(in))
	lastEnd := 0
	for _, r := range in {
		if r.Start < 0 {
			r.Start = 0
		}
		if r.End > maxLen {
			r.End = maxLen
		}
		if r.Start >= r.End || r.Start < lastEnd {
			continue
		}
		out = append(out, r)
		lastEnd = r.End
	}
	return out
}

func sanitizeBlocks(in []editor.Block) []editor.Block {
	if len(in) == 0 {
		return nil
	}
	sort.SliceStable(in, func(i, j int) bool {
		if in[i].Line != in[j].Line {
			return in[i].Line < in[j].Line
		}
		return in[i].Above && !in[j].Above
	})
	return in
}
