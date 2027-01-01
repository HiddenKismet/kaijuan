package reader

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mdreader/internal/doc"
)

// tab holds one document's path, history and scroll. The live Reader
// fields are the active tab; switchTab writes them back through Open.
type tab struct {
	path    string
	history doc.History
	scroll  float32
}

type tabSet struct {
	items      []tab
	i          int
	rev        *ui.Signal[int]
	wantNew    bool
	switching  bool
	historyNav bool
	restored   bool
	pendingMu  sync.Mutex
	pending    []pendingLaunch
}

type pendingLaunch struct {
	args []string
	wd   string
}

type tabsFile struct {
	Active int       `json:"active"`
	Tabs   []tabFile `json:"tabs"`
}

type tabFile struct {
	Path    string    `json:"path"`
	Scroll  float32   `json:"scroll"`
	History []string  `json:"history,omitempty"`
	Index   int       `json:"index"`
	Scrolls []float32 `json:"scrolls,omitempty"`
}

type tabRow struct {
	Index   int
	Path    string
	Name    string
	Current bool
}

func (r *Reader) startSession(o Options, st Settings) {
	r.initTabs()
	restored := r.restoreTabs()
	if o.Path != "" && !restored {
		r.Open(o.Path, false)
	} else if o.Persist && !restored {
		opened := false
		if st.Last != "" {
			if _, err := os.Stat(st.Last); err == nil {
				r.Open(st.Last, false)
				opened = true
			}
		}
		if !opened {
			r.showWelcome()
			if st.LastFolder != "" && isDir(st.LastFolder) {
				r.OpenFolder(st.LastFolder)
			}
		}
	} else if !restored {
		r.showWelcome()
	}
	r.finishTabs(o)
}

func (r *Reader) initTabs() {
	r.tabs = &tabSet{
		items: []tab{{}},
		rev:   ui.NewSignal(0),
	}
}

func (r *Reader) restoreTabs() bool {
	if r.tabs == nil || !r.persist {
		return false
	}
	saved, ok := loadTabsFile()
	if !ok {
		return false
	}
	var items []tab
	active := 0
	for i, st := range saved.Tabs {
		path := cleanPath(st.Path)
		if path != "" {
			if _, err := os.Stat(path); err != nil {
				continue
			}
		}
		var h doc.History
		h.Load(st.History, st.Index, st.Scrolls)
		if i == saved.Active {
			active = len(items)
		}
		items = append(items, tab{path: path, history: h, scroll: st.Scroll})
	}
	if len(items) == 0 {
		return false
	}
	if active >= len(items) {
		active = len(items) - 1
	}
	r.tabs.items = items
	r.tabs.i = active
	r.tabs.restored = true
	r.showTab(active)
	r.bumpTabs()
	return true
}

func (r *Reader) finishTabs(o Options) {
	if r.tabs == nil {
		r.initTabs()
	}
	if o.Path != "" && r.tabs.restored {
		r.OpenInNewTab(o.Path)
	}
	r.syncActiveTab()
}

func (r *Reader) tabsTakeOpen(path string, keepScroll bool) bool {
	if r.tabs == nil {
		r.initTabs()
	}
	if r.tabs.switching || r.tabs.historyNav {
		return false
	}
	path = cleanPath(path)
	if path == "" || isDir(path) || !isMarkdown(path) {
		return false
	}
	wantNew := r.tabs.wantNew
	r.tabs.wantNew = false
	if i := r.tabIndex(path); i >= 0 {
		if i == r.tabs.i && !wantNew {
			return false
		}
		r.switchTab(i)
		return true
	}
	if wantNew && r.path.Peek() != "" {
		if samePath(r.history.Current(), r.path.Peek()) {
			r.history.SetScroll(r.viewY())
		}
		r.saveActiveTab()
		r.tabs.items = append(r.tabs.items, tab{})
		r.tabs.i = len(r.tabs.items) - 1
		r.history = doc.History{}
		r.viewTo(0)
		r.bumpTabs()
	}
	return false
}

func (r *Reader) tabsDidOpen() {
	if r.tabs == nil || r.tabs.switching {
		return
	}
	r.syncActiveTab()
	r.refreshHeadsSoon()
}

func (r *Reader) openFromHistory(path string) {
	if r.tabs == nil {
		r.initTabs()
	}
	r.tabs.historyNav = true
	defer func() { r.tabs.historyNav = false }()
	r.Open(path, false)
}

