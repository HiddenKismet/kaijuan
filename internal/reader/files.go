package reader

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type FileEntry struct {
	Name     string
	Path     string
	Dir      bool
	Current  bool
	Depth    int
	Expanded bool
}

func ListTree(root, current string, expanded map[string]bool) []FileEntry {
	root = cleanPath(root)
	if root == "" {
		return nil
	}
	current = cleanPath(current)
	var out []FileEntry
	var walk func(dir string, depth int)
	walk = func(dir string, depth int) {
		ents, err := os.ReadDir(dir)
		if err != nil {
			return
		}
		var dirs, files []os.DirEntry
		for _, e := range ents {
			name := e.Name()
			if strings.HasPrefix(name, ".") {
				continue
			}
			if e.IsDir() {
				dirs = append(dirs, e)
				continue
			}
			if isMarkdown(name) {
				files = append(files, e)
			}
		}
		sort.Slice(dirs, func(i, j int) bool {
			return strings.ToLower(dirs[i].Name()) < strings.ToLower(dirs[j].Name())
		})
		sort.Slice(files, func(i, j int) bool {
			return strings.ToLower(files[i].Name()) < strings.ToLower(files[j].Name())
		})
		for _, e := range dirs {
			full := cleanPath(filepath.Join(dir, e.Name()))
			on := expanded[full]
			out = append(out, FileEntry{Name: e.Name(), Path: full, Dir: true, Depth: depth, Expanded: on})
			if on {
				walk(full, depth+1)
			}
		}
		for _, e := range files {
			full := cleanPath(filepath.Join(dir, e.Name()))
			out = append(out, FileEntry{Name: e.Name(), Path: full, Depth: depth, Current: samePath(full, current)})
		}
	}
	walk(root, 0)
	return out
}

func isMarkdown(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".md", ".markdown", ".mdown":
		return true
	default:
		return false
	}
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func insideRoot(root, path string) bool {
	root, path = cleanPath(root), cleanPath(path)
	if root == "" || path == "" {
		return false
	}
	if samePath(root, path) {
		return true
	}
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return false
	}
	return !filepath.IsAbs(rel)
}

func expandAncestors(root, file string, expanded map[string]bool) {
	if expanded == nil {
		return
	}
	root = cleanPath(root)
	dir := cleanPath(filepath.Dir(file))
	for dir != "" && !samePath(dir, root) {
		if !insideRoot(root, dir) {
			return
		}
		expanded[dir] = true
		parent := cleanPath(filepath.Dir(dir))
		if samePath(parent, dir) {
			return
		}
		dir = parent
	}
}
