package mdview

import (
	"strings"

	"github.com/egoist/mygo/ui/markdown/parser"
)

const footnoteDestPrefix = "footnote:"

// FootnoteDest is the destination Preview receives for a footnote reference.
func FootnoteDest(label string) string {
	return footnoteDestPrefix + label
}

// FootnoteLabel returns the footnote label of a Preview dest, or "".
func FootnoteLabel(dest string) string {
	if strings.HasPrefix(dest, footnoteDestPrefix) {
		return strings.TrimPrefix(dest, footnoteDestPrefix)
	}
	return ""
}

func wikiOK(raw string) bool {
	if raw == "" || strings.ContainsAny(raw, "\n\r") || strings.Contains(raw, "[[") || strings.Contains(raw, "]]") {
		return false
	}
	target := raw
	if i := strings.IndexByte(raw, '|'); i >= 0 {
		target = raw[:i]
	}
	if i := strings.IndexByte(target, '#'); i >= 0 {
		target = target[:i]
	}
	return strings.TrimSpace(raw) != "" && (strings.TrimSpace(target) != "" || strings.Contains(raw, "#"))
}

func (sb *spanBuilder) addPlain(n *parser.Inline, exact bool, s spanStyle) {
	if exact && strings.Contains(n.Text, "==") {
		sb.addMarks(n, s)
		return
	}
	if exact && strings.Contains(n.Text, "**") {
		sb.addSpacedStrong(n, s)
		return
	}
	if exact {
		sb.add(n.Text, n.Start, n.End, true, s)
		return
	}
	sb.addAligned(n.Text, n.Start, n.End, s)
}

func (sb *spanBuilder) addWikis(n *parser.Inline, s spanStyle) {
	text := n.Text
	i := 0
	for i < len(text) {
		j := strings.Index(text[i:], "[[")
		if j < 0 {
			sb.addWikiGap(n, text[i:], i, s)
			return
		}
		j += i
		if j > i {
			sb.addWikiGap(n, text[i:j], i, s)
		}
		k := strings.Index(text[j+2:], "]]")
		if k < 0 {
			sb.addWikiGap(n, text[j:], j, s)
			return
		}
		raw := text[j+2 : j+2+k]
		end := j + 4 + k
		if s.code || s.inLink || sb.wiki == nil || !wikiOK(raw) {
			sb.add(text[j:end], n.Start+j, n.Start+end, true, s)
			i = end
			continue
		}
		dest, label, ok := sb.wiki(raw)
		if !ok || dest == "" {
			sb.add(text[j:end], n.Start+j, n.Start+end, true, s)
			i = end
			continue
		}
		if label == "" {
			label = raw
		}
		cs := s
		cs.inLink, cs.pendingLink = true, false
		cs.color = sb.colorLink(dest)
		fake := parser.Inline{Dest: dest, Start: n.Start + j, End: n.Start + end}
		sb.inLink(&fake, dest, func() {
			sb.add(label, n.Start+j, n.Start+end, false, cs)
		})
		i = end
	}
}

func (sb *spanBuilder) addWikiGap(n *parser.Inline, text string, off int, s spanStyle) {
	if text == "" {
		return
	}
	gap := *n
	gap.Text = text
	gap.Start = n.Start + off
	gap.End = n.Start + off + len(text)
	sb.addPlain(&gap, true, s)
}
