package reader

import (
	"regexp"
	"strings"
	"unicode"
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
	// listSpaces is how many spaces stand in for one level of list
	// indentation. The editor hangs wrapped rows on leading spaces, so a
	// list marker shows as spaces and the layer paints the bullet over them.
	listSpaces = 6
	// codeIndent is the room left of code in its box, in columns.
	codeIndent = "  "
	thinSpace  = "\u2009"
	padSpace   = "\u2005"

	tokenInlineCode = editor.TokenInvalid
)

type liveHooks struct {
	toggleTask func(start, end int, checked bool)
	jumpLine   func(line int)
	showImage  func(dest, alt string, line int)
	// render shows a piece of Markdown as the read view does.
	render     func(src string, line int)
	inlineMath func(tex string, size float32) (mdview.InlineObject, bool)
	// settle has the editor lay out again what a block made late.
	settle func()
}

type liveSpan struct{ start, end int }

// liveMark is a list marker, painted over the spaces standing in for it.
type liveMark struct {
	at    int
	text  string
	depth int
	end   bool
}

// livePanel is the box behind the lines of code, or of a quote being edited.
type livePanel struct {
	first, last int
	depth       int
	outset      float32
	bg, border  s.Color
}

type livePill struct {
	liveSpan
	code bool
}

type livePreviewData struct {
	styles   []editor.LineStyle
	replaces []editor.Replacement
	blocks   []editor.Block
	tokens   []editor.SemanticToken
	inlays   []editor.Inlay
	marks    []liveMark
	panels   []livePanel
	pills    []livePill
	strikes  []liveSpan
}

var (
	wikiPattern = regexp.MustCompile(`\[\[([^\[\]\n|]+)(\|([^\[\]\n]+))?\]\]`)
	markPattern = regexp.MustCompile(`==([^=\n]+)==`)
)

func liveMarkdown(spec theme.Spec, src string, zoom float32) mdview.Theme {
	md := *spec.Markdown
	md.FontSize = theme.SizeBody * zoom
	md.LineHeight = theme.LineHeightFor(src)
	return md
}

// liveKid is a block among its siblings, by the lines it covers.
type liveKid struct {
	idx, first, last int
	heading          int
	html             bool
}

type liveBuild struct {
	src   string
	caret int
	spec  theme.Spec
	md    mdview.Theme
	zoom  float32
	hooks liveHooks
	d     *parser.Document
	li    lineIndex
	out   livePreviewData
	// gaps is the room owed above a line that no blank line gives.
	gaps map[int]float32
	// done are the ranges shown whole, whose inner blocks are skipped.
	done []liveSpan
}

// buildLivePreview lays Markdown source out as the read view shows it. What
// the caret is in shows its markers; a caret of -1 is in nothing.
func buildLivePreview(src string, caret int, spec theme.Spec, zoom float32, hooks liveHooks) livePreviewData {
	if src == "" {
		return livePreviewData{}
	}
	return buildLiveDoc(parseDoc(src), src, caret, spec, zoom, hooks)
}

func buildLiveDoc(d *parser.Document, src string, caret int, spec theme.Spec, zoom float32, hooks liveHooks) livePreviewData {
	if zoom <= 0 {
		zoom = 1
	}
	b := &liveBuild{
		src: src, caret: caret, spec: spec, zoom: zoom, hooks: hooks,
		md: liveMarkdown(spec, src, zoom), d: d, li: newLineIndex(src), gaps: map[int]float32{},
	}
	b.space(0, false)
	for i := 1; i < d.Len(); i++ {
		b.block(i)
	}
	for line, h := range b.gaps {
		b.out.blocks = append(b.out.blocks, spacerBlock(line, true, h))
	}
	b.out.styles = sanitizeLineStyles(b.out.styles)
	b.out.replaces = sanitizeReplacements(b.out.replaces, len(src))
	b.out.blocks = sanitizeBlocks(b.out.blocks)
	return b.out
}

func spacerBlock(line int, above bool, h float32) editor.Block {
	return editor.Block{
		Line: line, Above: above, Height: h,
		Content: func(e ui.Element, _ editor.Block) { e.Style(s.Height(h)) },
	}
}

