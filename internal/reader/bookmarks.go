package reader

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"

	"mdreader/internal/theme"
)

const (
	markBookmark = "bookmark"
	markLine     = "highlight"
	markContext  = 32
)

type Mark struct {
	ID     string `json:"id"`
	Path   string `json:"path"`
	Kind   string `json:"kind"`
	Quote  string `json:"quote"`
	Prefix string `json:"prefix"`
	Suffix string `json:"suffix"`
}

type markFile struct {
	Marks []Mark `json:"marks"`
}

type markHit struct {
	block int
	laid  int
	start int
	end   int
	occ   int
	ok    bool
}

type bookmarkState struct {
	all     []Mark
	hits    map[string]markHit
	boxes   map[int]ui.Element
	rev     *ui.Signal[int]
	tab     *ui.Signal[bool]
	painted map[string]ui.Element
	ids     map[string]os.FileInfo
	next    int
	pending string
}

type docSpan struct {
	block      int
	laid       int
	kind       parser.Kind
	start, end int
	text       string
}

type docText struct {
	hay   string
	spans []docSpan
}

func (r *Reader) initMarks() {
	r.marks = &bookmarkState{
		hits:    map[string]markHit{},
		boxes:   map[int]ui.Element{},
		rev:     ui.NewSignal(0),
		tab:     ui.NewSignal(false),
		painted: map[string]ui.Element{},
		ids:     map[string]os.FileInfo{},
	}
	if r.persist {
		r.marks.all = loadMarks()
		r.marks.next = nextMarkID(r.marks.all)
	}
	r.rematchMarks()
}

func (r *Reader) bumpMarks() {
	if r.marks == nil || r.marks.rev == nil {
		return
	}
	r.marks.rev.Update(func(n int) int { return n + 1 })
}

func (r *Reader) noteMarkBlock(i int, el ui.Element) {
	if r.marks == nil {
		return
	}
	if r.marks.boxes == nil {
		r.marks.boxes = map[int]ui.Element{}
	}
	r.marks.boxes[i] = el
	r.syncMarkPaint()
}

func (r *Reader) syncMarkPaint() {
	if r.marks == nil {
		return
	}
	if r.marks.painted == nil {
		r.marks.painted = map[string]ui.Element{}
	}
	path := r.path.Peek()
	green := s.RGBA(72, 187, 120, 0.38)
	for _, m := range r.marks.all {
		if m.Kind != markLine || !samePath(m.Path, path) {
			continue
		}
		hit := r.marks.hits[m.ID]
		if !hit.ok {
			continue
		}
		el, ok := r.marks.boxes[hit.laid]
		if !ok || !el.Valid() {
			continue
		}
		if prev, seen := r.marks.painted[m.ID]; seen && prev == el {
			continue
		}
		r.marks.painted[m.ID] = el
		id := m.ID
		host := el
		el.HighlightText(&ui.TextHighlight{
			Terms:        func() []string { return r.markPaintTerm(id, host) },
			Current:      func() int { return r.markPaintCurrent(id, host) },
			Color:        s.RGBA(0, 0, 0, 0),
			CurrentColor: green,
		})
	}
}

func (r *Reader) markPaintTerm(id string, el ui.Element) []string {
	if r.marks == nil {
		return nil
	}
	_ = r.marks.rev.Get()
	hit, ok := r.marks.hits[id]
	if !ok || !hit.ok {
		return nil
	}
	box, found := r.marks.boxes[hit.laid]
	if !found || box != el {
		return nil
	}
	for _, m := range r.marks.all {
		if m.ID == id && m.Quote != "" {
			return []string{m.Quote}
		}
	}
	return nil
}

func (r *Reader) markPaintCurrent(id string, el ui.Element) int {
	if r.marks == nil {
		return -1
	}
	_ = r.marks.rev.Get()
	hit, ok := r.marks.hits[id]
	if !ok || !hit.ok {
		return -1
	}
	box, found := r.marks.boxes[hit.laid]
	if !found || box != el {
		return -1
	}
	return hit.occ
}

