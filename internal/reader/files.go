package reader

import (
	"os"
	"path/filepath"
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
	return listTree(root, current, expanded, sortByName)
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