func (r *Reader) chromeBottom() float32 {
	h := float32(36)
	if r.showTabBar() {
		h += 32
	}
	return h
}

func (r *Reader) overlayTop() s.Attr {
	return s.Top(r.chromeBottom())
}

func (r *Reader) OpenInNewTab(path string) {
	if r.tabs == nil {
		r.initTabs()
	}
	r.tabs.wantNew = true
	r.Open(path, false)
}

func (r *Reader) openFileFromUI(path string) {
	if tabChord() {
		r.OpenInNewTab(path)
		return
	}
	r.Open(path, false)
}

func (r *Reader) filePointer(path string) func(ui.PointerEvent) {
	return func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerRelease && ev.Button == 2 && isMarkdown(path) {
			r.OpenInNewTab(path)
		}
	}
}

func (r *Reader) fileMenu(m *ui.Menu, path string, dir bool) {
	if dir || path == "" {
		return
	}
	m.Item("在新标签页打开").OnClick(func() { r.OpenInNewTab(path) })
}

func tabChord() (held bool) {
	defer func() {
		if recover() != nil {
			held = false
		}
	}()
	return ui.Current().Modifiers()&ui.Cmd != 0
}

func (r *Reader) tabsFollow(href string) bool {
	if !tabChord() {
		return false
	}
	return r.followNewTab(href)
}

func (r *Reader) followNewTab(href string) bool {
	link := doc.Resolve(r.path.Peek(), href)
	switch link.Kind {
	case doc.KindAnchor:
		return false
	case doc.KindExternal:
		return false
	case doc.KindLocalDoc:
		r.OpenInNewTab(link.Path)
		if link.Anchor != "" && samePath(r.path.Peek(), link.Path) {
			r.anchor.Set(link.Anchor)
		}
		return true
	default:
		return true
	}
}

func (r *Reader) tabsHTML(href string) bool {
	if !tabChord() {
		return false
	}
	return r.openHTMLNewTab(href)
}

func (r *Reader) openHTMLNewTab(href string) bool {
	if href == "" {
		return true
	}
	if r.followNewTab(href) {
		return true
	}
	if ui.SafeToOpen(href) {
		ui.Current().OpenURL(href)
	}
	return true
}

func (r *Reader) htmlPointer(href string) func(ui.PointerEvent) {
	return func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerRelease && ev.Button == 2 {
			r.openHTMLNewTab(href)
		}
	}
}

func (r *Reader) linkMenu(m *ui.Menu, dest string) {
	m.EditItems()
	m.Item("在新标签页打开").OnClick(func() { r.followNewTab(dest) })
}

func (r *Reader) tabIndex(path string) int {
	if r.tabs == nil {
		return -1
	}
	for i, t := range r.tabs.items {
		if t.path != "" && samePath(t.path, path) {
			return i
		}
		if i == r.tabs.i && r.path.Peek() != "" && samePath(r.path.Peek(), path) {
			return i
		}
	}
	return -1
}

func (r *Reader) saveActiveTab() {
	if r.tabs == nil || r.tabs.i < 0 || r.tabs.i >= len(r.tabs.items) {
		return
	}
	r.tabs.items[r.tabs.i] = tab{
		path:    r.path.Peek(),
		history: r.history.Clone(),
		scroll:  r.viewY(),
	}
}

func (r *Reader) syncActiveTab() {
	r.saveActiveTab()
	r.bumpTabs()
	r.saveTabs()
}

func (r *Reader) switchTab(i int) {
	if r.tabs == nil || i < 0 || i >= len(r.tabs.items) || i == r.tabs.i {
		return
	}
	if r.holdEditLeave(leaveOpen, "", false, "", func() { r.switchTab(i) }) {
		return
	}
	if r.path.Peek() != "" && samePath(r.history.Current(), r.path.Peek()) {
		r.history.SetScroll(r.viewY())
	}
	r.saveActiveTab()
	r.tabs.i = i
	r.showTab(i)
	r.bumpTabs()
	r.saveTabs()
}

func (r *Reader) showTab(i int) {
	t := r.tabs.items[i]
	r.history = t.history.Clone()
	r.tabs.switching = true
	defer func() { r.tabs.switching = false }()
	if t.path == "" {
		r.showWelcome()
		r.history = doc.History{}
		r.viewTo(0)
		return
	}
	r.Open(t.path, true)
	if samePath(r.path.Peek(), t.path) {
		r.restoreScroll(t.scroll)
	}
	r.refreshHeadsSoon()
}

