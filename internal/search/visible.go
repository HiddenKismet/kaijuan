package search

import (
	"strings"

	"github.com/egoist/mygo/ui/markdown/parser"
)

func visibleSource(src string) string {
	return strings.Join(visibleLines(src), "\n")
}

func visibleLines(src string) []string {
	raw := strings.Split(src, "\n")
	out := make([]string, len(raw))
	d := parser.New(parser.Default | parser.ExtDollarMath | parser.ExtFrontmatter)
	d.Set(src)
	fillVisible(d, 0, src, out)
	return out
}

func fillVisible(d *parser.Document, i int, src string, out []string) {
	b := d.Block(i)
	switch b.Kind {
	case parser.CodeBlock, parser.Frontmatter, parser.MathBlock:
		for k := 0; k < d.LineCount(i); k++ {
			line, at := d.Line(i, k)
			setLine(out, src, at, line)
		}
	case parser.HTMLBlock:
		inComment := false
		for k := 0; k < d.LineCount(i); k++ {
			line, at := d.Line(i, k)
			setLine(out, src, at, stripHTMLComments(line, &inComment))
		}
	case parser.Paragraph, parser.Heading, parser.TableCell:
		in := d.Inlines(i)
		appendInlines(in, 0, len(in), src, out, imagesOnly(in))
	default:
		for c := range d.Children(i) {
			fillVisible(d, c, src, out)
		}
	}
}

func appendInlines(in []parser.Inline, from, to int, src string, out []string, hideImages bool) {
	for k := from; k < to; k = in[k].Next {
		n := in[k]
		switch n.Kind {
		case parser.Text, parser.Code, parser.Math, parser.Mention, parser.Reference, parser.FootnoteRef:
			addAt(out, src, n.Start, n.Text)
		case parser.HTML:
			if htmlComment(n.Text) {
				continue
			}
			addAt(out, src, n.Start, n.Text)
		case parser.Link, parser.Emphasis, parser.Strong, parser.Strikethrough:
			appendInlines(in, k+1, n.Next, src, out, hideImages)
		case parser.Image:
			if !hideImages {
				addAt(out, src, n.Start, parser.PlainText(in[k+1:n.Next]))
			}
		}
	}
}

func imagesOnly(in []parser.Inline) bool {
	n := 0
	for k := 0; k < len(in); k = in[k].Next {
		switch in[k].Kind {
		case parser.Image:
			n++
		case parser.SoftBreak, parser.LineBreak:
		case parser.Text:
			if strings.TrimSpace(in[k].Text) != "" {
				return false
			}
		case parser.HTML:
			if htmlComment(in[k].Text) {
				continue
			}
			return false
		case parser.Link, parser.Emphasis, parser.Strong, parser.Strikethrough:
			if !imagesOnly(in[k+1:in[k].Next]) && hasVisibleText(in[k+1:in[k].Next]) {
				return false
			}
			n++
		default:
			return false
		}
	}
	return n > 0
}

func hasVisibleText(in []parser.Inline) bool {
	for k := 0; k < len(in); k = in[k].Next {
		switch in[k].Kind {
		case parser.Text, parser.Code:
			if strings.TrimSpace(in[k].Text) != "" {
				return true
			}
		case parser.Image, parser.SoftBreak, parser.LineBreak:
		case parser.HTML:
			if !htmlComment(in[k].Text) {
				return true
			}
		default:
			if hasVisibleText(in[k+1 : in[k].Next]) {
				return true
			}
		}
	}
	return false
}

func htmlComment(tag string) bool {
	return strings.HasPrefix(tag, "<!--") && strings.HasSuffix(tag, "-->")
}

func stripHTMLComments(line string, inComment *bool) string {
	var b strings.Builder
	for i := 0; i < len(line); {
		if *inComment {
			end := strings.Index(line[i:], "-->")
			if end < 0 {
				return b.String()
			}
			i += end + 3
			*inComment = false
			continue
		}
		if strings.HasPrefix(line[i:], "<!--") {
			*inComment = true
			i += 4
			continue
		}
		b.WriteByte(line[i])
		i++
	}
	return b.String()
}

func setLine(out []string, src string, at int, text string) {
	if i := lineIndex(src, at); i >= 0 && i < len(out) {
		out[i] = text
	}
}

func addAt(out []string, src string, at int, text string) {
	if text == "" {
		return
	}
	if i := lineIndex(src, at); i >= 0 && i < len(out) {
		out[i] += text
	}
}

func lineIndex(src string, at int) int {
	if at < 0 {
		return 0
	}
	if at > len(src) {
		at = len(src)
	}
	return strings.Count(src[:at], "\n")
}
