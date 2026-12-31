package reader

import (
	"sort"
	"strings"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown/parser"

	"mdreader/internal/fonts"
	"mdreader/internal/mdview"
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

type livePreviewState struct {
	mode       Mode
	themeName  string
	zoom       float32
	cursorLine int
	src        string
	ready      bool
	styles     []editor.LineStyle
	replaces   []editor.Replacement
	blocks     []editor.Block
}

type liveHooks struct {
	toggleTask  func(start, end int, checked bool)
	jumpLine    func(line int)
	showImage   func(dest, alt string, line int)
	showMermaid func(code string, line int)
	showTable   func(src string, line int)
}

func (r *Reader) applyEditorMode(spec theme.Spec, zoom float32) {
	if r.edit == nil || r.edit.st == nil {
		return
	}
	if zoom <= 0 {
		zoom = 1
	}
	st := r.edit.st
	if r.edit.mode == ModeSource {
		st.ReadOnly = true
		st.LineNumbers = editor.LineNumbersOn
		st.SoftWrap = true
		st.Font = editor.Font{Family: fonts.Mono, Size: theme.SizePanel}
		st.LineHeight = 1.5
		st.Label = "源码编辑器"
		st.NoScrollbars = true
		st.NoScrollPastEnd = true
		st.GutterPadding = 0
		st.Theme = nil
		r.clearLivePreview()
		return
	}
	st.ReadOnly = false
	st.LineNumbers = editor.LineNumbersOff
	st.SoftWrap = true
	st.Font = editor.Font{Family: spec.Font, Size: theme.SizeBody * zoom}
	st.LineHeight = 1.7
	st.Label = "编辑器"
	st.NoScrollbars = true
	st.NoScrollPastEnd = true
	st.GutterPadding = 0
	st.Theme = proseEditorTheme(spec)
	r.syncLivePreview(spec, zoom)
}

func proseEditorTheme(spec theme.Spec) *editor.Theme {
	th := editor.DefaultTheme(spec.UI)
	th.Background = spec.Page
	th.Transparent = true
	th.Text = spec.Text
	th.Cursor = spec.Link
	th.Tokens[editor.TokenHeading].Color = spec.Heading
	th.Tokens[editor.TokenStrong].Color = spec.Heading
	th.Tokens[editor.TokenLink].Color = spec.Link
	th.Tokens[editor.TokenCode].Color = spec.Text
	return th
}

func (r *Reader) clearLivePreview() {
	if r.edit == nil || r.edit.st == nil {
		return
	}
	if r.edit.live != nil && r.edit.live.ready && r.edit.live.mode == ModeSource {
		return
	}
	r.edit.st.SetLineStyles(nil)
	r.edit.st.SetReplacements(nil)
	r.edit.st.SetBlocks(nil)
	r.edit.live = &livePreviewState{
		mode:  ModeSource,
		ready: true,
	}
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
	if zoom <= 0 {
		zoom = 1
	}
	src := st.Buffer.String()
	cursorLine := st.CursorPos().Line
	themeName := string(spec.Name)
	if prev := r.edit.live; prev != nil && prev.ready &&
		prev.mode == ModeEdit &&
		prev.themeName == themeName &&
		prev.zoom == zoom &&
		prev.cursorLine == cursorLine &&
		prev.src == src {
		return
	}
	dir := r.imageDir()
	jumpLine := func(line int) {
		if r.edit != nil && r.edit.st != nil {
			r.edit.st.GoTo(editor.Pos{Line: line})
			if r.edit.edView.Valid() {
				r.edit.edView.Focus()
			}
		}
	}
	hooks := liveHooks{
		toggleTask: func(start, end int, checked bool) {
			r.toggleTaskAt(start, end, checked)
		},
		jumpLine: jumpLine,
		showImage: func(dest, alt string, line int) {
			r.liveImageBlock(dest, alt, dir, line, jumpLine)
		},
		showMermaid: func(code string, line int) {
			r.liveMermaidBlock(code, spec, zoom, line, jumpLine)
		},
		showTable: func(tblSrc string, line int) {
			r.liveTableBlock(tblSrc, spec, zoom, line, jumpLine)
		},
	}
	data := buildLivePreview(src, cursorLine, spec, zoom, hooks)
	st.SetLineStyles(data.styles)
	st.SetReplacements(data.replaces)
	st.SetBlocks(data.blocks)
	r.edit.live = &livePreviewState{
		mode:       ModeEdit,
		themeName:  themeName,
		zoom:       zoom,
		cursorLine: cursorLine,
		src:        src,
		ready:      true,
		styles:     data.styles,
		replaces:   data.replaces,
		blocks:     data.blocks,
	}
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

func (r *Reader) liveMermaidBlock(code string, spec theme.Spec, zoom float32, line int, jumpLine func(int)) {
	ui.Column().
		Style(s.Width(s.Fill), s.Padding(8, 0), s.Align(s.Center), s.Cursor(s.CursorPointer)).
		OnClick(func() {
			if jumpLine != nil {
				jumpLine(line)
			}
		}).
		Children(func() {
			r.showDiagramWith(code, spec, zoom)
		})
}

func (r *Reader) liveTableBlock(tblSrc string, spec theme.Spec, zoom float32, line int, jumpLine func(int)) {
	md := *spec.Markdown
	md.FontSize = theme.SizeBody * zoom
	md.LineHeight = 1.6
	o := &mdview.Options{
		Theme:      &md,
		Extensions: parser.Default | parser.ExtDollarMath | parser.ExtFrontmatter,
		OnLink:     func(string) bool { return true },
	}
	ui.Column().
		Style(s.Width(s.Fill), s.Padding(6, 0), s.Cursor(s.CursorPointer)).
		OnClick(func() {
			if jumpLine != nil {
				jumpLine(line)
			}
		}).
		Children(func() {
			mdview.View(tblSrc, o)
		})
}

type livePreviewData struct {
	styles   []editor.LineStyle
	replaces []editor.Replacement
	blocks   []editor.Block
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

func headingScale(level int, zoom float32) (size float32, weight int, lineHeight float32) {
	if zoom <= 0 {
		zoom = 1
	}
	switch level {
	case 1:
		return theme.SizeH1 * zoom, 700, 1.25
	case 2:
		return theme.SizeH2 * zoom, 650, 1.3
	case 3:
		return theme.SizeH3 * zoom, 600, 1.4
	case 4:
		return theme.SizeH4 * zoom, 600, 1.5
	case 5:
		return theme.SizeH5 * zoom, 600, 1.5
	default:
		return theme.SizeH6 * zoom, 600, 1.5
	}
}

func buildLivePreview(src string, cursorLine int, spec theme.Spec, zoom float32, hooks liveHooks) livePreviewData {
	var out livePreviewData
	if src == "" {
		return out
	}
	if zoom <= 0 {
		zoom = 1
	}
	base := theme.SizeBody * zoom
	li := newLineIndex(src)
	d := parseDoc(src)
	n := len(src)

	clamp := func(start, end int) (int, int, bool) {
		if start < 0 {
			start = 0
		}
		if end > n {
			end = n
		}
		if start >= end {
			return 0, 0, false
		}
		return start, end, true
	}
	hide := func(start, end int) {
		if a, b, ok := clamp(start, end); ok {
			out.replaces = append(out.replaces, editor.Replacement{Start: a, End: b})
		}
	}
	inActive := func(start, end int) bool {
		if start > end {
			end = start
		}
		sLine := li.lineOf(start)
		eOff := end
		if eOff > start && eOff <= n && src[eOff-1] == '\n' {
			eOff--
		}
		eLine := li.lineOf(eOff)
		return cursorLine >= sLine && cursorLine <= eLine
	}

	// Track block ranges replaced wholesale so we don't also emit inline replacements inside them.
	type span struct{ start, end int }
	var blocked []span
	insideBlocked := func(off int) bool {
		for _, sp := range blocked {
			if off >= sp.start && off < sp.end {
				return true
			}
		}
		return false
	}

	for i := 1; i < d.Len(); i++ {
		b := d.Block(i)
		bStart, bEnd, ok := clamp(b.Start, b.End)
		if !ok {
			continue
		}
		if insideBlocked(bStart) {
			continue
		}
		sLine := li.lineOf(bStart)
		eOff := bEnd
		if eOff > bStart && src[eOff-1] == '\n' {
			eOff--
		}
		eLine := li.lineOf(eOff)

		switch b.Kind {
		case parser.Heading:
			sz, wt, lh := headingScale(b.Level, zoom)
			for ln := sLine; ln <= eLine; ln++ {
				out.styles = append(out.styles, editor.LineStyle{
					Line:       ln,
					Font:       editor.Font{Family: spec.Font, Size: sz, Weight: wt},
					LineHeight: lh,
				})
			}
			if !inActive(bStart, bEnd) {
				lStart := li.lineStart(sLine)
				lEnd := li.lineEnd(src, sLine)
				lineText := src[lStart:lEnd]
				// Leading ATX marker: optional <=3 spaces, 1-6 '#', then spaces/tabs.
				j := 0
				for j < len(lineText) && lineText[j] == ' ' && j < 3 {
					j++
				}
				h := j
				for h < len(lineText) && lineText[h] == '#' {
					h++
				}
				if h > j && h-j <= 6 {
					sp := h
					for sp < len(lineText) && (lineText[sp] == ' ' || lineText[sp] == '\t') {
						sp++
					}
					hide(lStart+j, lStart+sp)
					// Optional closing hashes: spaces/tabs + '#'+ + optional trailing spaces/tabs.
					k := len(lineText)
					for k > sp && (lineText[k-1] == ' ' || lineText[k-1] == '\t') {
						k--
					}
					tEnd := k
					for k > sp && lineText[k-1] == '#' {
						k--
					}
					if k < tEnd && k > sp && (lineText[k-1] == ' ' || lineText[k-1] == '\t') {
						for k > sp && (lineText[k-1] == ' ' || lineText[k-1] == '\t') {
							k--
						}
						hide(lStart+k, lEnd)
					}
				}
				addInlineReplacements(src, d.Inlines(i), hide)
			}

		case parser.ThematicBreak:
			if !inActive(bStart, bEnd) {
				lStart := li.lineStart(sLine)
				lEnd := li.lineEnd(src, eLine)
				hide(lStart, lEnd)
				blocked = append(blocked, span{lStart, lEnd})
				lineNum := sLine
				jumpLine := hooks.jumpLine
				out.blocks = append(out.blocks, editor.Block{
					Line:        lineNum,
					Height:      17,
					Interactive: true,
					Label:       "分割线",
					Key:         "hr:" + itoa(lineNum),
					Content: func(e ui.Element, _ editor.Block) {
						e.Style(s.Padding(8, 0), s.Cursor(s.CursorPointer)).
							OnClick(func() {
								if jumpLine != nil {
									jumpLine(lineNum)
								}
							}).
							Children(func() {
								ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(spec.Hairline))
							})
					},
				})
			}

		case parser.CodeBlock:
			if b.Fenced && strings.EqualFold(strings.TrimSpace(b.Language()), "mermaid") && !inActive(bStart, bEnd) {
				code := strings.TrimRight(d.Lines(i), "\r\n")
				lStart := li.lineStart(sLine)
				lEnd := li.lineEnd(src, eLine)
				hide(lStart, lEnd)
				blocked = append(blocked, span{lStart, lEnd})
				lineNum := sLine
				showMermaid := hooks.showMermaid
				out.blocks = append(out.blocks, editor.Block{
					Line:        lineNum,
					Height:      120,
					Interactive: true,
					Label:       "图表",
					Key:         "mermaid:" + itoa(lineNum) + ":" + code,
					Content: func(e ui.Element, _ editor.Block) {
						e.Style(s.Width(s.Fill)).Children(func() {
							if showMermaid != nil {
								showMermaid(code, lineNum)
							}
						})
					},
				})
			}

		case parser.Table:
			if !inActive(bStart, bEnd) {
				tblSrc := src[bStart:bEnd]
				lStart := li.lineStart(sLine)
				lEnd := li.lineEnd(src, eLine)
				hide(lStart, lEnd)
				blocked = append(blocked, span{lStart, lEnd})
				lineNum := sLine
				showTable := hooks.showTable
				out.blocks = append(out.blocks, editor.Block{
					Line:        lineNum,
					Height:      96,
					Interactive: true,
					Label:       "表格",
					Key:         "table:" + itoa(lineNum) + ":" + tblSrc,
					Content: func(e ui.Element, _ editor.Block) {
						e.Style(s.Width(s.Fill)).Children(func() {
							if showTable != nil {
								showTable(tblSrc, lineNum)
							}
						})
					},
				})
			}

		case parser.Item:
			lStart := li.lineStart(sLine)
			lEnd := li.lineEnd(src, sLine)
			lineText := src[lStart:lEnd]
			j := 0
			for j < len(lineText) && (lineText[j] == ' ' || lineText[j] == '\t') {
				j++
			}
			if b.Task == parser.Unchecked || b.Task == parser.Checked {
				// Match marker (-, *, + or 1.) + whitespace + [ ]/[x]/[X] + optional single space.
				if mEnd := matchTaskPrefix(lineText[j:]); mEnd > 0 {
					checked := b.Task == parser.Checked
					rStart, rEnd := lStart+j, lStart+j+mEnd
					toggle := hooks.toggleTask
					label := "未完成"
					if checked {
						label = "已完成"
					}
					width := base * 1.4
					out.replaces = append(out.replaces, editor.Replacement{
						Start:       rStart,
						End:         rEnd,
						Width:       width,
						Interactive: true,
						Label:       label,
						Content: func(e ui.Element, rep editor.Replacement) {
							bg := s.Transparent
							border := spec.Muted
							if checked {
								bg = spec.Link
								border = spec.Link
							}
							e.Style(s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer)).
								KeepFocus().
								OnClick(func() {
									if toggle != nil {
										toggle(rep.Start, rep.End, checked)
									}
								}).
								Children(func() {
									ui.Box().Style(
										s.Width(14), s.Height(14), s.Radius(3),
										s.BorderWidth(1.5), s.BorderColor(border),
										s.Background(bg),
										s.Align(s.Center), s.Justify(s.Center),
									).Children(func() {
										if checked {
											ui.Text("✓").Style(s.FontSize(10), s.TextColor(spec.Page), s.FontWeight(700))
										}
									})
								})
						},
					})
				}
			} else if b.Parent > 0 && d.Block(b.Parent).Kind == parser.List && !d.Block(b.Parent).Ordered {
				if !inActive(lStart, lEnd) {
					if mEnd := matchBulletPrefix(lineText[j:]); mEnd > 0 {
						out.replaces = append(out.replaces, editor.Replacement{
							Start: lStart + j,
							End:   lStart + j + mEnd,
							Text:  "• ",
							Color: spec.Muted,
						})
					}
				}
			}

		case parser.Paragraph:
			if !inActive(bStart, bEnd) {
				ins := d.Inlines(i)
				if img, ok := standaloneImage(ins); ok && !img.Pending && img.Dest != "" {
					lStart := li.lineStart(sLine)
					lEnd := li.lineEnd(src, eLine)
					hide(lStart, lEnd)
					blocked = append(blocked, span{lStart, lEnd})
					lineNum := sLine
					dest, alt := img.Dest, img.Text
					showImage := hooks.showImage
					out.blocks = append(out.blocks, editor.Block{
						Line:        lineNum,
						Height:      120,
						Interactive: true,
						Label:       alt,
						Key:         "img:" + itoa(lineNum) + ":" + dest,
						Content: func(e ui.Element, _ editor.Block) {
							e.Style(s.Width(s.Fill)).Children(func() {
								if showImage != nil {
									showImage(dest, alt, lineNum)
								}
							})
						},
					})
					continue
				}
				addInlineReplacements(src, ins, hide)
			}
		}
	}

	out.styles = sanitizeLineStyles(out.styles)
	out.replaces = sanitizeReplacements(out.replaces, n)
	out.blocks = sanitizeBlocks(out.blocks)
	return out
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

func addInlineReplacements(src string, ins []parser.Inline, hide func(start, end int)) {
	n := len(src)
	for _, in := range ins {
		if in.Start < 0 || in.End > n || in.Start >= in.End {
			continue
		}
		seg := src[in.Start:in.End]
		switch in.Kind {
		case parser.Strong:
			if len(seg) >= 4 && ((strings.HasPrefix(seg, "**") && strings.HasSuffix(seg, "**")) ||
				(strings.HasPrefix(seg, "__") && strings.HasSuffix(seg, "__"))) {
				hide(in.Start, in.Start+2)
				hide(in.End-2, in.End)
			}
		case parser.Emphasis:
			if len(seg) >= 2 && ((seg[0] == '*' && seg[len(seg)-1] == '*') ||
				(seg[0] == '_' && seg[len(seg)-1] == '_')) {
				hide(in.Start, in.Start+1)
				hide(in.End-1, in.End)
			}
		case parser.Strikethrough:
			if len(seg) >= 4 && strings.HasPrefix(seg, "~~") && strings.HasSuffix(seg, "~~") {
				hide(in.Start, in.Start+2)
				hide(in.End-2, in.End)
			}
		case parser.Code:
			open := 0
			for open < len(seg) && seg[open] == '`' {
				open++
			}
			close := 0
			for close < len(seg) && seg[len(seg)-1-close] == '`' {
				close++
			}
			if open > 0 && close == open && len(seg) > open+close {
				hide(in.Start, in.Start+open)
				hide(in.End-close, in.End)
			}
		case parser.Link:
			if in.Auto || seg[0] != '[' || seg[len(seg)-1] != ')' {
				continue
			}
			mid := findLinkLabelEnd(seg)
			if mid > 0 && mid+1 < len(seg) && seg[mid+1] == '(' {
				hide(in.Start, in.Start+1)
				hide(in.Start+mid, in.End)
			}
		}
	}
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
	sort.SliceStable(in, func(i, j int) bool { return in[i].Line < in[j].Line })
	out := make([]editor.Block, 0, len(in))
	for _, b := range in {
		if b.Line < 0 {
			continue
		}
		if len(out) > 0 && out[len(out)-1].Line == b.Line {
			continue
		}
		out = append(out, b)
	}
	return out
}
