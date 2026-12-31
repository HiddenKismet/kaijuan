package mdview

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"
)

func asciiHasPrefixFold(s, prefix string) bool {
	if len(s) < len(prefix) {
		return false
	}
	for i := 0; i < len(prefix); i++ {
		a, b := s[i], prefix[i]
		if a >= 'A' && a <= 'Z' {
			a += 'a' - 'A'
		}
		if b >= 'A' && b <= 'Z' {
			b += 'a' - 'A'
		}
		if a != b {
			return false
		}
	}
	return true
}

func tagNameEnd(s string, i int) bool {
	if i >= len(s) {
		return true
	}
	c := s[i]
	return c == '>' || c == '/' || c == ' ' || c == '\t' || c == '\n' || c == '\r'
}

func detailsOpenAt(src string, i int) bool {
	if i < 0 || i+8 > len(src) {
		return false
	}
	return asciiHasPrefixFold(src[i:], "<details") && tagNameEnd(src, i+8)
}

func detailsCloseAt(src string, i int) bool {
	if i < 0 || i+9 > len(src) {
		return false
	}
	return asciiHasPrefixFold(src[i:], "</details") && tagNameEnd(src, i+9)
}

func (st *viewState) ensureDetails() {
	src := st.doc.Source()
	if st.detAt != nil && st.detSrc == src {
		return
	}
	st.detSrc = src
	st.detAt = map[int]int{}
	st.detIn = map[int]bool{}
	d := st.doc
	openAt := map[int]int{}
	for i := 1; i < d.Len(); i++ {
		b := d.Block(i)
		if b.Kind == parser.HTMLBlock && detailsOpenAt(src, b.Start) {
			openAt[b.Start] = i
		}
	}
	type frame struct{ start, block int }
	var stack []frame
	for bi := 1; bi < d.Len(); bi++ {
		blk := d.Block(bi)
		if blk.Kind != parser.HTMLBlock {
			continue
		}
		for i := blk.Start; i < blk.End && i < len(src); {
			if detailsOpenAt(src, i) {
				if b, ok := openAt[i]; ok {
					stack = append(stack, frame{i, b})
				} else {
					stack = append(stack, frame{i, 0})
				}
				i += 8
				continue
			}
			if detailsCloseAt(src, i) && len(stack) > 0 {
				gt := strings.IndexByte(src[i:], '>')
				if gt < 0 {
					break
				}
				i += gt + 1
				top := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				if top.block == 0 {
					continue
				}
				end := top.block
				for j := top.block; j < d.Len(); j++ {
					if d.Block(j).Start >= i {
						break
					}
					end = j
				}
				st.detAt[top.block] = end
				for j := top.block + 1; j <= end; j++ {
					st.detIn[j] = true
				}
				continue
			}
			_, n := utf8.DecodeRuneInString(src[i:])
			if n < 1 {
				n = 1
			}
			i += n
		}
	}
}

func detailsRange(d *parser.Document, start int) (end int, ok bool) {
	return scanDetailsRange(d, start)
}

func scanDetailsRange(d *parser.Document, start int) (end int, ok bool) {
	src := d.Source()
	b := d.Block(start)
	if b.Kind != parser.HTMLBlock || !detailsOpenAt(src, b.Start) {
		return 0, false
	}
	depth := 0
	i := b.Start
	parent := b.Parent
	limit := b.End
	for j := start; j < d.Block(parent).Next; j = d.Block(j).Next {
		if d.Block(j).End > limit {
			limit = d.Block(j).End
		}
	}
	for i < limit {
		if codeContains(d, i) {
			i++
			continue
		}
		if detailsOpenAt(src, i) {
			depth++
			i += 8
			continue
		}
		if detailsCloseAt(src, i) {
			depth--
			gt := strings.IndexByte(src[i:], '>')
			if gt < 0 {
				return 0, false
			}
			i += gt + 1
			if depth == 0 {
				end = start
				for j := start; j < d.Block(parent).Next; j = d.Block(j).Next {
					if d.Block(j).Start >= i {
						break
					}
					end = j
				}
				return end, true
			}
			continue
		}
		_, n := utf8.DecodeRuneInString(src[i:])
		if n < 1 {
			n = 1
		}
		i += n
	}
	return 0, false
}

func codeContains(d *parser.Document, i int) bool {
	for b := 1; b < d.Len(); b++ {
		blk := d.Block(b)
		if blk.Kind == parser.CodeBlock && i >= blk.Start && i < blk.End {
			return true
		}
	}
	return false
}