func (r *Reader) refreshHeadsSoon() {
	fn := func() {
		if r.liveEditor() {
			r.refreshHeadsFromSource()
			return
		}
		if r.md == nil || r.emptyWelcome() {
			return
		}
		heads := r.md.Headings()
		r.indexHeads(heads)
		r.heads.Set(heads)
	}
	if r.post != nil {
		r.post(fn)
		return
	}
	fn()
}

func (r *Reader) closeTab() {
	if r.tabs == nil {
		return
	}
	r.closeTabAt(r.tabs.i)
}

func (r *Reader) closeTabAt(i int) {
	if r.tabs == nil || i < 0 || i >= len(r.tabs.items) {
		return
	}
	closingCurrent := i == r.tabs.i
	if closingCurrent && r.holdEditLeave(leaveOpen, "", false, "", func() { r.closeTabAt(i) }) {
		return
	}
	if closingCurrent && r.path.Peek() != "" && samePath(r.history.Current(), r.path.Peek()) {
		r.history.SetScroll(r.viewY())
	}
	r.saveActiveTab()
	r.tabs.items = append(r.tabs.items[:i], r.tabs.items[i+1:]...)
	if len(r.tabs.items) == 0 {
		r.tabs.items = []tab{{}}
		r.tabs.i = 0
		r.showTab(0)
		r.bumpTabs()
		r.saveTabs()
		return
	}
	next := r.tabs.i
	if i < next {
		next--
	} else if closingCurrent && next >= len(r.tabs.items) {
		next = len(r.tabs.items) - 1
	}
	if !closingCurrent {
		r.tabs.i = next
		r.bumpTabs()
		r.saveTabs()
		return
	}
	r.tabs.i = -1
	r.switchTab(next)
}

func (r *Reader) nextTab() {
	if r.tabs == nil || len(r.tabs.items) < 2 {
		return
	}
	r.switchTab((r.tabs.i + 1) % len(r.tabs.items))
}

func (r *Reader) prevTab() {
	if r.tabs == nil || len(r.tabs.items) < 2 {
		return
	}
	n := len(r.tabs.items)
	r.switchTab((r.tabs.i - 1 + n) % n)
}

func (r *Reader) bumpTabs() {
	if r.tabs != nil && r.tabs.rev != nil {
		r.tabs.rev.Update(func(n int) int { return n + 1 })
	}
}

func (r *Reader) tabRows() []tabRow {
	if r.tabs == nil {
		return nil
	}
	_ = r.tabs.rev.Get()
	out := make([]tabRow, len(r.tabs.items))
	for i, t := range r.tabs.items {
		name := "欢迎"
		path := t.path
		if i == r.tabs.i {
			path = r.path.Get()
		}
		if path != "" {
			name = filepath.Base(path)
		}
		out[i] = tabRow{Index: i, Path: path, Name: name, Current: i == r.tabs.i}
	}
	return out
}

func (r *Reader) showTabBar() bool {
	if r.tabs == nil {
		return false
	}
	_ = r.tabs.rev.Get()
	return len(r.tabs.items) > 1
}

func (r *Reader) tabsRenamed(old, next string) {
	if r.tabs == nil {
		return
	}
	for i := range r.tabs.items {
		if samePath(r.tabs.items[i].path, old) {
			r.tabs.items[i].path = next
		}
		r.tabs.items[i].history.ReplacePath(old, next)
	}
	r.bumpTabs()
	r.saveTabs()
}

func (r *Reader) tabCommands() []Command {
	return []Command{
		{ID: "tab-close", Label: "关闭标签页", Shortcut: "Ctrl+W", Mods: ui.Cmd, Key: ui.KeyW, Run: r.closeTab},
		{ID: "tab-next", Label: "下一个标签页", Shortcut: "Ctrl+Tab", Mods: ui.Cmd, Key: ui.KeyTab, Run: r.nextTab},
		{ID: "tab-prev", Label: "上一个标签页", Shortcut: "Ctrl+Shift+Tab", Mods: ui.Cmd | ui.Shift, Key: ui.KeyTab, Run: r.prevTab},
	}
}

func tabsPath() string {
	dir := ConfigDir()
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, "tabs.json")
}

func loadTabsFile() (tabsFile, bool) {
	path := tabsPath()
	if path == "" {
		return tabsFile{}, false
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return tabsFile{}, false
	}
	var saved tabsFile
	if err := json.Unmarshal(b, &saved); err != nil || len(saved.Tabs) == 0 {
		return tabsFile{}, false
	}
	return saved, true
}

