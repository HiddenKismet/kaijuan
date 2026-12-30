package mdview

import (
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"
)

const (
	flagCode uint8 = 1 << iota
	flagMath
)

func (st *viewState) typeset(r *blockRow, j int, base spanStyle) {
	p := &r.para
	if len(p.spans) == 0 {
		return
	}
	th := &st.th
	b := st.doc.Block(j)
	heading := 0
	if b.Kind == parser.Heading {
		heading = b.Level
	}
	tabular := b.Kind == parser.TableCell
	typesetPara(p, th, heading, tabular, st.doc.Source(), base.size)
}

func typesetPara(p *para, th *Theme, heading int, tabular bool, src string, size float32) {
	if size <= 0 {
		size = th.FontSize
	}
	hasHan := paraHasHan(p)
	oldSpans, oldMarks, oldFlags, oldPieces := p.spans, p.marks, p.flags, p.pieces
	if len(oldFlags) != len(oldSpans) {
		oldFlags = make([]uint8, len(oldSpans))
	}
	var spans []ui.Span
	var marks []runMark
	var flags []uint8
	var pieces []piece
	runeAt := 0
	from := 0
	for _, pc := range oldPieces {
		start := len(spans)
		if pc.obj != 0 {
			sp := oldSpans[from]
			m := oldMarks[from]
			m.rune = runeAt
			fl := uint8(0)
			if from < len(oldFlags) {
				fl = oldFlags[from]
			}
			if o := p.objects[pc.obj-1]; o.src != o.end && latinMathSrc(src, o.src, o.end) {
				fl |= flagMath
			}
			spans = append(spans, sp)
			marks = append(marks, m)
			flags = append(flags, fl)
			runeAt += utf8.RuneCountInString(sp.Text)
			from = pc.end
			pieces = append(pieces, piece{end: len(spans), link: pc.link, obj: pc.obj})
			continue
		}
		for i := from; i < pc.end; i++ {
			sp, m := oldSpans[i], oldMarks[i]
			fl := uint8(0)
			if i < len(oldFlags) {
				fl = oldFlags[i]
			}
			if fl&flagCode != 0 || sp.Text == "\uFFFC" {
				m.rune = runeAt
				spans = append(spans, applyRun(sp, th, heading, tabular, fl, hasHan, size, scriptOther, 0, 0))
				marks = append(marks, m)
				flags = append(flags, fl)
				runeAt += utf8.RuneCountInString(sp.Text)
				continue
			}
			parts := splitScripts(sp.Text)
			off := 0
			srcOff := m.src
			for pi, part := range parts {
				text := sp.Text[off : off+len(part.text)]
				nm := runMark{rune: runeAt, src: srcOff, end: m.end, exact: m.exact}
				if m.exact {
					nm.end = srcOff + len(text)
					srcOff = nm.end
				}
				nsp := sp
				nsp.Text = text
				prev, next := neighborRunes(oldSpans, i, sp.Text, off, parts, pi)
				nsp = applyRun(nsp, th, heading, tabular, fl, hasHan, size, part.kind, prev, next)
				spans = append(spans, nsp)
				marks = append(marks, nm)
				flags = append(flags, fl)
				runeAt += utf8.RuneCountInString(text)
				off += len(text)
			}
		}
		from = pc.end
		if len(spans) > start {
			pieces = append(pieces, piece{end: len(spans), link: pc.link})
		}
	}
	p.spans, p.marks, p.flags, p.pieces = spans, marks, flags, pieces
	p.runes = runeAt
	applyAutospace(p, th, size)
}

type scriptRun struct {
	text string
	kind scriptKind
}

type scriptKind uint8

const (
	scriptOther scriptKind = iota
	scriptLatin
	scriptHan
	scriptPunct
)

func splitScripts(s string) []scriptRun {
	if s == "" {
		return nil
	}
	var out []scriptRun
	start := 0
	_, first := utf8.DecodeRuneInString(s)
	kind := classify(s[:first])
	for i := first; i < len(s); {
		_, n := utf8.DecodeRuneInString(s[i:])
		k := classify(s[i : i+n])
		if k == scriptPunct || kind == scriptPunct {
			if i > start {
				out = append(out, scriptRun{s[start:i], kind})
			}
			start = i
			kind = k
			i += n
			continue
		}
		if k == scriptOther {
			i += n
			continue
		}
		if kind == scriptOther {
			kind = k
			i += n
			continue
		}
		if k != kind {
			out = append(out, scriptRun{s[start:i], kind})
			start = i
			kind = k
		}
		i += n
	}
	out = append(out, scriptRun{s[start:], kind})
	return out
}

func classify(s string) scriptKind {
	r, _ := utf8.DecodeRuneInString(s)
	if isSplitPunct(r) {
		return scriptPunct
	}
	if unicode.Is(unicode.Han, r) {
		return scriptHan
	}
	if r <= unicode.MaxASCII && (unicode.IsLetter(r) || unicode.IsDigit(r)) {
		return scriptLatin
	}
	if unicode.IsLetter(r) && r < 0x2E80 {
		return scriptLatin
	}
	if unicode.IsDigit(r) {
		return scriptLatin
	}
	return scriptOther
}