func (b *liveBuild) em(v float32) float32 { return b.md.FontSize * v }

func (b *liveBuild) lines(i int) (first, last int) {
	blk := b.d.Block(i)
	start, end := max(blk.Start, 0), min(blk.End, len(b.src))
	if start > end {
		start = end
	}
	end = start + len(strings.TrimRight(b.src[start:end], " \t\r\n"))
	return b.li.lineOf(start), b.li.lineOf(max(start, end-1))
}

func (b *liveBuild) lineText(line int) string {
	return b.src[b.li.lineStart(line):b.li.lineEnd(b.src, line)]
}

func (b *liveBuild) touches(start, end int) bool {
	return b.caret >= start && b.caret <= end
}

func (b *liveBuild) touchesLines(first, last int) bool {
	return b.touches(b.li.lineStart(first), b.li.lineEnd(b.src, last))
}

func (b *liveBuild) hide(start, end int) { b.swap(start, end, "", s.Color{}) }

func (b *liveBuild) swap(start, end int, text string, color s.Color) {
	if start < 0 || end > len(b.src) || start >= end {
		return
	}
	b.out.replaces = append(b.out.replaces, editor.Replacement{Start: start, End: end, Text: text, Color: color})
}

func (b *liveBuild) skip(off int) bool {
	for _, sp := range b.done {
		if off >= sp.start && off < sp.end {
			return true
		}
	}
	return false
}

func (b *liveBuild) kids(parent int) []liveKid {
	var out []liveKid
	for j := parent + 1; j < b.d.Block(parent).Next; j = b.d.Block(j).Next {
		blk := b.d.Block(j)
		first, last := b.lines(j)
		k := liveKid{idx: j, first: first, last: last, html: blk.Kind == parser.HTMLBlock}
		if blk.Kind == parser.Heading {
			k.heading = blk.Level
		}
		if k.html && parent == 0 {
			// The Markdown inside <details> is siblings of its tags.
			open := strings.Count(strings.ToLower(b.src[blk.Start:blk.End]), "<details") - strings.Count(strings.ToLower(b.src[blk.Start:blk.End]), "</details")
			for open > 0 && b.d.Block(j).Next < b.d.Block(parent).Next {
				j = b.d.Block(j).Next
				in := b.d.Block(j)
				_, k.last = b.lines(j)
				if in.Kind == parser.HTMLBlock {
					low := strings.ToLower(b.src[in.Start:in.End])
					open += strings.Count(low, "<details") - strings.Count(low, "</details")
				}
			}
		}
		out = append(out, k)
	}
	return out
}

// space gives the blank lines between blocks the height of the read view's
// margins, and owes that room where the source has no blank line.
func (b *liveBuild) space(parent int, tight bool) {
	kids := b.kids(parent)
	for n, k := range kids {
		if n > 0 {
			b.gap(kids[n-1], k, tight)
		}
		switch blk := b.d.Block(k.idx); blk.Kind {
		case parser.List:
			b.space(k.idx, blk.Tight)
		case parser.Item:
			b.space(k.idx, tight)
		}
		if k.html && parent == 0 {
			b.html(k)
		}
	}
}

func (b *liveBuild) gap(prev, next liveKid, tight bool) {
	gap := b.md.BlockSpacing
	if tight {
		gap = b.md.ItemSpacing
	}
	if prev.heading > 0 {
		gap = b.md.Headings[prev.heading-1].Bottom
	} else if next.heading > 0 {
		gap = max(gap, b.md.Headings[next.heading-1].Top)
	}
	if next.first <= prev.last {
		return
	}
	if line := prev.last + 1; line < next.first && strings.TrimSpace(b.lineText(line)) == "" {
		// Blank lines after the first keep a full row: the author asked for
		// them, and Enter pressed twice has to show.
		b.out.styles = append(b.out.styles, editor.LineStyle{Line: line, Font: editor.Font{Size: b.md.FontSize}, LineHeight: gap})
		return
	}
	b.gaps[next.first] += b.em(gap)
}

