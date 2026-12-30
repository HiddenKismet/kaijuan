package mdview

import (
	"html"
	"iter"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"
)

// Heading describes a Markdown heading for a table of contents.
type Heading struct {
	Level  int    // 1 through 6
	Text   string // the heading's inline text
	Anchor string // the name to pass to ScrollToAnchor, without a leading #
	Index  int    // block index in the document
}

// Headings returns the top-level Markdown headings in document order,
// with the built-in anchors for ScrollToAnchor. In a Stream it follows
// the source revealed so far. A binding reading Headings follows changes
// to the list. The caller may modify the returned slice.
func (v *ViewElement) Headings() []Heading {
	st := v.st
	if st.headings == nil {
		sig := ui.NewSignalFunc(st.topHeadings(), slices.Equal)
		st.headings = sig.Get
		st.syncHeadings = func() { sig.Set(st.topHeadings()) }
	}
	return slices.Clone(st.headings())
}

func (st *viewState) topHeadings() []Heading {
	var out []Heading
	for i, h := range headingAnchors(st.doc) {
		if st.doc.Block(i).Parent == 0 {
			out = append(out, h)
		}
	}
	return out
}

// HeadingBlock returns the block of the heading whose anchor is name, or -1.
// name is matched without a leading #, ignoring case. An HTML heading
// returns the HTML block the reader draws it in.
func HeadingBlock(d *parser.Document, name string) int {
	name = strings.ToLower(name)
	for i, h := range headingAnchors(d) {
		if h.Anchor == name {
			return i
		}
	}
	return -1
}

// headingNamed returns the heading whose anchor is name, or -1.
func (st *viewState) headingNamed(name string) int {
	return HeadingBlock(st.doc, name)
}

// headingAnchors numbers duplicate anchors in document order, skipping
// any name already used, as GitHub does. Nested headings also take names.
func headingAnchors(d *parser.Document) iter.Seq2[int, Heading] {
	return func(yield func(int, Heading) bool) {
		seen := map[string]int{}
		for i := 1; i < d.Len(); i++ {
			b := d.Block(i)
			switch b.Kind {
			case parser.Heading:
				text := headingText(d.Inlines(i))
				if !yield(i, Heading{Level: b.Level, Text: text, Anchor: takeAnchor(seen, Slug(text)), Index: i}) {
					return
				}
			case parser.HTMLBlock:
				for _, h := range htmlBlockHeadings(d.Lines(i)) {
					if !yield(i, Heading{Level: h.level, Text: h.text, Anchor: takeAnchor(seen, Slug(h.text)), Index: i}) {
						return
					}
				}
			}
		}
	}
}

func takeAnchor(seen map[string]int, slug string) string {
	anchor := slug
	for _, taken := seen[anchor]; taken; _, taken = seen[anchor] {
		seen[slug]++
		anchor = slug + "-" + itoa(seen[slug])
	}
	seen[anchor] = 0
	return anchor
}

type htmlHeading struct {
	level int
	text  string
}

// htmlBlockHeadings returns the h1–h6 elements in an HTML block, in order.
func htmlBlockHeadings(s string) []htmlHeading {
	var out []htmlHeading
	for i := 0; i < len(s); {
		k := strings.IndexByte(s[i:], '<')
		if k < 0 {
			break
		}
		i += k
		if strings.HasPrefix(s[i:], "<!--") {
			end := strings.Index(s[i+4:], "-->")
			if end < 0 {
				break
			}
			i += 4 + end + 3
			continue
		}
		end := scanHTMLTagEnd(s, i)
		if end < 0 {
			break
		}
		name, closing, selfClosing := htmlTagName(s[i:end])
		level := htmlHeadingLevel(name)
		if closing || selfClosing || level == 0 {
			i = end
			continue
		}
		text, next := htmlHeadingBody(s, end, name)
		out = append(out, htmlHeading{level: level, text: text})
		i = next
	}
	return out
}

func htmlHeadingLevel(name string) int {
	if len(name) == 2 && name[0] == 'h' && name[1] >= '1' && name[1] <= '6' {
		return int(name[1] - '0')
	}
	return 0
}