func (r *Reader) rematchMarks() {
	if r.marks == nil {
		return
	}
	r.marks.hits = map[string]markHit{}
	path := r.path.Peek()
	if path == "" {
		r.bumpMarks()
		return
	}
	has := false
	for _, m := range r.marks.all {
		if samePath(m.Path, path) {
			has = true
			break
		}
	}
	if !has {
		r.bumpMarks()
		return
	}
	doc := extractDoc(r.source.Peek())
	for _, m := range r.marks.all {
		if !samePath(m.Path, path) {
			continue
		}
		r.marks.hits[m.ID] = locateMark(doc, m)
	}
	r.syncMarkPaint()
	r.bumpMarks()
}

func (r *Reader) currentMarks() []Mark {
	if r.marks == nil {
		return nil
	}
	_ = r.marks.rev.Get()
	path := r.path.Get()
	var out []Mark
	for _, m := range r.marks.all {
		if samePath(m.Path, path) {
			out = append(out, m)
		}
	}
	return out
}

func (r *Reader) markStale(id string) bool {
	if r.marks == nil {
		return true
	}
	_ = r.marks.rev.Get()
	hit, ok := r.marks.hits[id]
	return !ok || !hit.ok
}

func (r *Reader) addParagraphBookmark() {
	if r.marks == nil || r.path.Peek() == "" {
		return
	}
	doc := extractDoc(r.source.Peek())
	span, ok := r.currentParagraph(doc)
	if !ok || strings.TrimSpace(span.text) == "" {
		return
	}
	quote := span.text
	prefix, suffix := contextAround(doc.hay, span.start, span.end)
	if id := r.existingMark(markBookmark, quote, prefix, suffix); id != "" {
		r.removeMark(id)
		return
	}
	r.appendMark(Mark{
		Path:   r.path.Peek(),
		Kind:   markBookmark,
		Quote:  quote,
		Prefix: prefix,
		Suffix: suffix,
	})
	r.showMarksTab()
}

func (r *Reader) highlightSelection() {
	if r.marks == nil || r.path.Peek() == "" {
		return
	}
	quote := r.selectedPlain()
	if quote == "" {
		quote = strings.TrimSpace(r.marks.pending)
	}
	if quote == "" {
		return
	}
	doc := extractDoc(r.source.Peek())
	start, end, ok := r.locateSelectedQuote(doc, quote)
	if !ok {
		start, end, ok = locateQuote(doc.hay, quote, "", "")
	}
	if !ok {
		start, end, ok = locateQuote(doc.hay, collapseSpace(quote), "", "")
		quote = collapseSpace(quote)
	}
	if !ok {
		return
	}
	if got := string([]rune(doc.hay)[start:end]); got != quote {
		quote = got
	}
	prefix, suffix := contextAround(doc.hay, start, end)
	if r.existingMark(markLine, quote, prefix, suffix) != "" {
		return
	}
	r.appendMark(Mark{
		Path:   r.path.Peek(),
		Kind:   markLine,
		Quote:  quote,
		Prefix: prefix,
		Suffix: suffix,
	})
	r.showMarksTab()
}

func (r *Reader) locateSelectedQuote(doc docText, quote string) (int, int, bool) {
	span, ok := r.selectedSpan(doc)
	if !ok {
		return 0, 0, false
	}
	if r.md != nil {
		parts := r.md.SelectedTexts()
		if len(parts) > 0 {
			if start, end, found := locateSelectedInSpan(span, parts[0], quote); found {
				return start, end, true
			}
		}
	}
	local, _, found := locateQuote(span.text, quote, "", "")
	if !found {
		local, _, found = locateQuote(span.text, collapseSpace(quote), "", "")
		quote = collapseSpace(quote)
	}
	if !found {
		return 0, 0, false
	}
	start := span.start + local
	return start, start + utf8.RuneCountInString(quote), true
}