func (r *Reader) saveTabs() {
	if r.tabs == nil || !r.persist {
		return
	}
	r.saveActiveTab()
	path := tabsPath()
	if path == "" {
		return
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return
	}
	saved := tabsFile{Active: r.tabs.i}
	for _, t := range r.tabs.items {
		paths, index, scrolls := t.history.Snapshot()
		saved.Tabs = append(saved.Tabs, tabFile{
			Path: t.path, Scroll: t.scroll, History: paths, Index: index, Scrolls: scrolls,
		})
	}
	b, err := json.MarshalIndent(saved, "", "  ")
	if err != nil {
		return
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		_ = os.Remove(tmp)
		return
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
	}
}

// HoldInstance asks MyGo for the single-instance lock. The second process
// hands its command line to the first and should exit.
func HoldInstance() bool {
	return mygo.App.RequestSingleInstanceLock()
}

func ListenInstance(r *Reader) {
	mygo.App.OnSecondInstance(func(args []string, wd string) {
		r.openSecondInstance(args, wd)
	})
}

// ListenOpenFiles opens the files Finder hands the app, in tabs as those of
// a second instance. Call it before the app runs, to get the file that the
// app was launched with.
func ListenOpenFiles(r *Reader) {
	mygo.App.OnOpenFiles(func(paths []string) { r.openSecondInstance(paths, "") })
}

func LaunchFiles(args []string, wd string) []string {
	var out []string
	for _, arg := range args {
		arg = strings.TrimSpace(arg)
		if arg == "" || strings.HasPrefix(arg, "-") {
			continue
		}
		if !filepath.IsAbs(arg) {
			if wd == "" {
				wd, _ = os.Getwd()
			}
			arg = filepath.Join(wd, arg)
		}
		out = append(out, cleanPath(arg))
	}
	return out
}

func (r *Reader) openSecondInstance(args []string, wd string) {
	if r.tabs == nil {
		r.initTabs()
	}
	if r.win == nil && r.post == nil {
		r.tabs.pendingMu.Lock()
		r.tabs.pending = append(r.tabs.pending, pendingLaunch{args: args, wd: wd})
		r.tabs.pendingMu.Unlock()
		return
	}
	run := func() { r.applySecondInstance(args, wd) }
	if r.post != nil {
		r.post(run)
		return
	}
	run()
}

func (r *Reader) flushSecondInstance() {
	if r.tabs == nil {
		return
	}
	r.tabs.pendingMu.Lock()
	pending := r.tabs.pending
	r.tabs.pending = nil
	r.tabs.pendingMu.Unlock()
	// The view may be up already. Opening a file outside its turn lays the
	// page out halfway, and leaves it scrolled to the end.
	for _, p := range pending {
		r.openSecondInstance(p.args, p.wd)
	}
}

func (r *Reader) applySecondInstance(args []string, wd string) {
	r.focusWindow()
	for _, path := range LaunchFiles(args, wd) {
		if isDir(path) {
			r.OpenFolder(path)
			continue
		}
		if isMarkdown(path) {
			r.OpenInNewTab(path)
		}
	}
}

func (r *Reader) focusWindow() {
	if r.win == nil {
		return
	}
	if r.win.IsMinimized() {
		r.win.Restore()
	}
	r.win.Show()
	r.win.Focus()
}

func TabFileMenu(r *Reader, items []*mygo.MenuItem) []*mygo.MenuItem {
	cmds := map[string]Command{}
	for _, c := range r.ExportedCommands() {
		cmds[c.ID] = c
	}
	closeTab := cmds["tab-close"]
	acc := strings.ReplaceAll(closeTab.Shortcut, "Ctrl+", "CmdOrCtrl+")
	item := &mygo.MenuItem{Label: closeTab.Label, Accelerator: acc, Click: func(*mygo.MenuItem, *mygo.Window) { closeTab.Run() }}
	return append(items, item)
}

func TabGoMenu(r *Reader) []*mygo.MenuItem {
	var out []*mygo.MenuItem
	for _, c := range r.ExportedCommands() {
		if c.ID != "tab-next" && c.ID != "tab-prev" {
			continue
		}
		cmd := c
		acc := strings.ReplaceAll(cmd.Shortcut, "Ctrl+", "CmdOrCtrl+")
		out = append(out, &mygo.MenuItem{Label: cmd.Label, Accelerator: acc, Click: func(*mygo.MenuItem, *mygo.Window) { cmd.Run() }})
	}
	return out
}
