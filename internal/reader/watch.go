package reader

import (
	"crypto/sha256"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"mdreader/internal/doc"
	"mdreader/internal/images"
)

type imageStamp struct {
	sum [sha256.Size]byte
}

func (r *Reader) armWatch() {
	c := ui.Current()
	var tick func()
	tick = func() {
		if r.closed {
			return
		}
		r.checkDisk()
		c.After(400*time.Millisecond, tick)
	}
	c.After(400*time.Millisecond, tick)
}

func (r *Reader) checkDisk() {
	if r.editBeforeDisk() {
		return
	}
	path := r.path.Peek()
	if path != "" {
		if _, err := os.Stat(path); err != nil {
			r.retargetMissingRoot()
			if next := r.locatedOpenFile(); next != "" {
				r.followOpenFile(next)
			}
		}
	}
	r.rebuildFiles()
	r.refreshLinks()
	r.dropMissingRecent()
	path = r.path.Peek()
	if path == "" {
		return
	}
	info, err := os.Stat(path)
	if err != nil {
		r.setDiskErr(err)
		return
	}
	mod := info.ModTime()
	size := info.Size()
	if mod.Equal(r.modTime) && size == r.modSize {
		d, err := doc.Load(path)
		if err != nil {
			r.setDiskErr(err)
			return
		}
		if d.Source != r.source.Peek() {
			r.Reload(true)
			return
		}
		if r.imageFilesChanged() {
			r.noteImageFiles()
			y := r.scroll.Y()
			r.gen.Update(func(n int) int { return n + 1 })
			r.restoreScroll(y)
		}
		if r.diskErr {
			r.clearErr()
		}
		return
	}
	r.modTime, r.modSize = mod, size
	r.Reload(true)
}

func (r *Reader) noteFileID(path string) {
	info, err := openFileInfo(path)
	if err != nil {
		r.fileID = nil
		return
	}
	r.fileID = info
}

func (r *Reader) setRoot(dir string) {
	r.rootDir = dir
	if dir == "" {
		r.rootID = nil
		return
	}
	info, err := openFileInfo(dir)
	if err != nil {
		r.rootID = nil
		return
	}
	r.rootID = info
}

func (r *Reader) retargetMissingRoot() {
	if r.rootDir == "" || r.rootID == nil {
		return
	}
	if _, err := os.Stat(r.rootDir); err == nil {
		return
	}
	parent := filepath.Dir(r.rootDir)
	if parent == "" || samePath(parent, r.rootDir) {
		return
	}
	ents, err := os.ReadDir(parent)
	if err != nil {
		return
	}
	match := ""
	for _, e := range ents {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		cand := filepath.Join(parent, e.Name())
		info, err := openFileInfo(cand)
		if err != nil || !os.SameFile(r.rootID, info) {
			continue
		}
		if match != "" {
			return
		}
		match = cand
	}
	if match == "" {
		return
	}
	old := r.rootDir
	next := cleanPath(match)
	rebase := func(path string) string { return rebasePath(path, old, next) }
	r.history.MapPaths(rebase)
	r.navMapPaths(rebase)
	if r.path.Peek() != "" {
		r.path.Set(rebase(r.path.Peek()))
	}
	if r.dir != "" {
		r.dir = rebase(r.dir)
	}
	if r.last != "" {
		r.last = rebase(r.last)
	}
	if r.expanded != nil {
		expanded := map[string]bool{}
		for path, on := range r.expanded {
			expanded[rebase(path)] = on
		}
		r.expanded = expanded
	}
	if r.persist {
		r.recent.Set(mapRecent(r.recent.Peek(), rebase))
		r.save()
	}
	r.setRoot(next)
	r.rebaseMarks(rebase)
	if r.refresh != nil {
		r.refresh()
	}
}

func rebasePath(path, oldRoot, newRoot string) string {
	path, oldRoot, newRoot = cleanPath(path), cleanPath(oldRoot), cleanPath(newRoot)
	if path == "" || oldRoot == "" || newRoot == "" {
		return path
	}
	if samePath(path, oldRoot) {
		return newRoot
	}
	if !insideRoot(oldRoot, path) {
		return path
	}
	rel, err := filepath.Rel(oldRoot, path)
	if err != nil {
		return path
	}
	return cleanPath(filepath.Join(newRoot, rel))
}