func locateSelectedInSpan(span docSpan, part ui.SelectedText, quote string) (int, int, bool) {
	nth, ok := selectedOccurrence(part, quote)
	if !ok {
		return 0, 0, false
	}
	hits := quoteHits(span.text, quote)
	if nth < 0 || nth >= len(hits) {
		return 0, 0, false
	}
	local := hits[nth]
	start := span.start + local
	end := start + utf8.RuneCountInString(quote)
	if end > span.end {
		end = span.end
	}
	if start < span.start || start >= end {
		return 0, 0, false
	}
	return start, end, true
}

func selectedOccurrence(part ui.SelectedText, quote string) (int, bool) {
	hits := quoteHits(part.Text, quote)
	if len(hits) == 0 {
		quote = collapseSpace(quote)
		hits = quoteHits(collapseSpace(part.Text), quote)
	}
	if len(hits) == 0 {
		return 0, false
	}
	nth := 0
	for i, h := range hits {
		if h <= part.Start {
			nth = i
		}
		if h == part.Start {
			return i, true
		}
	}
	return nth, true
}

func quoteHits(hay, quote string) []int {
	if quote == "" {
		return nil
	}
	hits := indexAll([]rune(hay), []rune(quote))
	if len(hits) > 0 {
		return hits
	}
	normHay, index := collapseIndex(hay)
	normQuote := collapseSpace(quote)
	if normQuote == "" {
		return nil
	}
	nhits := indexAll([]rune(normHay), []rune(normQuote))
	out := make([]int, 0, len(nhits))
	for _, h := range nhits {
		if h >= 0 && h < len(index) {
			out = append(out, index[h])
		}
	}
	return out
}

func (r *Reader) selectedSpan(doc docText) (docSpan, bool) {
	if r.md == nil || r.marks == nil {
		return docSpan{}, false
	}
	parts := r.md.SelectedTexts()
	if len(parts) == 0 || !parts[0].Element.Valid() {
		return docSpan{}, false
	}
	part := collapseSpace(parts[0].Text)
	var matched []docSpan
	for _, span := range doc.spans {
		text := collapseSpace(span.text)
		if text == part || strings.Contains(text, part) || strings.Contains(part, text) {
			matched = append(matched, span)
		}
	}
	if len(matched) == 1 {
		return matched[0], true
	}
	sel := parts[0].Element.Bounds()
	mid := sel.Y + sel.H/2
	pick := matched
	if len(pick) == 0 {
		pick = doc.spans
	}
	for _, span := range pick {
		el, ok := r.marks.boxes[span.laid]
		if !ok || !el.Valid() {
			continue
		}
		b := el.Bounds()
		if b.H <= 0 {
			continue
		}
		if mid >= b.Y && mid <= b.Y+b.H {
			return span, true
		}
	}
	return docSpan{}, false
}