// whole shows lines first to last as one rendered element in their place.
func (b *liveBuild) whole(first, last int, kind, label string, height float32, show func()) {
	start, end := b.li.lineStart(first), b.li.lineStart(last+1)
	b.done = append(b.done, liveSpan{start, end})
	b.hide(start, end)
	top, settle := b.gaps[first], b.hooks.settle
	delete(b.gaps, first)
	b.out.blocks = append(b.out.blocks, editor.Block{
		Line: first, Height: height + top, Interactive: true, Label: label,
		Key: strings.Join([]string{kind, string(b.spec.Name), ftoa(b.zoom), ftoa(top), itoa(first), b.src[start:end]}, ":"),
		Content: func(e ui.Element, _ editor.Block) {
			e.Style(s.Width(s.Fill), s.Padding(top, 0, 0, 0)).Children(func() {
				if show != nil {
					show()
				}
			})
			if settle != nil {
				size := e.Size()
				ui.Effect(func() {
					_ = size.Get()
					settle()
				})
			}
		},
	})
}

func (b *liveBuild) rendered(first, last int, kind, label string, height float32) {
	src, render := b.src[b.li.lineStart(first):b.li.lineEnd(b.src, last)], b.hooks.render
	jump := b.hooks.jumpLine
	b.whole(first, last, kind, label, height, func() {
		ui.Column().Style(s.Width(s.Fill), s.Align(s.Stretch), s.Cursor(s.CursorText)).OnClick(func() {
			if jump != nil {
				jump(first)
			}
		}).Children(func() {
			if render != nil {
				render(src, first)
			}
		})
	})
}

// raw shows lines as source, in the code font on a box.
func (b *liveBuild) raw(first, last int) {
	b.done = append(b.done, liveSpan{b.li.lineStart(first), b.li.lineStart(last + 1)})
	b.mono(first, last)
	b.out.panels = append(b.out.panels, livePanel{first: first, last: last, outset: b.em(0.75), bg: b.md.CodeBlockBackground, border: b.md.CodeBlockBorder})
}

func (b *liveBuild) mono(first, last int) {
	for ln := first; ln <= last; ln++ {
		b.out.styles = append(b.out.styles, editor.LineStyle{
			Line: ln, Font: editor.Font{Family: fonts.Mono, Size: b.em(b.md.CodeSize), Features: "liga=0,calt=0"}, LineHeight: b.codeLine(),
		})
	}
}

func (b *liveBuild) codeLine() float32 {
	if b.md.CodeLineHeight > 0 {
		return b.md.CodeLineHeight
	}
	return 1.4
}

func (b *liveBuild) html(k liveKid) {
	first, last := b.li.lineStart(k.first), b.li.lineEnd(b.src, k.last)
	if b.touchesLines(k.first, k.last) {
		b.raw(k.first, k.last)
		return
	}
	if strings.HasPrefix(strings.TrimSpace(b.src[first:last]), "<!--") {
		// The read view drops comments. Here they stay, quietly, as they
		// could not be reached otherwise.
		b.done = append(b.done, liveSpan{first, b.li.lineStart(k.last + 1)})
		b.out.tokens = append(b.out.tokens, editor.SemanticToken{Start: first, End: last, Kind: editor.TokenComment})
		return
	}
	b.rendered(k.first, k.last, "html", "HTML", 60)
}

func (b *liveBuild) depth(i int) int {
	n := 0
	for p := b.d.Block(i).Parent; p > 0; p = b.d.Block(p).Parent {
		if b.d.Block(p).Kind == parser.List {
			n++
		}
	}
	return n
}

func indentSpaces(depth int) string { return strings.Repeat(" ", listSpaces*depth) }

