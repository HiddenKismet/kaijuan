package search

import (
	"strings"
	"unicode/utf8"

	"mdreader/internal/doc"
)

const DefaultCap = 200

type Hit struct {
	Path       string
	Rel        string
	Line       int
	Preview    string
	Occurrence int
}

type Group struct {
	Path string
	Rel  string
	Hits []Hit
}

type ScanOpt struct {
	Cap    int
	Cancel func() bool
}

func Scan(root, query string, opt ScanOpt) ([]Group, bool) {
	query = strings.TrimSpace(query)
	if root == "" || query == "" {
		return nil, false
	}
	capN := opt.Cap
	if capN <= 0 {
		capN = DefaultCap
	}
	files := ListMarkdown(root)
	var groups []Group
	n := 0
	capped := false
	for _, f := range files {
		if cancelled(opt.Cancel) {
			return groups, capped
		}
		d, err := doc.Load(f.Path)
		if err != nil {
			continue
		}
		hits := hitsIn(visibleSource(d.Source), query, f, capN-n)
		if len(hits) == 0 {
			continue
		}
		groups = append(groups, Group{Path: f.Path, Rel: f.Rel, Hits: hits})
		n += len(hits)
		if n >= capN {
			capped = true
			break
		}
	}
	return groups, capped
}

func hitsIn(src, query string, f File, remain int) []Hit {
	if remain <= 0 {
		return nil
	}
	lowerSrc := strings.ToLower(src)
	lowerQ := strings.ToLower(query)
	if lowerQ == "" {
		return nil
	}
	var hits []Hit
	occ := 0
	lines := strings.Split(src, "\n")
	lowerLines := strings.Split(lowerSrc, "\n")
	for i, chunk := range lines {
		chunkLower := chunk
		if i < len(lowerLines) {
			chunkLower = lowerLines[i]
		}
		from := 0
		for {
			j := strings.Index(chunkLower[from:], lowerQ)
			if j < 0 {
				break
			}
			at := from + j
			hits = append(hits, Hit{
				Path:       f.Path,
				Rel:        f.Rel,
				Line:       i + 1,
				Preview:    previewLine(chunk, at),
				Occurrence: occ,
			})
			occ++
			from = at + len(lowerQ)
			if from > len(chunkLower) {
				break
			}
			if len(hits) >= remain {
				return hits
			}
		}
	}
	return hits
}

func visibleSource(src string) string {
	var b strings.Builder
	b.Grow(len(src))
	inFence := false
	fence := ""
	lines := strings.Split(src, "\n")
	inComment := false
	for i, line := range lines {
		if i > 0 {
			b.WriteByte('\n')
		}
		trim := strings.TrimSpace(line)
		if !inComment && (strings.HasPrefix(trim, "```") || strings.HasPrefix(trim, "~~~")) {
			mark := "```"
			if strings.HasPrefix(trim, "~~~") {
				mark = "~~~"
			}
			if !inFence {
				inFence = true
				fence = mark
			} else if strings.HasPrefix(trim, fence) {
				inFence = false
				fence = ""
			}
			b.WriteString(line)
			continue
		}
		if inFence {
			b.WriteString(line)
			continue
		}
		b.WriteString(visibleLine(line, &inComment))
	}
	return b.String()
}

func visibleLine(line string, inComment *bool) string {
	var b strings.Builder
	inCode := false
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
		if line[i] == '`' {
			inCode = !inCode
			b.WriteByte(line[i])
			i++
			continue
		}
		if !inCode && strings.HasPrefix(line[i:], "<!--") {
			*inComment = true
			continue
		}
		b.WriteByte(line[i])
		i++
	}
	return b.String()
}

func previewLine(line string, at int) string {
	line = strings.TrimSpace(strings.ReplaceAll(line, "\t", " "))
	if line == "" {
		return ""
	}
	runes := []rune(line)
	if len(runes) <= 80 {
		return line
	}
	start := 0
	if at > 24 {
		prefix := line[:min(at, len(line))]
		start = utf8.RuneCountInString(prefix) - 24
		if start < 0 {
			start = 0
		}
	}
	end := start + 80
	if end > len(runes) {
		end = len(runes)
		start = end - 80
		if start < 0 {
			start = 0
		}
	}
	out := string(runes[start:end])
	if start > 0 {
		out = "…" + out
	}
	if end < len(runes) {
		out += "…"
	}
	return out
}

func cancelled(fn func() bool) bool {
	return fn != nil && fn()
}