func (st *viewState) insideDetails(parent, j int) bool {
	st.ensureDetails()
	if parent > 0 && st.doc.Block(parent).Kind == parser.FootnoteDefinition {
		return false
	}
	return st.detIn[j]
}

func detailsOpenAttr(src string) bool {
	n := 8
	if n > len(src) {
		return false
	}
	rest := src[n:]
	gt := strings.IndexByte(rest, '>')
	if gt < 0 {
		return false
	}
	attrs := rest[:gt]
	for i := 0; i < len(attrs); i++ {
		if asciiHasPrefixFold(attrs[i:], "open") {
			if i == 0 || attrs[i-1] == ' ' || attrs[i-1] == '\t' || attrs[i-1] == '\n' {
				return true
			}
		}
	}
	return false
}

func detailsSummary(src string) (sum, body string) {
	sum = "详情"
	a := indexFold(src, "<summary")
	if a < 0 {
		if i := strings.IndexByte(src, '>'); i >= 0 {
			body = strings.TrimSpace(src[i+1:])
			if j := lastIndexFold(body, "</details>"); j >= 0 {
				body = strings.TrimSpace(body[:j])
			}
		}
		return sum, body
	}
	gt := strings.IndexByte(src[a:], '>')
	if gt < 0 {
		return sum, src
	}
	inner := a + gt + 1
	b := indexFold(src[inner:], "</summary>")
	if b < 0 {
		return sum, src
	}
	sum = strings.TrimSpace(stripSimpleTags(src[inner : inner+b]))
	if sum == "" {
		sum = "详情"
	}
	body = strings.TrimSpace(src[inner+b+10:])
	if i := lastIndexFold(body, "</details>"); i >= 0 {
		body = strings.TrimSpace(body[:i])
	}
	return sum, body
}

func indexFold(s, sub string) int {
	n := len(sub)
	for i := 0; i+n <= len(s); i++ {
		if asciiHasPrefixFold(s[i:], sub) {
			return i
		}
	}
	return -1
}

func lastIndexFold(s, sub string) int {
	n := len(sub)
	for i := len(s) - n; i >= 0; i-- {
		if asciiHasPrefixFold(s[i:], sub) {
			return i
		}
	}
	return -1
}

func stripSimpleTags(s string) string {
	var b strings.Builder
	in := false
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '<':
			in = true
		case '>':
			in = false
		default:
			if !in {
				b.WriteByte(s[i])
			}
		}
	}
	return b.String()
}

func (st *viewState) details(c *ui.Context, r *blockRow) {
	th := &st.th
	src := st.doc.Source()
	b := st.doc.Block(r.i)
	st.ensureDetails()
	end, ok := st.detAt[r.i]
	raw := src[b.Start:b.End]
	if ok {
		raw = src[b.Start:st.doc.Block(end).End]
	}
	sum, body := detailsSummary(raw)
	r.innerAt = -1
	if body != "" {
		if i := strings.Index(raw, body); i >= 0 {
			r.innerAt = b.Start + i
		}
	}
	if r.number == nil {
		r.number = ui.NewSignal(0)
		if detailsOpenAttr(src[b.Start:]) {
			r.number.Set(1)
		}
	}
	open := func() bool { return r.number.Get() == 1 }
	if r.number.Peek() != 1 {
		r.inner = nil
	}
	ui.Column().Style(style.Width(style.Fill), style.Padding(4, 0), style.Gap(6)).Children(func() {
		ui.Box().Style(style.Width(style.Fill), style.Cursor(style.CursorPointer), style.Padding(2, 0)).
			OnClick(func() {
				if r.number.Peek() == 1 {
					r.number.Set(0)
				} else {
					r.number.Set(1)
				}
			}).
			Children(func() {
				ui.Row().Style(style.Align(style.Center), style.Gap(8)).Children(func() {
					ui.Text(func() string {
						if open() {
							return "▾"
						}
						return "▸"
					}).Style(style.TextColor(th.Muted), style.FontSize(th.em(0.9)))
					ui.Text(sum).Style(style.FontSize(th.FontSize), style.TextColor(th.Text))
				})
			})
		ui.Show(open, func() {
			if strings.TrimSpace(body) == "" {
				return
			}
			inner := body
			if !strings.HasSuffix(inner, "\n") {
				inner += "\n"
			}
			if tail := st.definitionTail(); tail != "" {
				inner += "\n" + tail
			}
			anchor := st.o.OnAnchor
			if anchor == nil {
				anchor = st.scrollToAnchor
			}
			note := st.o.OnNote
			if note == nil {
				note = st.openNoteLabel
			}
			r.inner = View(inner, &Options{
				Theme:              &st.th,
				Extensions:         st.o.Extensions,
				OnLink:             st.o.OnLink,
				OnLinkNewTab:       st.o.OnLinkNewTab,
				LinkMenu:           st.o.LinkMenu,
				OnAnchor:           anchor,
				OnNote:             note,
				hideNotes:          true,
				LoadImage:          st.o.LoadImage,
				OnImage:            st.o.OnImage,
				Math:               st.o.Math,
				InlineMath:         st.o.InlineMath,
				HTML:               st.o.HTML,
				Code:               st.o.Code,
				CodeBlock:          st.o.CodeBlock,
				WrapCode:           st.o.WrapCode,
				PreserveLineBreaks: st.o.PreserveLineBreaks,
				ShareSelection:     true,
			})
		})
	})
	_ = c
}

