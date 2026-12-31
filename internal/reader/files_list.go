package reader

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

const (
	sortByName  = "name"
	sortByMtime = "mtime"
)

type filesPrefs struct {
	Sort string `json:"sort"`
}

type filesUI struct {
	sort       *ui.Signal[string]
	lastReveal string
}

func (r *Reader) loadFilesPrefs() {
	r.filesUI = &filesUI{sort: ui.NewSignal(sortByName)}
	if !r.persist {
		return
	}
	dir := ConfigDir()
	if dir == "" {
		return
	}
	b, err := os.ReadFile(filepath.Join(dir, "files.json"))
	if err != nil {
		return
	}
	var p filesPrefs
	if json.Unmarshal(b, &p) != nil {
		return
	}
	r.filesUI.sort.Set(normalizeSort(p.Sort))
}

func (r *Reader) saveFilesPrefs() {
	if !r.persist || r.filesUI == nil {
		return
	}
	dir := ConfigDir()
	if dir == "" {
		return
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}
	b, err := json.MarshalIndent(filesPrefs{Sort: r.fileSortMode()}, "", "  ")
	if err != nil {
		return
	}
	tmp := filepath.Join(dir, "files.json.tmp")
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return
	}
	_ = os.Rename(tmp, filepath.Join(dir, "files.json"))
}

func normalizeSort(s string) string {
	if s == sortByMtime {
		return sortByMtime
	}
	return sortByName
}

func (r *Reader) fileSortMode() string {
	if r.filesUI == nil || r.filesUI.sort == nil {
		return sortByName
	}
	return normalizeSort(r.filesUI.sort.Peek())
}

func (r *Reader) setFileSort(mode string) {
	mode = normalizeSort(mode)
	if r.filesUI == nil {
		r.filesUI = &filesUI{sort: ui.NewSignal(mode)}
	} else {
		r.filesUI.sort.Set(mode)
	}
	r.rebuildFiles()
	r.saveFilesPrefs()
	if r.refresh != nil {
		r.refresh()
	}
}

func (r *Reader) rebuildSidebarFiles() {
	prev := r.files.Peek()
	var next []FileEntry
	if r.rootDir == "" {
		next = nil
	} else {
		if r.expanded == nil {
			r.expanded = map[string]bool{}
		}
		next = r.listSidebarFiles()
	}
	r.files.Set(next)
	if r.refresh != nil && !fileEntriesEqual(prev, next) {
		r.refresh()
	}
}

func fileEntriesEqual(a, b []FileEntry) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func (r *Reader) listSidebarFiles() []FileEntry {
	if r.filesUI != nil && r.filesUI.sort != nil {
		_ = r.filesUI.sort.Get()
	}
	return listTree(r.rootDir, r.path.Peek(), r.expanded, r.fileSortMode())
}

