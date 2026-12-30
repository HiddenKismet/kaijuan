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
	path := r.path.Peek()
	if path != "" {
		if _, err := os.Stat(path); err != nil {
			if next := r.renamedOpenFile(); next != "" {
				r.followOpenFile(next)
			}
		}
	}
	r.rebuildFiles()
	r.dropMissingRecent()
	path = r.path.Peek()
	if path == "" {
		return
	}
	info, err := os.Stat(path)
	if err != nil {
		r.errText.Set("无法读取文件：" + err.Error())
		return
	}
	mod := info.ModTime()
	size := info.Size()
	if mod.Equal(r.modTime) && size == r.modSize {
		d, err := doc.Load(path)
		if err != nil {
			r.errText.Set("无法读取文件：" + err.Error())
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
		if r.errText.Peek() != "" {
			r.errText.Set("")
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

func openFileInfo(path string) (os.FileInfo, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return f.Stat()
}

// renamedOpenFile returns the one Markdown file in the open file's folder
// that is the same file as the one the reader opened, or "".
func (r *Reader) renamedOpenFile() string {
	if r.fileID == nil {
		return ""
	}
	dir := filepath.Dir(r.path.Peek())
	ents, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	match := ""
	for _, e := range ents {
		if e.IsDir() || !isMarkdown(e.Name()) {
			continue
		}
		cand := filepath.Join(dir, e.Name())
		info, err := openFileInfo(cand)
		if err != nil || !os.SameFile(r.fileID, info) {
			continue
		}
		if match != "" {
			return ""
		}
		match = cand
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
	r.path.Set(next)
	r.dir = filepath.Dir(next)
	r.last = next
	if r.persist {
		r.recent.Set(replaceRecent(r.recent.Peek(), old, next))
		r.save()
	}
	r.errText.Set("")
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
