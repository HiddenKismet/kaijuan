package reader

import (
	"reflect"
	"strconv"
	"time"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown/parser"

	"mdreader/internal/fonts"
	"mdreader/internal/mdview"
	"mdreader/internal/theme"
)

const (
	pageTop    float32 = 48
	pageBottom float32 = 96
)

type livePreviewState struct {
	mode  Mode
	src   string
	doc   *parser.Document
	theme theme.Name
	zoom  float32
	caret int
	tick  int
	ready bool
	data  livePreviewData
	li    lineIndex
}

func ftoa(v float32) string { return strconv.FormatFloat(float64(v), 'f', 2, 32) }

func (r *Reader) applyEditorMode(spec theme.Spec, zoom float32) {
	if r.edit == nil || r.edit.st == nil {
		return
	}
	if zoom <= 0 {
		zoom = 1
	}
	st := r.edit.st
	st.SoftWrap, st.NoScrollbars, st.NoScrollPastEnd = true, true, true
	prose := r.edit.mode == ModeEdit
	st.NoActiveLine, st.NoFolding, st.NoStickyScroll, st.NoIndentGuides = prose, prose, prose, prose
	if !prose {
		st.ReadOnly = true
		st.LineNumbers = editor.LineNumbersOn
		st.Font = editor.Font{Family: fonts.Mono, Size: theme.SizePanel}
		st.LineHeight = 1.5
		st.Label = "源码编辑器"
		st.GutterPadding, st.WrapColumn = 0, 0
		st.Theme = nil
		st.OnInput = nil
		r.clearLivePreview()
		st.Refresh()
		return
	}
	st.ReadOnly = false
	st.LineNumbers = editor.LineNumbersOff
	st.Font = editor.Font{Family: spec.Font, Size: theme.SizeBody * zoom}
	st.LineHeight = theme.LineHeightFor(st.Buffer.String())
	st.Label = "编辑器"
	st.Theme = proseEditorTheme(spec)
	st.OnInput = func(ev editor.InputEvent) bool {
		r.noteEditInput(ev)
		return false
	}
	st.Refresh()
	r.syncLivePreview(spec, zoom)
}

// noteEditInput counts the reader as editing from the first key or click.
// Until then the page shows no markers, as it was only opened.
func (r *Reader) noteEditInput(ev editor.InputEvent) {
	if r.edit == nil || r.edit.touched {
		return
	}
	switch ev.Kind {
	case editor.InputKeyDown:
		if ev.Mods&(ui.Cmd|ui.Ctrl|ui.Alt) != 0 || ev.Key == ui.KeyPageDown || ev.Key == ui.KeyPageUp {
			return
		}
	case editor.InputText, editor.InputCommand, editor.InputPointerDown:
	default:
		return
	}
	r.edit.touched = true
	if r.edit.ctx != nil {
		r.edit.ctx.After(0, r.resyncLive)
	}
}

func (r *Reader) resyncLive() {
	if r.edit != nil && r.edit.mode == ModeEdit {
		r.syncLivePreview(r.spec(), r.zoomOr1())
	}
}

func proseEditorTheme(spec theme.Spec) *editor.Theme {
	th := editor.DefaultTheme(spec.UI)
	th.Background = spec.Page
	th.Transparent = true
	th.Text = spec.Text
	th.Cursor = spec.Link
	th.MatchingBracket = s.Transparent
	th.Occurrence = s.Transparent
	set := func(k editor.TokenKind, c s.Color) { th.Tokens[k].Color = c }
	set(editor.TokenHeading, spec.Heading)
	set(editor.TokenStrong, spec.Heading)
	set(editor.TokenEmphasis, spec.Text)
	set(editor.TokenLink, spec.Link)
	set(editor.TokenCode, spec.Text)
	set(editor.TokenComment, spec.Muted)
	set(editor.TokenEscape, spec.Muted)
	// The line's own font carries a heading's weight.
	th.Tokens[editor.TokenHeading].Bold = false
	th.Tokens[tokenInlineCode] = editor.TokenStyle{Color: spec.Markdown.Code, Font: fonts.Mono, SizeScale: spec.Markdown.InlineCodeSize}
	return th
}

func (r *Reader) clearLivePreview() {
	if r.edit == nil || r.edit.st == nil {
		return
	}
	if r.edit.live != nil && r.edit.live.ready && r.edit.live.mode == ModeSource {
		return
	}
	st := r.edit.st
	st.SetLineStyles(nil)
	st.SetReplacements(nil)
	st.SetBlocks(nil)
	st.SetInlays(nil)
	st.SemanticTokens = nil
	r.edit.live = &livePreviewState{mode: ModeSource, ready: true}
}

