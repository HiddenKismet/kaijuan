package search

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/mozillazg/go-pinyin"
)

func Fuzzy(query, text string) (int, bool) {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return 0, true
	}
	best, ok := 0, false
	for _, cand := range matchKeys(text) {
		if score, hit := fuzzyOne(q, cand); hit && (!ok || score > best) {
			best, ok = score, true
		}
	}
	return best, ok
}

func Initials(s string) string {
	return joinPinyin(s, pinyin.FirstLetter)
}

func FullPinyin(s string) string {
	return joinPinyin(s, pinyin.Normal)
}

func matchKeys(text string) []string {
	lower := strings.ToLower(text)
	ini := Initials(text)
	full := FullPinyin(text)
	compact := strings.ReplaceAll(full, " ", "")
	out := []string{lower}
	if ini != "" && ini != lower {
		out = append(out, ini)
	}
	if compact != "" && compact != lower && compact != ini {
		out = append(out, compact)
	}
	if full != "" && full != compact && full != lower {
		out = append(out, full)
	}
	return out
}

func joinPinyin(s string, style int) string {
	args := pinyin.NewArgs()
	args.Style = style
	args.Fallback = func(r rune, _ pinyin.Args) []string {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return []string{strings.ToLower(string(r))}
		}
		return nil
	}
	parts := pinyin.LazyPinyin(s, args)
	if len(parts) == 0 {
		return strings.ToLower(s)
	}
	if style == pinyin.Normal {
		return strings.ToLower(strings.Join(parts, " "))
	}
	return strings.ToLower(strings.Join(parts, ""))
}

func fuzzyOne(q, s string) (int, bool) {
	if s == "" {
		return 0, false
	}
	if s == q {
		return 1000, true
	}
	if strings.HasPrefix(s, q) {
		return 800 - utf8.RuneCountInString(s), true
	}
	if i := strings.Index(s, q); i >= 0 {
		return 600 - i, true
	}
	qr := []rune(q)
	sr := []rune(s)
	qi, score, last := 0, 0, -2
	for i, r := range sr {
		if qi >= len(qr) {
			break
		}
		if r != qr[qi] {
			continue
		}
		score += 10
		if i == last+1 {
			score += 15
		}
		if i == 0 || isBound(sr[i-1]) {
			score += 12
		}
		last = i
		qi++
	}
	if qi < len(qr) {
		return 0, false
	}
	return score - len(sr), true
}

func isBound(r rune) bool {
	return r == '/' || r == '\\' || r == '-' || r == '_' || r == ' ' || r == '.'
}