func listTree(root, current string, expanded map[string]bool, mode string) []FileEntry {
	root = cleanPath(root)
	if root == "" {
		return nil
	}
	current = cleanPath(current)
	mode = normalizeSort(mode)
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
		sortDirEntries(dirs, mode)
		sortDirEntries(files, mode)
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

func sortDirEntries(ents []os.DirEntry, mode string) {
	sort.SliceStable(ents, func(i, j int) bool {
		if mode == sortByMtime {
			ti, tj := entryModTime(ents[i]), entryModTime(ents[j])
			if !ti.Equal(tj) {
				return ti.After(tj)
			}
		}
		return naturalLess(ents[i].Name(), ents[j].Name())
	})
}

func entryModTime(e os.DirEntry) time.Time {
	info, err := e.Info()
	if err != nil {
		return time.Time{}
	}
	return info.ModTime()
}

func naturalLess(a, b string) bool {
	return naturalCompare(a, b) < 0
}

func naturalCompare(a, b string) int {
	ar := []rune(a)
	br := []rune(b)
	i, j := 0, 0
	for i < len(ar) && j < len(br) {
		if asciiDigit(ar[i]) && asciiDigit(br[j]) {
			ni, i2 := readNumber(ar, i)
			nj, j2 := readNumber(br, j)
			if ni != nj {
				if ni < nj {
					return -1
				}
				return 1
			}
			i, j = i2, j2
			continue
		}
		ai, bj := unicode.ToLower(ar[i]), unicode.ToLower(br[j])
		if ai != bj {
			if ai < bj {
				return -1
			}
			return 1
		}
		i++
		j++
	}
	switch {
	case i < len(ar):
		return 1
	case j < len(br):
		return -1
	default:
		return 0
	}
}

func readNumber(rs []rune, i int) (n int, next int) {
	for i < len(rs) && asciiDigit(rs[i]) {
		n = n*10 + int(rs[i]-'0')
		if n > 1e12 {
			n = 1e12
		}
		i++
	}
	return n, i
}

func asciiDigit(r rune) bool {
	return r >= '0' && r <= '9'
}

func sidebarFilePaths(entries []FileEntry) []string {
	var out []string
	for _, e := range entries {
		if !e.Dir {
			out = append(out, e.Path)
		}
	}
	return out
}

func (r *Reader) neighborFile(delta int) string {
	entries := r.files.Peek()
	paths := sidebarFilePaths(entries)
	if len(paths) == 0 {
		return ""
	}
	cur := r.path.Peek()
	idx := -1
	for i, p := range paths {
		if samePath(p, cur) {
			idx = i
			break
		}
	}
	if idx >= 0 {
		next := idx + delta
		if next < 0 || next >= len(paths) {
			return ""
		}
		return paths[next]
	}
	if cur == "" {
		if delta > 0 {
			return paths[0]
		}
		return paths[len(paths)-1]
	}
	folder := collapsedFolderIndex(entries, cur)
	if folder < 0 {
		return ""
	}
	if delta > 0 {
		for i := folder + 1; i < len(entries); i++ {
			if !entries[i].Dir {
				return entries[i].Path
			}
		}
		return ""
	}
	for i := folder - 1; i >= 0; i-- {
		if !entries[i].Dir {
			return entries[i].Path
		}
	}
	return ""
}

func collapsedFolderIndex(entries []FileEntry, cur string) int {
	folder := -1
	for i, e := range entries {
		if e.Dir && insideRoot(e.Path, cur) {
			folder = i
		}
	}
	return folder
}

func (r *Reader) OpenPrevFile() {
	if p := r.neighborFile(-1); p != "" {
		r.Open(p, false)
	}
}

func (r *Reader) OpenNextFile() {
	if p := r.neighborFile(1); p != "" {
		r.Open(p, false)
	}
}

func (r *Reader) filesCommands() []Command {
	return []Command{
		{ID: "prev-file", Label: "上一篇", Shortcut: "Alt+PageUp", Mods: ui.Alt, Key: ui.KeyPageUp, Run: r.OpenPrevFile},
		{ID: "next-file", Label: "下一篇", Shortcut: "Alt+PageDown", Mods: ui.Alt, Key: ui.KeyPageDown, Run: r.OpenNextFile},
		{ID: "sort-name", Label: "按名称排序", Run: func() { r.setFileSort(sortByName) }},
		{ID: "sort-mtime", Label: "按修改时间排序", Run: func() { r.setFileSort(sortByMtime) }},
	}
}

func (r *Reader) fillFilesMenu(m *ui.Menu) {
	m.Separator()
	prev := r.neighborFile(-1) != ""
	next := r.neighborFile(1) != ""
	m.Item("上一篇").Trailing("Alt+PageUp").Disabled(!prev).OnClick(r.OpenPrevFile)
	m.Item("下一篇").Trailing("Alt+PageDown").Disabled(!next).OnClick(r.OpenNextFile)
	m.Separator()
	mode := r.fileSortMode()
	m.Item("按名称排序").Radio(mode == sortByName).OnClick(func() { r.setFileSort(sortByName) })
	m.Item("按修改时间排序").Radio(mode == sortByMtime).OnClick(func() { r.setFileSort(sortByMtime) })
}

func FilesViewItems(r *Reader) []*mygo.MenuItem {
	mode := r.fileSortMode()
	return []*mygo.MenuItem{
		{Label: "按名称排序", Type: mygo.MenuItemRadio, Checked: mode == sortByName, Click: func(*mygo.MenuItem, *mygo.Window) { r.setFileSort(sortByName) }},
		{Label: "按修改时间排序", Type: mygo.MenuItemRadio, Checked: mode == sortByMtime, Click: func(*mygo.MenuItem, *mygo.Window) { r.setFileSort(sortByMtime) }},
	}
}

func FilesGotoItems(r *Reader) []*mygo.MenuItem {
	return []*mygo.MenuItem{
		{Label: "上一篇", Accelerator: "Alt+PageUp", Disabled: r.neighborFile(-1) == "", Click: func(*mygo.MenuItem, *mygo.Window) { r.OpenPrevFile() }},
		{Label: "下一篇", Accelerator: "Alt+PageDown", Disabled: r.neighborFile(1) == "", Click: func(*mygo.MenuItem, *mygo.Window) { r.OpenNextFile() }},
	}
}