func (st *viewState) definitionTail() string {
	src := st.doc.Source()
	if st.defSrc == src {
		return st.defTail
	}
	st.defSrc = src
	st.defTail = definitionTail(st.doc)
	return st.defTail
}

func definitionTail(d *parser.Document) string {
	src := d.Source()
	var b strings.Builder
	for i := 1; i < d.Len(); i++ {
		blk := d.Block(i)
		if blk.Kind != parser.FootnoteDefinition {
			continue
		}
		b.WriteString(strings.TrimRight(src[blk.Start:blk.End], "\n"))
		b.WriteString("\n\n")
	}
	type span struct{ start, end int }
	var codes []span
	for i := 1; i < d.Len(); i++ {
		blk := d.Block(i)
		if blk.Kind == parser.CodeBlock {
			codes = append(codes, span{blk.Start, blk.End})
		}
	}
	code := 0
	for start := 0; start < len(src); {
		end := strings.IndexByte(src[start:], '\n')
		next := len(src)
		lineEnd := len(src)
		if end >= 0 {
			lineEnd = start + end
			next = lineEnd + 1
		}
		for code < len(codes) && codes[code].end <= start {
			code++
		}
		inCode := code < len(codes) && start >= codes[code].start && start < codes[code].end
		if !inCode && linkDefinitionLine(src[start:lineEnd]) {
			b.WriteString(src[start:lineEnd])
			b.WriteString("\n\n")
		}
		start = next
	}
	return b.String()
}

func linkDefinitionLine(line string) bool {
	i := 0
	for i < len(line) && i < 3 && line[i] == ' ' {
		i++
	}
	if i >= len(line) || line[i] != '[' {
		return false
	}
	if i+1 < len(line) && line[i+1] == '^' {
		return false
	}
	return strings.Contains(line[i:], "]:")
}

func (st *viewState) detailsBlockOf(i int) int {
	st.ensureDetails()
	if !st.detIn[i] {
		return -1
	}
	best := -1
	for start, end := range st.detAt {
		if i > start && i <= end && (best < 0 || start > best) {
			best = start
		}
	}
	return best
}

func (st *viewState) scrollDetailsBlock(i, left int) {
	owner := st.detailsBlockOf(i)
	if owner < 0 {
		return
	}
	for st.detIn[owner] {
		next := st.detailsBlockOf(owner)
		if next < 0 {
			return
		}
		owner = next
	}
	row := st.rowOfBlock(st.root, owner)
	if row == nil {
		row = st.rowOfBlock(st.footnotes, owner)
	}
	if row == nil || row.number == nil {
		return
	}
	if row.number.Peek() != 1 {
		row.number.Set(1)
	}
	if row.inner == nil || row.inner.st == nil || row.innerAt < 0 {
		if left <= 0 {
			if row.el.Valid() {
				row.el.ScrollIntoView(ui.ScrollIntoViewOptions{Align: style.Start})
			}
			return
		}
		st.c.After(16*time.Millisecond, func() { st.scrollDetailsBlock(i, left-1) })
		return
	}
	j := row.inner.st.blockAt(st.doc.Block(i).Start - row.innerAt)
	if j < 0 {
		return
	}
	row.inner.st.scrollToBlock(j)
}

func (st *viewState) blockAt(at int) int {
	best := -1
	for i := 1; i < st.doc.Len(); i++ {
		b := st.doc.Block(i)
		if at >= b.Start && at < b.End && (best < 0 || b.Start >= st.doc.Block(best).Start) {
			best = i
		}
	}
	return best
}