func (r *Reader) selectedPlain() string {
	if r.md == nil {
		return ""
	}
	parts := r.md.SelectedTexts()
	if len(parts) == 0 {
		return ""
	}
	lines := make([]string, 0, len(parts))
	for _, p := range parts {
		lines = append(lines, runeSlice(p.Text, p.Start, p.End))
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

func (r *Reader) existingMark(kind, quote, prefix, suffix string) string {
	path := r.path.Peek()
	for _, m := range r.marks.all {
		if m.Kind == kind && samePath(m.Path, path) && m.Quote == quote && m.Prefix == prefix && m.Suffix == suffix {
			return m.ID
		}
	}
	return ""
}

func (r *Reader) appendMark(m Mark) {
	r.marks.next++
	m.ID = "m" + strconv.Itoa(r.marks.next)
	m.Path = cleanPath(m.Path)
	r.marks.all = append(r.marks.all, m)
	r.rematchMarks()
	r.saveMarks()
}

func (r *Reader) removeMark(id string) {
	if r.marks == nil || id == "" {
		return
	}
	next := r.marks.all[:0]
	for _, m := range r.marks.all {
		if m.ID != id {
			next = append(next, m)
		}
	}
	r.marks.all = next
	r.rematchMarks()
	r.saveMarks()
}

func (r *Reader) jumpMark(id string) {
	if r.marks == nil {
		return
	}
	hit, ok := r.marks.hits[id]
	if !ok || !hit.ok {
		return
	}
	laid := hit.laid
	if laid == 0 {
		laid = hit.block
	}
	el, found := r.marks.boxes[laid]
	if !found || !el.Valid() {
		return
	}
	el.ScrollIntoView(ui.ScrollIntoViewOptions{})
	r.rightOver.Set(false)
}

func (r *Reader) currentParagraph(doc docText) (docSpan, bool) {
	if sel := r.selectedPlain(); sel != "" {
		if start, _, ok := locateQuote(doc.hay, sel, "", ""); ok {
			if span, found := spanAt(doc, start); found {
				return span, true
			}
		}
	}
	if span, ok := r.visibleParagraph(doc, true); ok {
		return span, true
	}
	if span, ok := r.visibleParagraph(doc, false); ok {
		return span, true
	}
	for _, span := range doc.spans {
		if span.kind != parser.Heading {
			return span, true
		}
	}
	if len(doc.spans) > 0 {
		return doc.spans[0], true
	}
	return docSpan{}, false
}

func (r *Reader) visibleParagraph(doc docText, paragraphsOnly bool) (docSpan, bool) {
	best := docSpan{}
	bestY := float32(1e9)
	found := false
	limit := float32(36)
	for _, span := range doc.spans {
		if paragraphsOnly && span.kind == parser.Heading {
			continue
		}
		el, ok := r.marks.boxes[span.laid]
		if !ok || !el.Valid() {
			continue
		}
		b := el.Bounds()
		if b.H <= 0 {
			continue
		}
		if b.Y+b.H < limit {
			continue
		}
		if b.Y < bestY {
			bestY = b.Y
			best = span
			found = true
		}
	}
	return best, found
}

func (r *Reader) showMarksTab() {
	if r.marks == nil {
		return
	}
	r.marks.tab.Set(true)
	r.right.Set(true)
	r.sidebar.Set(true)
}

func (r *Reader) pickInfoTab(info bool) {
	if r.marks != nil {
		r.marks.tab.Set(false)
	}
	r.infoTab.Set(info)
}

func (r *Reader) marksTabOn() bool {
	return r.marks != nil && r.marks.tab.Get()
}

func (r *Reader) sideTabs() {
	ui.Row().Style(s.Padding(8, 10, 4, 10), s.Gap(4), s.Align(s.Center), s.NoShrink(true)).Children(func() {
		r.tabButton("信息", iconInfo, true)
		r.tabButton("大纲", iconOutline, false)
		r.marksTabButton()
	})
}

func (r *Reader) marksTabButton() {
	ui.Box().
		Style(s.Padding(4, 10), s.Radius(6), s.Cursor(s.CursorPointer), s.Dynamic(func() s.Attr {
			if r.marksTabOn() {
				return s.Background(theme.Of(theme.Parse(r.theme.Get())).Selected)
			}
			return s.Background(s.Transparent)
		}), s.Hover(s.Background(s.Palette.SurfaceHover)), hoverMotion()).
		OnClick(func() { r.showMarksTab() }).
		Label("书签").
		Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(4)).Children(func() {
				ui.Icon(iconBookmark).Style(s.Width(12), s.Height(12), s.NoShrink(true), s.Dynamic(func() s.Attr {
					if r.marksTabOn() {
						return s.TextColor(theme.Of(theme.Parse(r.theme.Get())).Text)
					}
					return s.TextColor(s.Palette.TextMuted)
				}))
				ui.Text("书签").Style(s.FontSize(theme.SizeCaption), s.LineHeight(1.35), s.Dynamic(func() s.Attr {
					if r.marksTabOn() {
						return s.TextColor(theme.Of(theme.Parse(r.theme.Get())).Text)
					}
					return s.TextColor(s.Palette.TextMuted)
				}))
			})
		})
}

func (r *Reader) sideBody() {
	ui.Show(r.marksTabOn, r.marksPane, func() {
		ui.Show(r.infoTab, r.infoPane, r.outlinePane)
	})
}