func (r *Reader) syncLivePreview(spec theme.Spec, zoom float32) {
	if r.edit == nil || r.edit.st == nil || r.edit.st.Buffer == nil {
		return
	}
	if r.edit.mode != ModeEdit {
		r.clearLivePreview()
		return
	}
	st := r.edit.st
	if st.Composing() {
		return
	}
	src := st.Buffer.String()
	caret := -1
	if r.edit.touched {
		caret = st.Cursor()
	}
	tick := r.appearancePeek()
	prev := r.edit.live
	fresh := prev != nil && prev.ready && prev.mode == ModeEdit
	same := fresh && prev.src == src && prev.theme == spec.Name && prev.zoom == zoom && prev.tick == tick
	if same && prev.caret == caret {
		return
	}
	next := &livePreviewState{mode: ModeEdit, src: src, theme: spec.Name, zoom: zoom, caret: caret, tick: tick, ready: true}
	if same {
		next.doc, next.li = prev.doc, prev.li
	} else {
		next.doc, next.li = parseDoc(src), newLineIndex(src)
	}
	next.data = buildLiveDoc(next.doc, src, caret, spec, zoom, r.liveHooks(spec, zoom))
	d := &next.data
	d.blocks = append([]editor.Block{spacerBlock(0, true, pageTop)}, d.blocks...)
	d.blocks = append(d.blocks, spacerBlock(len(next.li.starts)-1, false, pageBottom))
	r.edit.live = next
	// Setting replacements or blocks makes their elements again, so an
	// arrow key that reveals nothing must not.
	if !same || !reflect.DeepEqual(prev.data.styles, d.styles) {
		st.SetLineStyles(d.styles)
	}
	if !same || !sameReplacements(prev.data.replaces, d.replaces) {
		st.SetReplacements(d.replaces)
	}
	if !same || !sameBlocks(prev.data.blocks, d.blocks) {
		st.SetBlocks(d.blocks)
	}
	if !same {
		st.SetInlays(d.inlays)
		st.SemanticTokens = d.tokens
		st.Refresh()
	}
	r.repaintLive()
}

func sameReplacements(a, b []editor.Replacement) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		x, y := a[i], b[i]
		if x.Start != y.Start || x.End != y.End || x.Text != y.Text || x.Width != y.Width || x.Label != y.Label {
			return false
		}
	}
	return true
}

func sameBlocks(a, b []editor.Block) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Line != b[i].Line || a[i].Above != b[i].Above || a[i].Key != b[i].Key || a[i].Height != b[i].Height {
			return false
		}
	}
	return true
}

func (r *Reader) liveHooks(spec theme.Spec, zoom float32) liveHooks {
	dir := r.imageDir()
	jump := func(line int) {
		if r.edit == nil || r.edit.st == nil {
			return
		}
		r.edit.touched = true
		y := r.edit.st.ScrollY()
		r.edit.st.GoTo(editor.Pos{Line: line})
		r.edit.st.SetScrollY(y)
		if r.edit.edView.Valid() {
			r.edit.edView.Focus()
		}
	}
	return liveHooks{
		settle:     r.repaintLive,
		toggleTask: r.toggleTaskAt,
		jumpLine:   jump,
		showImage:  func(dest, alt string, line int) { r.liveImageBlock(dest, alt, dir, line, jump) },
		render:     func(src string, _ int) { mdview.View(src, r.liveOptions()).Style(s.Width(s.Fill)) },
		inlineMath: func(tex string, size float32) (mdview.InlineObject, bool) { return r.inlineMathWith(tex, size, spec) },
	}
}

// liveOptions are the read view's, less what ties a view to the document.
func (r *Reader) liveOptions() *mdview.Options {
	o := r.makeOptions()
	o.OnLaidOut, o.Anchor, o.AnchorBlock, o.Menu = nil, nil, nil, nil
	if load, c := o.LoadImage, r.edit.ctx; load != nil && c != nil {
		o.LoadImage = func(raw string) (ui.ImageSource, error) {
			src, err := load(raw)
			c.Post(r.repaintLive)
			return src, err
		}
	}
	return o
}

// repaintLive paints the layer again, now and as the blocks in view settle:
// they take their measured height, and show what they made for their width,
// only once the editor lays its lines out again.
func (r *Reader) repaintLive() {
	if r.edit == nil || r.edit.ctx == nil || !r.edit.layer.Valid() {
		return
	}
	el, st := r.edit.layer, r.edit.st
	el.Repaint()
	r.edit.settle++
	turn := r.edit.settle
	for _, d := range []time.Duration{0, 30 * time.Millisecond, 120 * time.Millisecond, 400 * time.Millisecond} {
		r.edit.ctx.After(d, func() {
			// A later call brings its own turns, but the first stands, so
			// that steady typing does not hold them all off.
			if d > 0 && r.edit.settle != turn || !el.Valid() || r.edit.st != st {
				return
			}
			st.Refresh()
			el.Repaint()
			if st.ViewportHeight() > 0 {
				r.trackSection()
			}
		})
	}
}