func (b *liveBuild) block(i int) {
	blk := b.d.Block(i)
	if blk.Start < 0 || blk.Start >= len(b.src) || b.skip(blk.Start) {
		return
	}
	first, last := b.lines(i)
	active := b.touchesLines(first, last)
	top := blk.Parent == 0
	switch blk.Kind {
	case parser.Heading:
		b.heading(i, first, last)
	case parser.ThematicBreak:
		if !active && top {
			b.rule(first)
		}
	case parser.CodeBlock:
		if top && !active && strings.EqualFold(blk.Language(), "mermaid") {
			b.rendered(first, last, "mermaid", "图表", 160)
			return
		}
		b.code(i, first, last)
	case parser.Table:
		b.orRaw(first, last, active && top, top, "table", "表格", float32(last-first)*b.em(2.4))
	case parser.MathBlock:
		b.orRaw(first, last, active, top, "math", "公式", 80)
	case parser.Frontmatter:
		b.orRaw(first, last, active, top, "meta", "文档属性", 40)
	case parser.Quote:
		if !top {
			return
		}
		if !active {
			b.rendered(first, last, "quote", "引用", float32(last-first+1)*b.em(1.7)+24)
			return
		}
		b.done = append(b.done, liveSpan{b.li.lineStart(first), b.li.lineStart(last + 1)})
		bg := b.md.QuoteBackground
		if blk.Alert != parser.NoAlert {
			bg = b.md.Alerts[blk.Alert-1].Alpha(0.08).Over(b.md.CodeBlockBackground)
		}
		b.out.panels = append(b.out.panels, livePanel{first: first, last: last, outset: b.em(0.75), bg: bg})
	case parser.Item:
		b.item(i, first)
	case parser.FootnoteDefinition:
		b.footnote(i, first)
	case parser.Paragraph:
		b.paragraph(i, first, last, active)
	}
}

func (b *liveBuild) orRaw(first, last int, active, top bool, kind, label string, height float32) {
	switch {
	case !top:
		b.done = append(b.done, liveSpan{b.li.lineStart(first), b.li.lineStart(last + 1)})
	case active:
		b.raw(first, last)
	default:
		b.rendered(first, last, kind, label, height)
	}
}

func (b *liveBuild) heading(i, first, last int) {
	h := b.md.Headings[b.d.Block(i).Level-1]
	for ln := first; ln <= last; ln++ {
		b.out.styles = append(b.out.styles, editor.LineStyle{
			Line: ln, Font: editor.Font{Family: b.spec.Font, Size: b.em(h.Size), Weight: int(h.Weight)}, LineHeight: h.LineHeight,
		})
	}
	b.inlines(i)
	if b.touchesLines(first, last) {
		return
	}
	at, text := b.li.lineStart(first), b.lineText(first)
	j := len(text) - len(strings.TrimLeft(text, " "))
	e := j
	for e < len(text) && text[e] == '#' {
		e++
	}
	if e == j || e-j > 6 {
		return
	}
	body := e
	for body < len(text) && (text[body] == ' ' || text[body] == '\t') {
		body++
	}
	b.hide(at, at+body)
	tail := strings.TrimRight(text, " \t")
	if open := strings.TrimRight(tail, "#"); len(open) < len(tail) && len(open) > body && strings.TrimRight(open, " \t") != open {
		b.hide(at+len(strings.TrimRight(open, " \t")), at+len(text))
	}
}

func (b *liveBuild) rule(line int) {
	jump, color := b.hooks.jumpLine, b.md.Rule
	b.whole(line, line, "hr", "分割线", 17, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(8, 0), s.Cursor(s.CursorPointer)).OnClick(func() {
			if jump != nil {
				jump(line)
			}
		}).Children(func() { ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(color)) })
	})
}

// code keeps code editable in its box. A fence shows only with the caret on
// it, and is the box's padding otherwise.
func (b *liveBuild) code(i, first, last int) {
	blk := b.d.Block(i)
	b.done = append(b.done, liveSpan{b.li.lineStart(first), b.li.lineStart(last + 1)})
	b.mono(first, last)
	depth := b.depth(i)
	panel := livePanel{first: first, last: last, depth: depth, bg: b.md.CodeBlockBackground, border: b.md.CodeBlockBorder}
	if depth > 0 {
		panel.outset = b.em(0.5)
	}
	b.out.panels = append(b.out.panels, panel)
	pad := b.md.CodeBlockPadding / b.md.CodeSize
	fence := func(line int) {
		if b.touchesLines(line, line) {
			return
		}
		b.hide(b.li.lineStart(line), b.li.lineEnd(b.src, line))
		b.out.styles = append(b.out.styles, editor.LineStyle{Line: line, Font: editor.Font{Family: fonts.Mono, Size: b.em(b.md.CodeSize)}, LineHeight: pad})
	}
	if blk.Fenced {
		fence(first)
		if tail := strings.TrimSpace(b.lineText(last)); last > first && !blk.Open && strings.Trim(tail, "`~") == "" {
			fence(last)
		}
	}
	if depth == 0 {
		for ln := first; ln <= last; ln++ {
			b.out.inlays = append(b.out.inlays, editor.Inlay{Offset: b.li.lineStart(ln), Text: codeIndent})
		}
	}
}