func (r *Reader) marksPane() {
	ui.ScrollView().Style(s.Grow(1), s.Padding(4, 8), s.Gap(1)).Children(func() {
		ui.Show(func() bool { return len(r.currentMarks()) == 0 }, func() {
			ui.Text("还没有书签或划线。用 Ctrl+Shift+D 给当前段落加书签，选中文字后可从右键菜单划线。").
				Style(s.Padding(8), s.FontSize(theme.SizeUI), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.4))
		})
		ui.For(func() []Mark { return r.currentMarks() }, func(m Mark) string {
			stale := "0"
			if r.markStale(m.ID) {
				stale = "1"
			}
			return m.ID + ":" + stale
		}, func(m Mark) {
			r.markRow(m)
		})
	})
}

func (r *Reader) markRow(m Mark) {
	label := m.Quote
	if label == "" {
		label = "空标记"
	}
	kind := "书签"
	if m.Kind == markLine {
		kind = "划线"
	}
	ui.Box().
		Style(s.Width(s.Fill), s.Padding(5, 8), s.Radius(6), s.Cursor(s.CursorPointer),
			s.Hover(s.Background(s.Palette.SurfaceHover)), hoverMotion()).
		OnClick(func() { r.jumpMark(m.ID) }).
		Label(kind + " " + label).
		Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
					ui.Text(kind).Style(s.FontSize(theme.SizeCaption), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.35))
					ui.Text(label).Style(s.FontSize(theme.SizeUI), s.SingleLine(true), s.Width(s.Fill), s.LineHeight(1.35), s.Dynamic(func() s.Attr {
						if r.markStale(m.ID) {
							return s.TextColor(s.Palette.TextMuted)
						}
						return s.TextColor(theme.Of(theme.Parse(r.theme.Get())).Text)
					}))
					ui.Show(func() bool { return r.markStale(m.ID) }, func() {
						ui.Text("失效").Style(s.FontSize(theme.SizeCaption), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.35))
					})
				})
				ui.Box().
					Style(s.Width(22), s.Height(22), s.Radius(6), s.Align(s.Center), s.Justify(s.Center),
						s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Palette.SurfaceHover)), s.NoShrink(true)).
					OnClick(func() { r.removeMark(m.ID) }).
					Label("移除 " + label).
					Tooltip("移除").
					Children(func() {
						ui.Icon(iconClose).Style(s.Width(12), s.Height(12), s.TextColor(s.Palette.TextMuted))
					})
			})
		})
}

func (r *Reader) fillMarkDocMenu(m *ui.Menu, selection string) {
	r.addMarkMenu(m, selection)
	m.Item("添加书签").Trailing("Ctrl+Shift+D").OnClick(r.addParagraphBookmark)
}

func (r *Reader) addMarkMenu(m *ui.Menu, selection string) {
	if r.marks != nil {
		r.marks.pending = selection
	}
	if strings.TrimSpace(selection) != "" || r.selectedPlain() != "" {
		m.Item("划线").OnClick(r.highlightSelection)
	}
}

func (r *Reader) ShowMarks() { r.showMarksTab() }

func (r *Reader) fillMarkMenu(m *ui.Menu) {
	m.Item("添加书签").Trailing("Ctrl+Shift+D").OnClick(r.addParagraphBookmark)
	m.Item("书签").OnClick(r.showMarksTab)
}

func (r *Reader) renameMarks(old, next string) {
	if r.marks == nil {
		return
	}
	changed := false
	for i, m := range r.marks.all {
		if samePath(m.Path, old) {
			r.marks.all[i].Path = cleanPath(next)
			changed = true
		}
	}
	if changed {
		r.rematchMarks()
		r.saveMarks()
	}
}

