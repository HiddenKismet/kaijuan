package search

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type File struct {
	Path string
	Rel  string
	Name string
}

type Heading struct {
	Text   string
	Anchor string
	Level  int
}

type RankedFile struct {
	File  File
	Score int
}

type RankedHeading struct {
	Heading Heading
	Score   int
}

func IsMarkdown(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".md", ".markdown", ".mdown":
		return true
	default:
		return false
	}
}

func ListMarkdown(root string) []File {
	root = filepath.Clean(root)
	if root == "" {
		return nil
	}
	var out []File
	_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		name := d.Name()
		if strings.HasPrefix(name, ".") {
			if d.IsDir() && path != root {
				return filepath.SkipDir
			}
			if path != root {
				return nil
			}
		}
		if d.IsDir() {
			return nil
		}
		if !IsMarkdown(name) {
			return nil
		}
		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			rel = name
		}
		out = append(out, File{Path: path, Rel: rel, Name: name})
		return nil
	})
	sort.Slice(out, func(i, j int) bool {
		return strings.ToLower(out[i].Rel) < strings.ToLower(out[j].Rel)
	})
	return out
}

func RankFiles(query string, files []File, recent []string) []RankedFile {
	query = strings.TrimSpace(query)
	byPath := map[string]File{}
	for _, f := range files {
		byPath[cleanKey(f.Path)] = f
	}
	if query == "" {
		return recentFirst(files, recent, byPath)
	}
	var out []RankedFile
	seen := map[string]bool{}
	add := func(f File) {
		key := cleanKey(f.Path)
		if seen[key] {
			return
		}
		score, ok := fileScore(query, f)
		if !ok {
			return
		}
		seen[key] = true
		out = append(out, RankedFile{File: f, Score: score})
	}
	for _, p := range recent {
		if f, ok := byPath[cleanKey(p)]; ok {
			add(f)
			continue
		}
		if p == "" || !IsMarkdown(p) {
			continue
		}
		add(File{Path: p, Rel: filepath.Base(p), Name: filepath.Base(p)})
	}
	for _, f := range files {
		add(f)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Score != out[j].Score {
			return out[i].Score > out[j].Score
		}
		return strings.ToLower(out[i].File.Rel) < strings.ToLower(out[j].File.Rel)
	})
	return out
}

func RankHeadings(query string, heads []Heading) []RankedHeading {
	query = strings.TrimSpace(query)
	query = strings.TrimPrefix(query, "#")
	query = strings.TrimSpace(query)
	var out []RankedHeading
	for _, h := range heads {
		score, ok := Fuzzy(query, h.Text)
		if !ok {
			continue
		}
		out = append(out, RankedHeading{Heading: h, Score: score})
	}
	if query != "" {
		sort.SliceStable(out, func(i, j int) bool {
			if out[i].Score != out[j].Score {
				return out[i].Score > out[j].Score
			}
			return false
		})
	}
	return out
}

func recentFirst(files []File, recent []string, byPath map[string]File) []RankedFile {
	var out []RankedFile
	seen := map[string]bool{}
	for _, p := range recent {
		key := cleanKey(p)
		if key == "" || seen[key] {
			continue
		}
		if f, ok := byPath[key]; ok {
			seen[key] = true
			out = append(out, RankedFile{File: f})
			continue
		}
		if !IsMarkdown(p) {
			continue
		}
		if _, err := os.Stat(p); err != nil {
			continue
		}
		seen[key] = true
		out = append(out, RankedFile{File: File{Path: p, Rel: filepath.Base(p), Name: filepath.Base(p)}})
	}
	for _, f := range files {
		key := cleanKey(f.Path)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, RankedFile{File: f})
	}
	return out
}

func fileScore(query string, f File) (int, bool) {
	best, ok := 0, false
	for _, text := range []string{f.Name, f.Rel, f.Path} {
		if score, hit := Fuzzy(query, text); hit && (!ok || score > best) {
			best, ok = score, true
		}
	}
	return best, ok
}

func cleanKey(path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return ""
	}
	path = filepath.Clean(path)
	if abs, err := filepath.Abs(path); err == nil {
		path = abs
	}
	return strings.ToLower(path)
}