func (b *liveBuild) item(i, first int) {
	blk := b.d.Block(i)
	list := b.d.Block(blk.Parent)
	at := b.li.lineStart(first)
	if strings.TrimSpace(b.src[at:blk.Start]) != "" {
		return
	}
	text := b.src[blk.Start:b.li.lineEnd(b.src, first)]
	n := matchItemPrefix(text)
	if n == 0 {
		return
	}
	depth := b.depth(i)
	b.swap(at, blk.Start+n, indentSpaces(depth), s.Color{})
	if blk.Task != parser.NoTask {
		if end := matchTaskPrefix(text); end > n {
			b.task(i, blk.Start+n, blk.Start+end)
			return
		}
	}
	mark := liveMark{at: at, depth: depth}
	if list.Ordered {
		mark.text, mark.end = strings.TrimSpace(text[:n]), true
	} else {
		mark.text = [...]string{"•", "◦", "▪"}[min(depth-1, 2)]
	}
	b.out.marks = append(b.out.marks, mark)
}

// matchItemPrefix returns the length of a list marker and the space after it.
func matchItemPrefix(text string) int {
	if n := matchBulletPrefix(text); n > 0 {
		return n
	}
	j := 0
	for j < len(text) && j < 9 && text[j] >= '0' && text[j] <= '9' {
		j++
	}
	if j == 0 || j+1 >= len(text) || (text[j] != '.' && text[j] != ')') || (text[j+1] != ' ' && text[j+1] != '\t') {
		return 0
	}
	return j + 2
}

func (b *liveBuild) task(i, start, end int) {
	checked := b.d.Block(i).Task == parser.Checked
	label := "未完成"
	if checked {
		label = "已完成"
	}
	toggle, md := b.hooks.toggleTask, b.md
	size, indent, row := b.em(0.95), b.em(b.md.ListIndent), b.em(b.md.LineHeight)
	b.out.replaces = append(b.out.replaces, editor.Replacement{
		Start: start, End: end, Width: 1, Interactive: true, Label: label,
		Content: func(e ui.Element, rep editor.Replacement) {
			// One DIP wide, so that wrapped rows hang on the spaces before
			// it. The box sits over those spaces.
			e.Style(s.Overflow(s.Visible), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				box := ui.Box().Style(s.Position(s.Absolute), s.Left(-indent), s.Top((row-size)/2), s.Width(size), s.Height(size),
					s.Radius(max(3, size/5)), s.Cursor(s.CursorPointer)).KeepFocus().Label(label).
					Role(ui.RoleCheckBox).Checked(func() bool { return checked })
				if checked {
					box.Style(s.Background(md.Checkbox))
				} else {
					box.Style(s.BorderWidth(1.5), s.BorderColor(md.Muted))
				}
				box.OnClick(func() {
					if toggle != nil {
						toggle(rep.Start, rep.End, checked)
					}
				})
				box.Draw(func(p *ui.Painter, r ui.Rect) {
					if !checked {
						return
					}
					var path ui.Path
					path.MoveTo(r.X+r.W*0.25, r.Y+r.H*0.52)
					path.LineTo(r.X+r.W*0.43, r.Y+r.H*0.7)
					path.LineTo(r.X+r.W*0.76, r.Y+r.H*0.32)
					p.StrokePath(&path, max(1.5, r.W/9), s.RGB(255, 255, 255))
				})
			})
		},
	})
	if checked {
		if k := i + 1; k < b.d.Block(i).Next && b.d.Block(k).Kind == parser.Paragraph {
			to := b.li.lineEnd(b.src, b.li.lineOf(b.d.Block(k).End-1))
			b.out.tokens = append(b.out.tokens, editor.SemanticToken{Start: end, End: to, Kind: editor.TokenComment})
			b.out.strikes = append(b.out.strikes, liveSpan{end, to})
		}
	}
}