func (r *Reader) retargetMarks() {
	if r.marks == nil || len(r.marks.all) == 0 {
		return
	}
	if r.marks.ids == nil {
		r.marks.ids = map[string]os.FileInfo{}
	}
	missing := map[string]bool{}
	for _, m := range r.marks.all {
		path := cleanPath(m.Path)
		if info, err := os.Stat(path); err == nil {
			r.marks.ids[path] = info
			continue
		}
		missing[path] = true
	}
	if len(missing) == 0 {
		return
	}
	files := r.markedMarkdownFiles()
	changed := false
	for old := range missing {
		next := r.locateMarkedFile(old, files)
		if next == "" || samePath(next, old) {
			continue
		}
		for i, m := range r.marks.all {
			if samePath(m.Path, old) {
				r.marks.all[i].Path = next
				changed = true
			}
		}
		if info, err := os.Stat(next); err == nil {
			r.marks.ids[next] = info
		}
		delete(r.marks.ids, old)
	}
	if changed {
		r.rematchMarks()
		r.saveMarks()
	}
}

func (r *Reader) locateMarkedFile(old string, files []string) string {
	if id := r.marks.ids[old]; id != nil {
		match := ""
		for _, path := range files {
			info, err := os.Stat(path)
			if err != nil || !os.SameFile(id, info) {
				continue
			}
			if match != "" && !samePath(match, path) {
				return ""
			}
			match = path
		}
		if match != "" {
			return match
		}
	}
	var marks []Mark
	for _, m := range r.marks.all {
		if samePath(m.Path, old) {
			marks = append(marks, m)
		}
	}
	if len(marks) == 0 {
		return ""
	}
	match := ""
	for _, path := range files {
		if _, err := os.Stat(path); err != nil {
			continue
		}
		src, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		doc := extractDoc(string(src))
		ok := true
		for _, m := range marks {
			if hit := locateMark(doc, m); !hit.ok {
				ok = false
				break
			}
		}
		if !ok {
			continue
		}
		if match != "" && !samePath(match, path) {
			return ""
		}
		match = path
	}
	return match
}

func (r *Reader) markedMarkdownFiles() []string {
	roots := []string{}
	seenRoot := map[string]bool{}
	addRoot := func(dir string) {
		dir = cleanPath(dir)
		if dir == "" || dir == "." || seenRoot[dir] {
			return
		}
		if r.rootDir != "" && !samePath(dir, r.rootDir) && insideRoot(r.rootDir, dir) {
			return
		}
		seenRoot[dir] = true
		roots = append(roots, dir)
	}
	if r.rootDir != "" {
		addRoot(r.rootDir)
	}
	for _, m := range r.marks.all {
		addRoot(filepath.Dir(cleanPath(m.Path)))
	}
	var out []string
	seen := map[string]bool{}
	var walk func(string)
	walk = func(dir string) {
		ents, err := os.ReadDir(dir)
		if err != nil {
			return
		}
		for _, e := range ents {
			if strings.HasPrefix(e.Name(), ".") {
				continue
			}
			full := cleanPath(filepath.Join(dir, e.Name()))
			if e.IsDir() {
				walk(full)
				continue
			}
			if !isMarkdown(e.Name()) || seen[full] {
				continue
			}
			seen[full] = true
			out = append(out, full)
		}
	}
	for _, root := range roots {
		if isDir(root) {
			walk(root)
		}
	}
	return out
}

func (r *Reader) rebaseMarks(rebase func(string) string) {
	if r.marks == nil || rebase == nil {
		return
	}
	changed := false
	for i, m := range r.marks.all {
		next := rebase(m.Path)
		if next != m.Path {
			r.marks.all[i].Path = next
			changed = true
		}
	}
	if changed {
		r.saveMarks()
	}
}

func (r *Reader) saveMarks() {
	if !r.persist || r.marks == nil {
		return
	}
	saveMarks(r.marks.all)
}

func marksPath() string {
	dir := ConfigDir()
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, "bookmarks.json")
}