func applyRun(sp ui.Span, th *Theme, heading int, tabular bool, fl uint8, hasHan bool, size float32, kind scriptKind, prev, next rune) ui.Span {
	attrs := []style.Attr{sp.Style}
	if tabular {
		attrs = append(attrs, style.FontFeatures("tnum"))
	}
	if fl&flagCode != 0 {
		attrs = append(attrs, style.FontFeatures("liga=0,calt=0"))
		sp.Style = style.Of(attrs...)
		return sp
	}
	if kind == scriptHan && th.CJKFont != "" {
		attrs = append(attrs, style.Font(th.CJKFont), style.LetterSpacing(0))
	} else if kind == scriptLatin {
		if th.Font != "" {
			attrs = append(attrs, style.Font(th.Font))
		}
		attrs = append(attrs, style.LetterSpacing(tracking(heading, size)))
	} else if kind == scriptPunct && hasHan && th.CJKFont != "" && !latinApostrophe(sp.Text, prev, next) {
		attrs = append(attrs, style.Font(th.CJKFont), style.LetterSpacing(0))
	} else if kind == scriptPunct && latinApostrophe(sp.Text, prev, next) && th.Font != "" {
		attrs = append(attrs, style.Font(th.Font), style.LetterSpacing(tracking(heading, size)))
	}
	sp.Style = style.Of(attrs...)
	return sp
}

func tracking(heading int, size float32) float32 {
	em := float32(-0.005)
	switch heading {
	case 1:
		em = -0.02
	case 2:
		em = -0.015
	case 3:
		em = -0.01
	}
	return em * size
}

func isSplitPunct(r rune) bool {
	switch r {
	case '“', '”', '‘', '’', '…', '—', '–', '\'', '"':
		return true
	}
	return false
}

func latinApostrophe(text string, prev, next rune) bool {
	r, _ := utf8.DecodeRuneInString(text)
	if r != '\'' && r != '’' && r != '‘' {
		return false
	}
	return isLatinLetter(prev) && isLatinLetter(next)
}

func isLatinLetter(r rune) bool {
	return r > 0 && r < 0x2E80 && unicode.IsLetter(r)
}

func neighborRunes(spans []ui.Span, i int, text string, off int, parts []scriptRun, pi int) (prev, next rune) {
	if off > 0 {
		prev, _ = utf8.DecodeLastRuneInString(text[:off])
	} else if i > 0 {
		prev, _ = utf8.DecodeLastRuneInString(spans[i-1].Text)
	}
	end := off + len(parts[pi].text)
	if end < len(text) {
		next, _ = utf8.DecodeRuneInString(text[end:])
	} else if i+1 < len(spans) {
		next, _ = utf8.DecodeRuneInString(spans[i+1].Text)
	}
	return prev, next
}

func paraHasHan(p *para) bool {
	for _, sp := range p.spans {
		for _, r := range sp.Text {
			if unicode.Is(unicode.Han, r) {
				return true
			}
		}
	}
	return false
}

func latinMathSrc(src string, start, end int) bool {
	if start < 0 || end > len(src) || start >= end {
		return false
	}
	for _, r := range src[start:end] {
		if r >= 0x2E80 {
			return false
		}
	}
	return true
}

func applyAutospace(p *para, th *Theme, size float32) {
	gap := th.Autospace
	if gap <= 0 {
		return
	}
	if gap > 0.25 {
		gap = 0.25
	}
	gap *= size
	addLeft := map[int]float32{}
	addRight := map[int]float32{}
	for i := 0; i+1 < len(p.spans); i++ {
		fa, fb := flagAt(p, i), flagAt(p, i+1)
		if fa&flagCode != 0 || fb&flagCode != 0 {
			continue
		}
		ar, aok := edgeRune(p.spans[i].Text, false)
		br, bok := edgeRune(p.spans[i+1].Text, true)
		if !aok || !bok {
			continue
		}
		if isSkipSpace(ar) || isSkipSpace(br) || isAutospacePunct(ar) || isAutospacePunct(br) {
			continue
		}
		aHan := unicode.Is(unicode.Han, ar)
		bHan := unicode.Is(unicode.Han, br)
		aLat := fa&flagMath != 0 || isLatinAtom(ar)
		bLat := fb&flagMath != 0 || isLatinAtom(br)
		if aHan && bLat {
			addLeft[i+1] += gap
		} else if aLat && bHan {
			addRight[i] += gap
		}
	}
	for i := range p.spans {
		l, r := addLeft[i], addRight[i]
		if l == 0 && r == 0 {
			continue
		}
		st := p.spans[i].Style
		if l > 0 {
			st = style.Of(st, style.MarginLeft(l))
		}
		if r > 0 {
			st = style.Of(st, style.MarginRight(r))
		}
		p.spans[i].Style = st
	}
	obj := 0
	for i, sp := range p.spans {
		if sp.Text != "\uFFFC" || obj >= len(p.objects) {
			continue
		}
		p.objects[obj].padL = addLeft[i]
		p.objects[obj].padR = addRight[i]
		obj++
	}
}

func flagAt(p *para, i int) uint8 {
	if i < len(p.flags) {
		return p.flags[i]
	}
	return 0
}

func edgeRune(s string, first bool) (rune, bool) {
	if s == "" {
		return 0, false
	}
	if first {
		r, _ := utf8.DecodeRuneInString(s)
		return r, true
	}
	r, _ := utf8.DecodeLastRuneInString(s)
	return r, true
}

func isLatinAtom(r rune) bool {
	return r < 0x2E80 && (unicode.IsLetter(r) || unicode.IsDigit(r))
}

func isSkipSpace(r rune) bool {
	return unicode.IsSpace(r)
}

func isAutospacePunct(r rune) bool {
	if r == '\uFFFC' {
		return false
	}
	return unicode.IsPunct(r) || unicode.IsSymbol(r)
}