func (r *Reader) liveData() (*editor.State, *livePreviewState, bool) {
	if r.edit == nil || r.edit.st == nil || r.edit.mode != ModeEdit || r.edit.live == nil || r.edit.live.mode != ModeEdit {
		return nil, nil, false
	}
	// An edit the preview has not caught up with moved the offsets.
	if r.edit.st.Buffer.Len() != len(r.edit.live.src) {
		return nil, nil, false
	}
	return r.edit.st, r.edit.live, true
}

func (r *Reader) paintLiveUnder(p *ui.Painter, box ui.Rect) {
	st, live, ok := r.liveData()
	if !ok {
		return
	}
	spec := r.spec()
	md := liveMarkdown(spec, live.src, live.zoom)
	em := md.FontSize
	width := r.edit.pageW
	first, last := st.VisibleLines()
	for _, pn := range live.data.panels {
		if pn.last < first || pn.first > last {
			continue
		}
		a, ok1 := st.Rect(live.li.lineStart(pn.first))
		z, ok2 := st.Rect(live.li.lineEnd(live.src, pn.last))
		if !ok1 || !ok2 {
			continue
		}
		in := float32(pn.depth) * em * md.ListIndent
		rc := ui.Rect{X: box.X + st.TextX() + in - pn.outset, Y: box.Y + a.Y, W: width - in + pn.outset, H: z.Y + z.H - a.Y}
		if pn.depth == 0 {
			rc.W += pn.outset
		}
		p.Fill(rc, pn.bg, md.CodeBlockRadius)
		if pn.border.IsSet() {
			p.Border(rc, pn.border, 1, md.CodeBlockRadius)
		}
	}
	for _, pl := range live.data.pills {
		if !spanVisible(live.li, pl.liveSpan, first, last) {
			continue
		}
		for _, rc := range r.spanRects(st, live.src, pl.liveSpan, em) {
			h, color, radius := em*1.3, md.Mark, float32(0)
			if pl.code {
				h, color, radius = em*1.25, md.CodeBackground, max(3, em*md.InlineCodeSize/4)
			}
			p.Fill(ui.Rect{X: box.X + rc.X, Y: box.Y + rc.Y + (rc.H-h)/2, W: rc.W, H: h}, color, radius)
		}
	}
	attrs := s.Of(s.Font(spec.Font), s.FontSize(em), s.FontFeatures("tnum"))
	for _, mk := range live.data.marks {
		if line := live.li.lineOf(mk.at); line < first || line > last {
			continue
		}
		at, ok := st.Rect(mk.at)
		if !ok {
			continue
		}
		l := p.ShapeText(mk.text, attrs, 0)
		left := box.X + st.TextX() + float32(mk.depth-1)*em*md.ListIndent
		x := left + (em*(md.ListIndent-0.5)-l.Width)/2
		if mk.end {
			x = left + em*(md.ListIndent-0.4) - l.Width
		}
		p.Text(l, x, box.Y+at.Y+(at.H-l.Height)/2, md.Muted)
	}
}

func (r *Reader) paintLiveOver(p *ui.Painter, box ui.Rect) {
	st, live, ok := r.liveData()
	if !ok {
		return
	}
	spec := r.spec()
	em := theme.SizeBody * live.zoom
	first, last := st.VisibleLines()
	for _, sp := range live.data.strikes {
		if !spanVisible(live.li, sp, first, last) {
			continue
		}
		for _, rc := range r.spanRects(st, live.src, sp, em) {
			p.Fill(ui.Rect{X: box.X + rc.X, Y: box.Y + rc.Y + rc.H/2, W: rc.W, H: max(1, em/15)}, spec.Muted, 0)
		}
	}
}

func spanVisible(li lineIndex, sp liveSpan, first, last int) bool {
	return li.lineOf(sp.end) >= first && li.lineOf(sp.start) <= last
}

// spanRects are the boxes of a run of text, one for each row it takes.
func (r *Reader) spanRects(st *editor.State, src string, sp liveSpan, em float32) []ui.Rect {
	var out []ui.Rect
	cur, ok := st.Rect(sp.start)
	if !ok {
		return nil
	}
	row := ui.Rect{X: cur.X, Y: cur.Y, H: cur.H}
	for off := sp.start; off < sp.end; {
		c, n := utf8.DecodeRuneInString(src[off:])
		off += n
		next, ok := st.Rect(off)
		if !ok {
			return out
		}
		if next.Y != row.Y {
			w := em * 0.55
			if c > 0x2e80 {
				w = em
			}
			row.W = cur.X + w - row.X
			out = append(out, row)
			row = ui.Rect{X: next.X, Y: next.Y, H: next.H}
		}
		cur = next
	}
	row.W = cur.X - row.X
	if row.W > 0 {
		out = append(out, row)
	}
	return out
}