func (b *liveBuild) footnote(i, first int) {
	at := b.li.lineStart(first)
	text := b.lineText(first)
	n := strings.Index(text, "]:")
	if n < 0 || b.touches(at, at+n+2) {
		return
	}
	n += 2
	for n < len(text) && text[n] == ' ' {
		n++
	}
	b.swap(at, at+n, "["+b.d.Block(i).Label()+"]  ", b.md.Muted)
}

func (b *liveBuild) paragraph(i, first, last int, active bool) {
	if ins := b.d.Inlines(i); !active && b.d.Block(i).Parent == 0 {
		if img, ok := standaloneImage(ins); ok && !img.Pending && img.Dest != "" {
			show, dest, alt := b.hooks.showImage, img.Dest, img.Text
			b.whole(first, last, "img", alt, 120, func() {
				if show != nil {
					show(dest, alt, first)
				}
			})
			return
		}
	}
	if depth := b.depth(i); depth > 0 {
		for ln := first; ln <= last; ln++ {
			at, text := b.li.lineStart(ln), b.lineText(ln)
			if lead := len(text) - len(strings.TrimLeft(text, " \t")); lead > 0 && at >= b.d.Block(i).Start || lead > 0 && ln == first && at+lead == b.d.Block(i).Start {
				b.swap(at, at+lead, indentSpaces(depth), s.Color{})
			}
		}
	}
	b.inlines(i)
}

func (b *liveBuild) inlines(i int) {
	blk := b.d.Block(i)
	ins := b.d.Inlines(i)
	var opaque []liveSpan
	for _, in := range ins {
		if in.Start < 0 || in.End > len(b.src) || in.Start >= in.End {
			continue
		}
		if in.Kind == parser.Code || in.Kind == parser.Math {
			opaque = append(opaque, liveSpan{in.Start, in.End})
		}
		b.inline(in)
	}
	start, end := max(blk.Start, 0), min(blk.End, len(b.src))
	free := func(from, to int) bool {
		for _, sp := range opaque {
			if from < sp.end && to > sp.start {
				return false
			}
		}
		return true
	}
	seg := b.src[start:end]
	for _, m := range markPattern.FindAllStringSubmatchIndex(seg, -1) {
		from, to := start+m[0], start+m[1]
		if !free(from, to) {
			continue
		}
		b.out.pills = append(b.out.pills, livePill{liveSpan: liveSpan{start + m[2], start + m[3]}})
		if !b.touches(from, to) {
			b.hide(from, from+2)
			b.hide(to-2, to)
		}
	}
	for _, m := range wikiPattern.FindAllStringSubmatchIndex(seg, -1) {
		from, to := start+m[0], start+m[1]
		if !free(from, to) {
			continue
		}
		b.out.tokens = append(b.out.tokens, editor.SemanticToken{Start: from, End: to, Kind: editor.TokenLink})
		if b.touches(from, to) {
			continue
		}
		label := start + m[2]
		if m[6] >= 0 {
			label = start + m[6]
		}
		b.hide(from, label)
		b.hide(to-2, to)
	}
	b.autospace(ins)
}