func mapRecent(list []string, rebase func(string) string) []string {
	out := make([]string, len(list))
	for i, p := range list {
		out[i] = rebase(p)
	}
	return normalizeRecent(out)
}

func openFileInfo(path string) (os.FileInfo, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return f.Stat()
}

func (r *Reader) locatedOpenFile() string {
	if r.fileID == nil || r.rootDir == "" {
		return ""
	}
	match := ""
	ambiguous := false
	var walk func(dir string)
	walk = func(dir string) {
		if ambiguous {
			return
		}
		ents, err := os.ReadDir(dir)
		if err != nil {
			return
		}
		for _, e := range ents {
			if ambiguous {
				return
			}
			if strings.HasPrefix(e.Name(), ".") {
				continue
			}
			full := filepath.Join(dir, e.Name())
			if e.IsDir() {
				walk(full)
				continue
			}
			if !isMarkdown(e.Name()) {
				continue
			}
			info, err := openFileInfo(full)
			if err != nil || !os.SameFile(r.fileID, info) {
				continue
			}
			if match != "" && !samePath(match, full) {
				ambiguous = true
				match = ""
				return
			}
			match = full
		}
	}
	walk(r.rootDir)
	if ambiguous || match == "" || samePath(match, r.path.Peek()) {
		return ""
	}
	return match
}

func (r *Reader) followOpenFile(next string) {
	old := r.path.Peek()
	next = cleanPath(next)
	if old == "" || next == "" || samePath(old, next) {
		return
	}
	r.history.ReplacePath(old, next)
	r.tabsRenamed(old, next)
	r.renameMarks(old, next)
	r.navRename(old, next)
	r.path.Set(next)
	r.dir = filepath.Dir(next)
	if r.expanded == nil {
		r.expanded = map[string]bool{}
	}
	expandAncestors(r.rootDir, next, r.expanded)
	r.last = next
	if r.persist {
		r.recent.Set(replaceRecent(r.recent.Peek(), old, next))
		r.save()
	}
	r.clearErr()
	r.retitle()
	if r.refresh != nil {
		r.refresh()
	}
	r.Reload(true)
}

func replaceRecent(list []string, old, next string) []string {
	out := make([]string, len(list))
	copy(out, list)
	for i, p := range out {
		if samePath(p, old) {
			out[i] = next
		}
	}
	return normalizeRecent(out)
}

func (r *Reader) noteImageFiles() {
	r.imageFiles = r.currentImageFiles()
}

func (r *Reader) imageFilesChanged() bool {
	now := r.currentImageFiles()
	if len(now) != len(r.imageFiles) {
		return true
	}
	for path, stamp := range now {
		prev, ok := r.imageFiles[path]
		if !ok || stamp.sum != prev.sum {
			return true
		}
	}
	return false
}

func (r *Reader) currentImageFiles() map[string]imageStamp {
	out := map[string]imageStamp{}
	dir := r.imageDir()
	for _, dest := range imageDests(r.source.Peek()) {
		path, ok := images.LocalFile(dest, dir)
		if !ok {
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		out[path] = imageStamp{sum: sha256.Sum256(data)}
	}
	return out
}

func imageDests(src string) []string {
	d := parseDoc(src)
	var dests []string
	for i := 1; i < d.Len(); i++ {
		b := d.Block(i)
		if b.Kind == parser.HTMLBlock {
			dests = append(dests, htmlImageDests(d.Lines(i))...)
			continue
		}
		in := d.Inlines(i)
		for k := range in {
			switch in[k].Kind {
			case parser.Image:
				if in[k].Dest != "" {
					dests = append(dests, in[k].Dest)
				}
			case parser.HTML:
				dests = append(dests, htmlImageDests(in[k].Text)...)
			}
		}
	}
	return dests
}

func htmlImageDests(raw string) []string {
	nodes, err := html.ParseFragment(strings.NewReader(raw), &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div})
	if err != nil {
		return nil
	}
	var dests []string
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && strings.EqualFold(n.Data, "img") {
			if src := attrOf(n, "src"); src != "" {
				dests = append(dests, src)
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	for _, n := range nodes {
		walk(n)
	}
	return dests
}