func loadMarks() []Mark {
	path := marksPath()
	if path == "" {
		return nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var file markFile
	if err := json.Unmarshal(b, &file); err != nil {
		return nil
	}
	var out []Mark
	nextID := nextMarkID(file.Marks)
	for _, m := range file.Marks {
		m.Path = cleanPath(m.Path)
		m.Quote = strings.TrimSpace(m.Quote)
		if m.Path == "" || m.Quote == "" {
			continue
		}
		if m.Kind != markBookmark && m.Kind != markLine {
			m.Kind = markBookmark
		}
		if m.ID == "" {
			nextID++
			m.ID = "m" + strconv.Itoa(nextID)
		}
		out = append(out, m)
	}
	return out
}

func saveMarks(marks []Mark) {
	dir := ConfigDir()
	if dir == "" {
		return
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}
	b, err := json.MarshalIndent(markFile{Marks: marks}, "", "  ")
	if err != nil {
		return
	}
	tmp := filepath.Join(dir, "bookmarks.json.tmp")
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		_ = os.Remove(tmp)
		return
	}
	if err := os.Rename(tmp, filepath.Join(dir, "bookmarks.json")); err != nil {
		_ = os.Remove(tmp)
	}
}

func nextMarkID(marks []Mark) int {
	n := 0
	for _, m := range marks {
		if strings.HasPrefix(m.ID, "m") {
			if v, err := strconv.Atoi(m.ID[1:]); err == nil && v > n {
				n = v
			}
		}
	}
	return n
}

func extractDoc(src string) docText {
	d := parseDoc(src)
	var hay strings.Builder
	var spans []docSpan
	pos := 0
	for i := 1; i < d.Len(); i++ {
		text := blockPlain(d, i)
		if text == "" {
			continue
		}
		if hay.Len() > 0 {
			hay.WriteByte('\n')
			pos++
		}
		start := pos
		hay.WriteString(text)
		pos += utf8.RuneCountInString(text)
		end := pos
		spans = append(spans, docSpan{block: i, laid: laidBlock(d, i), kind: d.Block(i).Kind, start: start, end: end, text: text})
	}
	return docText{hay: hay.String(), spans: spans}
}

func blockPlain(d *parser.Document, i int) string {
	b := d.Block(i)
	switch b.Kind {
	case parser.Paragraph, parser.Heading, parser.TableCell:
		return strings.TrimSpace(inlinePlain(d.Inlines(i)))
	case parser.CodeBlock, parser.MathBlock:
		return strings.TrimSpace(d.Lines(i))
	case parser.HTMLBlock:
		return htmlBlockPlain(d.Lines(i))
	default:
		return ""
	}
}

func laidBlock(d *parser.Document, i int) int {
	for i > 0 && i < d.Len() {
		k := d.Block(i).Kind
		if k != parser.TableCell && k != parser.TableRow {
			return i
		}
		p := d.Block(i).Parent
		if p <= 0 || p == i {
			return i
		}
		i = p
	}
	return i
}

func inlinePlain(in []parser.Inline) string {
	var b strings.Builder
	for k := range in {
		switch n := &in[k]; n.Kind {
		case parser.Text, parser.Code, parser.Math, parser.Mention, parser.Reference, parser.HTML:
			b.WriteString(n.Text)
		case parser.SoftBreak, parser.LineBreak:
			b.WriteByte(' ')
		case parser.FootnoteRef:
			b.WriteString(n.Text)
		}
	}
	return b.String()
}

func locateMark(doc docText, m Mark) markHit {
	start, end, ok := locateQuote(doc.hay, m.Quote, m.Prefix, m.Suffix)
	if !ok {
		return markHit{}
	}
	span, found := spanAt(doc, start)
	if !found {
		return markHit{start: start, end: end, ok: true}
	}
	return markHit{block: span.block, laid: span.laid, start: start, end: end, occ: quoteOccurrence(doc, span, m.Quote, start), ok: true}
}

func quoteOccurrence(doc docText, span docSpan, quote string, start int) int {
	n := 0
	for _, other := range doc.spans {
		if other.laid != span.laid {
			continue
		}
		if other.block == span.block {
			local := start - span.start
			for _, h := range quoteHits(span.text, quote) {
				if h < local {
					n++
				}
			}
			return n
		}
		n += len(quoteHits(other.text, quote))
	}
	return n
}