func (b *liveBuild) inline(in parser.Inline) {
	seg := b.src[in.Start:in.End]
	shown := b.touches(in.Start, in.End)
	wrap := func(n int) {
		if !shown {
			b.hide(in.Start, in.Start+n)
			b.hide(in.End-n, in.End)
		}
	}
	switch in.Kind {
	case parser.Strong:
		if len(seg) >= 4 && (strings.HasPrefix(seg, "**") && strings.HasSuffix(seg, "**") || strings.HasPrefix(seg, "__") && strings.HasSuffix(seg, "__")) {
			wrap(2)
		}
	case parser.Emphasis:
		if len(seg) >= 2 && (seg[0] == '*' || seg[0] == '_') && seg[len(seg)-1] == seg[0] {
			wrap(1)
		}
	case parser.Strikethrough:
		n := 1
		if strings.HasPrefix(seg, "~~") && strings.HasSuffix(seg, "~~") && len(seg) >= 4 {
			n = 2
		}
		wrap(n)
		b.out.strikes = append(b.out.strikes, liveSpan{in.Start + n, in.End - n})
		b.out.tokens = append(b.out.tokens, editor.SemanticToken{Start: in.Start, End: in.End, Kind: editor.TokenText})
	case parser.Code:
		n := len(seg) - len(strings.TrimLeft(seg, "`"))
		if n == 0 || len(seg) <= 2*n || strings.Trim(seg[len(seg)-n:], "`") != "" {
			return
		}
		b.out.tokens = append(b.out.tokens, editor.SemanticToken{Start: in.Start, End: in.End, Kind: tokenInlineCode})
		b.out.pills = append(b.out.pills, livePill{liveSpan: liveSpan{in.Start, in.End}, code: true})
		if !shown {
			b.swap(in.Start, in.Start+n, padSpace, s.Color{})
			b.swap(in.End-n, in.End, padSpace, s.Color{})
		}
	case parser.Link:
		if in.Auto || seg[0] != '[' || seg[len(seg)-1] != ')' || shown {
			return
		}
		if mid := findLinkLabelEnd(seg); mid > 0 && mid+1 < len(seg) && seg[mid+1] == '(' {
			b.hide(in.Start, in.Start+1)
			b.hide(in.Start+mid, in.End)
		}
	case parser.FootnoteRef:
		if !shown {
			b.swap(in.Start, in.End, "["+in.Text+"]", b.md.Link)
		}
	case parser.Math:
		if !shown {
			b.math(in)
		}
	}
}

func (b *liveBuild) math(in parser.Inline) {
	if b.hooks.inlineMath == nil || strings.Contains(b.src[in.Start:in.End], "\n") {
		return
	}
	obj, ok := b.hooks.inlineMath(in.Text, b.md.FontSize)
	if !ok || obj.Draw == nil {
		return
	}
	font, size := b.spec.Font, b.md.FontSize
	b.out.replaces = append(b.out.replaces, editor.Replacement{
		Start: in.Start, End: in.End, Width: obj.Width + 2, Label: in.Text,
		Content: func(e ui.Element, _ editor.Replacement) {
			base := ui.Current().ShapeText("x", s.Of(s.Font(font), s.FontSize(size)), 0)
			e.Style(s.Overflow(s.Visible)).Draw(func(p *ui.Painter, r ui.Rect) {
				y := r.Y + (r.H+size*0.72)/2
				if len(base.Lines) > 0 {
					y = r.Y + (r.H+base.Lines[0].Ascent-base.Lines[0].Descent)/2
				}
				obj.Draw(p, ui.Rect{X: r.X + 1, Y: y - obj.Height, W: obj.Width, H: obj.Height + obj.Depth})
			})
		},
	})
}

// autospace opens a thin gap between Han characters and Latin letters or
// digits. It is layout alone: the text keeps its bytes.
func (b *liveBuild) autospace(ins []parser.Inline) {
	var prev rune
	for _, in := range ins {
		if in.Kind != parser.Text {
			if in.Kind == parser.Code || in.Kind == parser.Math || in.Kind == parser.LineBreak || in.Kind == parser.SoftBreak {
				prev = 0
			}
			continue
		}
		if in.Start < 0 || in.End > len(b.src) || in.Start >= in.End {
			continue
		}
		for off := in.Start; off < in.End; {
			c, n := utf8.DecodeRuneInString(b.src[off:in.End])
			if wantsSpace(prev, c) {
				b.out.inlays = append(b.out.inlays, editor.Inlay{Offset: off, Text: thinSpace})
			}
			prev = c
			off += n
		}
	}
}

func wantsSpace(a, c rune) bool {
	latin := func(r rune) bool {
		return r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9'
	}
	return unicode.Is(unicode.Han, a) && latin(c) || latin(a) && unicode.Is(unicode.Han, c)
}