func htmlHeadingBody(s string, i int, name string) (string, int) {
	var b strings.Builder
	for i < len(s) {
		if s[i] != '<' {
			b.WriteByte(s[i])
			i++
			continue
		}
		if strings.HasPrefix(s[i:], "<!--") {
			end := strings.Index(s[i+4:], "-->")
			if end < 0 {
				break
			}
			i += 4 + end + 3
			continue
		}
		end := scanHTMLTagEnd(s, i)
		if end < 0 {
			b.WriteString(s[i:])
			return htmlVisibleText(b.String()), len(s)
		}
		tag, closing, _ := htmlTagName(s[i:end])
		if closing && tag == name {
			return htmlVisibleText(b.String()), end
		}
		if tag == "br" {
			b.WriteByte(' ')
		}
		i = end
	}
	return htmlVisibleText(b.String()), len(s)
}

func htmlVisibleText(s string) string {
	return strings.Join(strings.Fields(html.UnescapeString(s)), " ")
}

// headingText returns the visible plain text of a heading's inlines,
// dropping inline HTML tags consumed by the renderer (formatting tags,
// HTML anchors, <picture>/<source>) while keeping unrecognized tags that
// render as literal text.
func headingText(in []parser.Inline) string {
	var b strings.Builder
	var anchors int
	for k := range in {
		switch n := &in[k]; n.Kind {
		case parser.Text, parser.Code, parser.Math, parser.Mention, parser.Reference:
			b.WriteString(n.Text)
		case parser.SoftBreak, parser.LineBreak:
			b.WriteByte(' ')
		case parser.FootnoteRef:
			b.WriteString("[^" + n.Text + "]")
		case parser.HTML:
			if htmlComment(n.Text) {
				continue
			}
			t, closing, selfClosing := htmlTagName(n.Text)
			switch t {
			case "br":
				b.WriteByte(' ')
			case "img":
				if !closing {
					alt := htmlAttr(n.Text, "alt")
					if alt == "" {
						alt = "image"
					}
					b.WriteString("[" + alt + "]")
				}
			case "picture", "source":
			case "a":
				if closing {
					if anchors > 0 {
						anchors--
						continue
					}
					b.WriteString(n.Text)
				} else if _, _, ok := htmlAnchorNames(n.Text); ok {
					if !selfClosing {
						anchors++
					}
				} else {
					b.WriteString(n.Text)
				}
			case "b", "strong", "i", "em", "u", "ins", "s", "del", "strike", "code", "kbd", "samp", "mark", "sub", "sup", "small":
			default:
				b.WriteString(n.Text)
			}
		}
	}
	return strings.TrimSpace(b.String())
}

// htmlAnchorNamed returns the block to scroll to for an HTML anchor
// (<a id="…"> or <a name="…">) matching name, ignoring case, or -1.
func (st *viewState) htmlAnchorNamed(name string) int {
	if name == "" {
		return -1
	}
	d := st.doc
	src := d.Source()
	for i := 1; i < d.Len(); i++ {
		b := d.Block(i)
		switch b.Kind {
		case parser.Heading, parser.Paragraph, parser.TableCell:
			if strings.IndexByte(src[b.Start:b.End], '<') < 0 {
				continue
			}
			for _, n := range d.Inlines(i) {
				if n.Kind != parser.HTML {
					continue
				}
				if id, aname, ok := htmlAnchorNames(n.Text); ok &&
					(strings.EqualFold(id, name) || strings.EqualFold(aname, name)) {
					return st.visibleAnchorTarget(i)
				}
				if id := htmlElementID(n.Text); id != "" && strings.EqualFold(id, name) {
					return st.visibleAnchorTarget(i)
				}
			}
		case parser.HTMLBlock:
			if htmlBlockHasAnchor(d.Lines(i), name) {
				return st.visibleAnchorTarget(i)
			}
		}
	}
	return -1
}

// visibleAnchorTarget returns block i if it is shown, else the next shown
// sibling block in the same container, falling back to the previous shown
// sibling once the document is complete.
func (st *viewState) visibleAnchorTarget(i int) int {
	if st.shows(i) {
		return i
	}
	d := st.doc
	parent := d.Block(i).Parent
	for j := d.Block(i).Next; j < d.Block(parent).Next; j = d.Block(j).Next {
		if st.shows(j) {
			return j
		}
	}
	if d.Streaming() {
		return -1
	}
	prev := -1
	for j := parent + 1; j < i; j = d.Block(j).Next {
		if st.shows(j) {
			prev = j
		}
	}
	if prev >= 0 {
		return prev
	}
	if parent > 0 && st.shows(parent) {
		return parent
	}
	return -1
}