func locateQuote(hay, quote, prefix, suffix string) (int, int, bool) {
	hayR := []rune(hay)
	quoteR := []rune(quote)
	if len(quoteR) == 0 {
		return 0, 0, false
	}
	hits := indexAll(hayR, quoteR)
	if len(hits) == 0 {
		normHay, index := collapseIndex(hay)
		normQuote := collapseSpace(quote)
		if normQuote == "" {
			return 0, 0, false
		}
		nhits := indexAll([]rune(normHay), []rune(normQuote))
		if len(nhits) == 0 {
			return 0, 0, false
		}
		best := pickHit(normHay, nhits, normQuote, collapseSpace(prefix), collapseSpace(suffix))
		start := index[best]
		end := index[best+utf8.RuneCountInString(normQuote)-1] + 1
		return start, end, true
	}
	best := pickHit(hay, hits, quote, prefix, suffix)
	return best, best + len(quoteR), true
}

func pickHit(hay string, hits []int, quote, prefix, suffix string) int {
	if len(hits) == 1 {
		return hits[0]
	}
	hayR := []rune(hay)
	quoteN := utf8.RuneCountInString(quote)
	best, score := hits[0], -1
	for _, h := range hits {
		got := contextScore(hayR, h, quoteN, prefix, suffix)
		if got > score {
			best, score = h, got
		}
	}
	return best
}

func contextScore(hay []rune, start, quoteN int, prefix, suffix string) int {
	pre := []rune(prefix)
	suf := []rune(suffix)
	score := 0
	for i := 0; i < len(pre); i++ {
		hi := start - 1 - i
		pi := len(pre) - 1 - i
		if hi < 0 || pi < 0 {
			break
		}
		if hay[hi] != pre[pi] {
			break
		}
		score++
	}
	end := start + quoteN
	for i := 0; i < len(suf) && end+i < len(hay); i++ {
		if hay[end+i] != suf[i] {
			break
		}
		score++
	}
	return score
}

func contextAround(hay string, start, end int) (string, string) {
	r := []rune(hay)
	if start < 0 {
		start = 0
	}
	if end > len(r) {
		end = len(r)
	}
	preFrom := start - markContext
	if preFrom < 0 {
		preFrom = 0
	}
	sufTo := end + markContext
	if sufTo > len(r) {
		sufTo = len(r)
	}
	return string(r[preFrom:start]), string(r[end:sufTo])
}

func spanAt(doc docText, at int) (docSpan, bool) {
	for _, span := range doc.spans {
		if at >= span.start && at < span.end {
			return span, true
		}
	}
	if len(doc.spans) > 0 && at == utf8.RuneCountInString(doc.hay) {
		return doc.spans[len(doc.spans)-1], true
	}
	return docSpan{}, false
}

func indexAll(hay, quote []rune) []int {
	if len(quote) == 0 || len(hay) < len(quote) {
		return nil
	}
	var hits []int
	for i := 0; i+len(quote) <= len(hay); i++ {
		match := true
		for j := range quote {
			if hay[i+j] != quote[j] {
				match = false
				break
			}
		}
		if match {
			hits = append(hits, i)
			i += len(quote) - 1
		}
	}
	return hits
}

func collapseSpace(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func collapseIndex(s string) (string, []int) {
	var b strings.Builder
	var index []int
	prevSpace := true
	for i, r := range []rune(s) {
		if unicode.IsSpace(r) {
			if prevSpace {
				continue
			}
			b.WriteByte(' ')
			index = append(index, i)
			prevSpace = true
			continue
		}
		b.WriteRune(r)
		index = append(index, i)
		prevSpace = false
	}
	out := strings.TrimSpace(b.String())
	if len(index) > 0 && strings.HasPrefix(b.String(), " ") {
		index = index[1:]
	}
	if len(index) > len([]rune(out)) {
		index = index[:len([]rune(out))]
	}
	return out, index
}

func runeSlice(s string, start, end int) string {
	r := []rune(s)
	if start < 0 {
		start = 0
	}
	if end > len(r) {
		end = len(r)
	}
	if start > end {
		return ""
	}
	return string(r[start:end])
}

var iconBookmark = lucide(`<path d="m19 21-7-4-7 4V5a2 2 0 0 1 2-2h10a2 2 0 0 1 2 2v16z"/>`)
