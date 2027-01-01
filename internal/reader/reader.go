package reader

import (
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"

	"mdreader/internal/brand"
	"mdreader/internal/diagram"
	"mdreader/internal/doc"
	"mdreader/internal/fonts"
	"mdreader/internal/images"
	"mdreader/internal/mathtex"
	"mdreader/internal/mdview"
	"mdreader/internal/theme"
)

type Reader struct {
	math    *mathtex.Renderer
	diagram *diagram.Renderer
	images  *images.Loader

	source   *ui.Signal[string]
	shown    *ui.Signal[string]
	path     *ui.Signal[string]
	errText  *ui.Signal[string]
	theme    *ui.Signal[string]
	zoom     *ui.Signal[float32]
	line     *ui.Signal[float32]
	sidebar  *ui.Signal[bool]
	left     *ui.Signal[bool]
	right    *ui.Signal[bool]
	infoTab  *ui.Signal[bool]
	zoomHUD  *ui.Signal[bool]
	finding  *ui.Signal[bool]
	query    *ui.Signal[string]
	match    *ui.Signal[int]
	help     *ui.Signal[bool]
	gen      *ui.Signal[int]
	foundRev *ui.Signal[int]
	files    *ui.Signal[[]FileEntry]
	recent   *ui.Signal[[]string]
	words    *ui.Signal[int]
	meta     *ui.Signal[doc.FileMeta]
	heads    *ui.Signal[[]mdview.Heading]
	anchor   *ui.Signal[string]
	section  *ui.Signal[string]
	nav      *ui.Signal[int]

	history   doc.History
	opts      *mdview.Options
	md        *mdview.ViewElement
	scroll    *ui.ScrollState
	found     *ui.TextHighlight
	findInput *ui.TextInputElement
	docView   ui.Element
	win       *mygo.Window
	post      func(func())
	persist   bool
	closed    bool
	last      string
	refresh   func()
	dir       string
	rootDir   string
	expanded  map[string]bool
	leftOver  *ui.Signal[bool]
	rightOver *ui.Signal[bool]
	foldGen   *ui.Signal[int]
	findGen   int
	headMin   int
	headKids  map[int]bool
	viewW     *ui.Signal[float32]

	diskErr    bool
	modTime    time.Time
	modSize    int64
	fileID     os.FileInfo
	rootID     os.FileInfo
	imageFiles map[string]imageStamp
	headBox    map[int]ui.Element
	paneW      float32
	folded     map[string]bool
	edit       *editSession
	tabs       *tabSet
	marks      *bookmarkState
	links      *linkState
	search     *searchState
	export     *exportState
	look       *appearance
	spots      navState
	filesUI    *filesUI
	viewer     *ui.Signal[viewerState]
	outlineRev *ui.Signal[int]
}

type Options struct {
	Path    string
	Persist bool
	Math    *mathtex.Renderer
	Diagram *diagram.Renderer
	Images  *images.Loader
}

func New(o Options) *Reader {
	_ = fonts.Load()
	if o.Math == nil {
		m, err := mathtex.New()
		if err != nil {
			panic(err)
		}
		o.Math = m
	}
	if o.Diagram == nil {
		o.Diagram = diagram.New()
	}
	if o.Images == nil {
		o.Images = images.New()
	}
	st := Settings{Theme: string(theme.Light), Zoom: 1, Sidebar: true, Left: true, Right: true}
	if o.Persist {
		st = LoadSettings()
	}
	r := &Reader{
		math:       o.Math,
		diagram:    o.Diagram,
		images:     o.Images,
		source:     ui.NewSignal(""),
		shown:      ui.NewSignal(""),
		path:       ui.NewSignal(""),
		errText:    ui.NewSignal(""),
		theme:      ui.NewSignal(st.Theme),
		zoom:       ui.NewSignal(st.Zoom),
		line:       ui.NewSignal(theme.LineHeightFor("")),
		sidebar:    ui.NewSignal(st.Sidebar),
		left:       ui.NewSignal(st.Left),
		right:      ui.NewSignal(st.Right),
		infoTab:    ui.NewSignal(false),
		zoomHUD:    ui.NewSignal(false),
		finding:    ui.NewSignal(false),
		query:      ui.NewSignal(""),
		match:      ui.NewSignal(0),
		help:       ui.NewSignal(false),
		gen:        ui.NewSignal(0),
		foundRev:   ui.NewSignal(0),
		files:      ui.NewSignalFunc([]FileEntry{}, slices.Equal),
		recent:     ui.NewSignalFunc(ExistingRecent(st.Recent), slices.Equal),
		words:      ui.NewSignal(0),
		last:       st.Last,
		meta:       ui.NewSignal(doc.FileMeta{}),
		heads:      ui.NewSignalFunc([]mdview.Heading{}, slices.Equal),
		anchor:     ui.NewSignal(""),
		section:    ui.NewSignal(""),
		nav:        ui.NewSignal(0),
		scroll:     ui.NewScrollState(),
		persist:    o.Persist,
		headBox:    map[int]ui.Element{},
		folded:     map[string]bool{},
		leftOver:   ui.NewSignal(false),
		rightOver:  ui.NewSignal(false),
		foldGen:    ui.NewSignal(0),
		headKids:   map[int]bool{},
		viewW:      ui.NewSignal(float32(0)),
		expanded:   map[string]bool{},
		export:     newExport(),
		viewer:     ui.NewSignal(viewerState{}),
		outlineRev: ui.NewSignal(0),
	}
	r.loadAppearance(st.Theme)
	r.loadFilesPrefs()
	r.found = r.newHighlight()
	r.initEdit()
	r.initMarks()
	r.initLinks()
	r.initSearch()
	r.loadNav()
	r.startSession(o, st)
	r.offerDrafts()
	return r
}

func (r *Reader) SetMenuRefresh(fn func()) {
	r.refresh = fn
}

func (r *Reader) RecentFiles() []string {
	if r.recent == nil {
		return nil
	}
	return r.recent.Peek()
}

func (r *Reader) Close() {
	r.stopSearch()
	r.closed = true
	r.closeEdit()
	r.unbindAppearance()
	r.navRemember()
	r.saveNav()
	r.save()
	r.saveMarks()
}

func (r *Reader) Attach(win *mygo.Window, post func(func())) {
	r.win = win
	if post != nil {
		r.post = post
	}
	r.flushSecondInstance()
	_ = win.SetIcon(brand.IconPNG)
	r.bindAppearance()
	r.armEditClose()
}

func (r *Reader) showWelcome() {
	r.path.Set("")
	r.clearErr()
	r.dir = ""
	r.setRoot("")
	r.expanded = map[string]bool{}
	r.imageFiles = nil
	r.setSource("")
	r.files.Set(nil)
	r.meta.Set(doc.FileMeta{})
	r.heads.Set(nil)
	r.refreshLinks()
}

func (r *Reader) rebuildFiles() {
	r.retargetMarks()
	r.rebuildSidebarFiles()
}

func (r *Reader) toggleDir(path string) {
	if r.expanded == nil {
		r.expanded = map[string]bool{}
	}
	path = cleanPath(path)
	r.expanded[path] = !r.expanded[path]
	r.rebuildFiles()
}

func (r *Reader) emptyWelcome() bool {
	if r.editHoldsDoc() {
		return false
	}
	return r.path.Get() == "" && r.source.Get() == ""
}

func (r *Reader) newHighlight() *ui.TextHighlight {
	return &ui.TextHighlight{
		Terms: func() []string {
			if !r.finding.Get() {
				return nil
			}
			return []string{r.query.Get()}
		},
		Current: func() int { return r.match.Get() },
	}
}

func (r *Reader) setSource(src string) {
	r.source.Set(src)
	r.shown.Set(src)
	r.words.Set(doc.WordCount(src))
	r.line.Set(theme.LineHeightFor(src))
	r.headBox = map[int]ui.Element{}
	r.rematchMarks()
}

func (r *Reader) Open(path string, keepScroll bool) {
	if r.tabs != nil && r.tabs.wantNew && !r.tabs.switching && r.tabIndex(cleanPath(path)) == r.tabs.i {
		// The file is on screen, in the tab it would be given.
		r.tabs.wantNew = false
		return
	}
	if r.holdEditLeave(leaveOpen, path, keepScroll, "", func() { r.Open(path, keepScroll) }) {
		return
	}
	r.closeViewer()
	if r.tabsTakeOpen(path, keepScroll) {
		return
	}
	path = filepath.Clean(path)
	if abs, err := filepath.Abs(path); err == nil {
		path = abs
	}
	if isDir(path) {
		r.OpenFolder(path)
		return
	}
	if !isMarkdown(path) {
		r.setErr("只能打开 Markdown 文件")
		if r.path.Peek() == "" && r.source.Peek() == "" {
			r.setSource("# 无法打开文件\n\n只能打开 Markdown 文件。\n")
		}
		r.resumeEdit()
		return
	}
	d, err := doc.Load(path)
	if err != nil {
		r.setErr("无法读取文件：" + err.Error())
		if r.path.Peek() == "" && r.source.Peek() == "" {
			r.setSource("# 无法打开文件\n\n" + err.Error() + "\n")
		}
		r.resumeEdit()
		return
	}
	same := r.path.Peek() != "" && samePath(path, r.path.Peek())
	keep := keepScroll || (same && r.anchor.Peek() == "")
	r.navLeave()
	y := float32(0)
	if keep {
		y = r.viewY()
	}
	if r.path.Peek() != "" && samePath(r.history.Current(), r.path.Peek()) && !r.spots.stepping {
		r.history.SetScroll(r.viewY())
	}
	r.path.Set(d.Path)
	r.clearErr()
	r.dir = filepath.Dir(d.Path)
	if r.rootDir == "" || !insideRoot(r.rootDir, d.Path) {
		r.setRoot(r.dir)
		r.expanded = map[string]bool{}
	} else {
		if r.expanded == nil {
			r.expanded = map[string]bool{}
		}
		expandAncestors(r.rootDir, d.Path, r.expanded)
	}
	r.setSource(d.Source)
	r.history.Push(d.Path)
	r.nav.Update(func(n int) int { return n + 1 })
	r.rebuildFiles()
	r.last = d.Path
	if r.persist {
		r.recent.Set(ExistingRecent(PushRecent(r.recent.Peek(), d.Path)))
		r.save()
	}
	if r.refresh != nil {
		r.refresh()
	}
	if info, e := os.Stat(d.Path); e == nil {
		r.modTime, r.modSize = info.ModTime(), info.Size()
	}
	r.noteFileID(d.Path)
	r.noteImageFiles()
	r.meta.Set(doc.ReadMeta(d.Path))
	r.gen.Update(func(n int) int { return n + 1 })
	r.leftOver.Set(false)
	r.rightOver.Set(false)
	if keep {
		r.restoreScroll(y)
	} else if r.anchor.Peek() == "" {
		r.viewTo(0)
	}
	r.editOpened()
	r.navArrive()
	if r.persist {
		r.saveNav()
	}
	r.retitle()
	r.refreshLinks()
	r.tabsDidOpen()
}

func (r *Reader) restoreScroll(y float32) {
	r.viewTo(y)
	if r.post != nil {
		r.post(func() { r.viewTo(y) })
	}
}

func (r *Reader) OpenFolder(dir string) {
	dir = cleanPath(dir)
	if dir == "" || !isDir(dir) {
		r.setErr("无法打开文件夹")
		return
	}
	r.clearErr()
	r.setRoot(dir)
	r.expanded = map[string]bool{}
	r.rebuildFiles()
	if r.persist {
		r.save()
	}
	if r.refresh != nil {
		r.refresh()
	}
	r.refreshLinks()
}

func (r *Reader) Reload(keepScroll bool) {
	if r.editDirty() {
		r.editReloaded()
		return
	}
	r.rebuildFiles()
	p := r.path.Peek()
	if p == "" {
		return
	}
	d, err := doc.Load(p)
	if err != nil {
		r.retargetMissingRoot()
		if next := r.locatedOpenFile(); next != "" {
			r.followOpenFile(next)
			return
		}
		p = r.path.Peek()
		d, err = doc.Load(p)
		if err != nil {
			r.setDiskErr(err)
			return
		}
	}
	y := r.viewY()
	r.clearErr()
	r.setSource(d.Source)
	if r.rootDir == "" && d.Path != "" {
		r.setRoot(filepath.Dir(d.Path))
	}
	r.rebuildFiles()
	r.words.Set(doc.WordCount(d.Source))
	if info, e := os.Stat(d.Path); e == nil {
		r.modTime, r.modSize = info.ModTime(), info.Size()
	}
	r.noteFileID(d.Path)
	r.noteImageFiles()
	r.meta.Set(doc.ReadMeta(d.Path))
	r.gen.Update(func(n int) int { return n + 1 })
	if keepScroll {
		r.restoreScroll(y)
	}
	r.refreshLinks()
}

func (r *Reader) OpenDefaultApps() {
	_ = mygo.Shell.OpenExternal("ms-settings:defaultapps")
}

func (r *Reader) AssociateMarkdown() {
	_ = RegisterExplorer()
}

func (r *Reader) dropMissingRecent() {
	next := ExistingRecent(r.recent.Peek())
	if slices.Equal(next, r.recent.Peek()) {
		return
	}
	r.recent.Set(next)
	if r.persist {
		r.save()
	}
	if r.refresh != nil {
		r.refresh()
	}
}

func (r *Reader) ClearRecent() {
	if len(r.recent.Peek()) == 0 {
		return
	}
	r.recent.Set([]string{})
	r.save()
	if r.refresh != nil {
		r.refresh()
	}
}

func (r *Reader) OpenDialog() {
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:  r.win,
			Title:   "打开 Markdown",
			Filters: []mygo.FileFilter{{Name: "Markdown", Extensions: []string{"md", "markdown", "mdown"}}},
		})
		if err != nil || len(paths) == 0 {
			return
		}
		path := paths[0]
		if r.post != nil {
			r.post(func() { r.Open(path, false) })
			return
		}
		r.Open(path, false)
	}()
}

func (r *Reader) OpenFolderDialog() {
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:    r.win,
			Title:     "打开文件夹",
			Directory: true,
		})
		if err != nil || len(paths) == 0 {
			return
		}
		path := paths[0]
		if r.post != nil {
			r.post(func() { r.OpenFolder(path) })
			return
		}
		r.OpenFolder(path)
	}()
}

func (r *Reader) OpenFind() {
	if r.editFind() {
		return
	}
	r.finding.Set(true)
	if r.findInput != nil {
		r.findInput.Focus()
	}
}

func (r *Reader) closeFind() {
	r.finding.Set(false)
	r.query.Set("")
	r.match.Set(0)
	if r.docView.Valid() {
		r.docView.Focus()
	}
}

func (r *Reader) ToggleSidebar() {
	if r.fullscreenLocksSidebars() {
		return
	}
	on := !(r.left.Peek() || r.right.Peek())
	r.left.Set(on)
	r.right.Set(on)
	r.sidebar.Set(on)
	r.navHoldPlace()
	r.navReflow()
	r.save()
}

func (r *Reader) windowWidth() float32 {
	if r.viewW != nil {
		if w := r.viewW.Peek(); w > 0 {
			return w
		}
	}
	if r.win != nil {
		w, _ := r.win.Size()
		if w > 0 {
			return float32(w)
		}
	}
	return 0
}

func (r *Reader) ToggleLeft() {
	if r.fullscreenLocksSidebars() {
		return
	}
	w := r.windowWidth()
	if w > 0 && w < 720 {
		r.leftOver.Set(!r.leftOver.Peek())
		return
	}
	r.left.Set(!r.left.Peek())
	r.leftOver.Set(false)
	r.sidebar.Set(r.left.Peek() || r.right.Peek())
	r.navHoldPlace()
	r.navReflow()
	r.save()
}

func (r *Reader) ToggleRight() {
	if r.fullscreenLocksSidebars() {
		return
	}
	w := r.windowWidth()
	if w > 0 && w < 960 {
		r.rightOver.Set(!r.rightOver.Peek())
		if r.rightOver.Peek() {
			r.infoTab.Set(false)
		}
		return
	}
	r.right.Set(!r.right.Peek())
	r.rightOver.Set(false)
	r.sidebar.Set(r.left.Peek() || r.right.Peek())
	r.navHoldPlace()
	r.navReflow()
	r.save()
}

func (r *Reader) ToggleTheme() {
	if r.takeAppearanceThemeToggle() {
		return
	}
	y := r.viewY()
	r.theme.Set(string(theme.Next(theme.Parse(r.theme.Peek()))))
	r.gen.Update(func(n int) int { return n + 1 })
	r.restoreScroll(y)
	r.applyChrome()
	r.noteAppearanceTheme()
	r.save()
}

func (r *Reader) ZoomIn() {
	if r.zoomViewer(1.1) {
		return
	}
	r.setZoom(r.zoom.Peek() * 1.1)
}
func (r *Reader) ZoomOut() {
	if r.zoomViewer(1 / 1.1) {
		return
	}
	r.setZoom(r.zoom.Peek() / 1.1)
}
func (r *Reader) ZoomReset() {
	if r.viewerOpen() {
		r.resetViewer()
		return
	}
	r.setZoom(1)
}

func (r *Reader) setZoom(z float32) {
	if z < 0.5 {
		z = 0.5
	}
	if z > 3 {
		z = 3
	}
	r.navHoldZoom()
	r.zoom.Set(z)
	r.zoomHUD.Set(z < 0.995 || z > 1.005)
	r.navReflow()
	r.save()
}

func (r *Reader) ToggleHelp() { r.help.Set(!r.help.Peek()) }

func (r *Reader) Back() {
	if r.holdEditLeave(leaveBack, "", false, "", r.Back) {
		return
	}
	if !r.history.CanBack() {
		return
	}
	r.stepHistory(r.history.Back, r.history.Forward)
}

func (r *Reader) Forward() {
	if r.holdEditLeave(leaveForward, "", false, "", r.Forward) {
		return
	}
	if !r.history.CanForward() {
		return
	}
	r.stepHistory(r.history.Forward, r.history.Back)
}

func (r *Reader) stepHistory(move, undo func() string) {
	anchor := r.anchor.Peek()
	r.anchor.Set("")
	r.navBeginStep()
	defer r.navEndStep()
	r.history.SetScroll(r.viewY())
	target := move()
	r.openFromHistory(target)
	if samePath(r.path.Peek(), target) {
		r.spots.pending = nil
		r.spots.hold = false
		r.restoreScroll(r.history.Scroll())
		return
	}
	undo()
	r.anchor.Set(anchor)
}

func (r *Reader) Follow(href string) bool {
	if r.tabsFollow(href) {
		return true
	}
	link := doc.Resolve(r.path.Peek(), href)
	switch link.Kind {
	case doc.KindAnchor:
		return r.followHash(href)
	case doc.KindExternal:
		return false
	case doc.KindLocalDoc:
		if r.holdEditLeave(leaveFollow, link.Path, false, href, func() { r.Follow(href) }) {
			return true
		}
		before := r.path.Peek()
		r.anchor.Set(link.Anchor)
		r.Open(link.Path, false)
		if r.path.Peek() == before && r.errText.Peek() != "" {
			r.anchor.Set("")
		}
		return true
	default:
		return true
	}
}

func (r *Reader) setErr(msg string) {
	r.diskErr = false
	r.errText.Set(msg)
}

func (r *Reader) clearErr() {
	r.diskErr = false
	r.errText.Set("")
}

func (r *Reader) setDiskErr(err error) {
	r.diskErr = true
	r.errText.Set("无法读取文件：" + err.Error())
}

func (r *Reader) imageDir() string {
	if r.dir != "" {
		return r.dir
	}
	return "."
}

func (r *Reader) spec() theme.Spec {
	return theme.Of(theme.Parse(r.theme.Get()))
}

func (r *Reader) save() {
	if !r.persist {
		return
	}
	SaveSettings(Settings{
		Theme:      r.theme.Peek(),
		Zoom:       r.zoom.Peek(),
		Sidebar:    r.left.Peek() || r.right.Peek(),
		Left:       r.left.Peek(),
		Right:      r.right.Peek(),
		Last:       r.last,
		LastFolder: r.rootDir,
		Recent:     r.recent.Peek(),
	})
	r.saveTabs()
	r.saveAppearance()
	r.saveNav()
	r.saveFilesPrefs()
}

func (r *Reader) retitle() {
	if r.applyEditTitle() {
		return
	}
	if r.win == nil {
		return
	}
	base := ""
	if p := r.path.Peek(); p != "" {
		base = filepath.Base(p)
	}
	r.win.SetTitle(brand.WindowTitle(base))
}

func (r *Reader) applyChrome() {
	if r.applyAppearanceChrome() {
		return
	}
	if r.win == nil {
		return
	}
	spec := theme.Of(theme.Parse(r.theme.Peek()))
	if spec.Name == theme.Dark {
		mygo.Theme.SetSource(mygo.ThemeDark)
	} else {
		mygo.Theme.SetSource(mygo.ThemeLight)
	}
	_ = r.win.SetBackgroundColor(spec.Chrome)
}

func (r *Reader) makeOptions() *mdview.Options {
	spec := theme.Of(theme.Parse(r.theme.Peek()))
	md := *spec.Markdown
	z := r.zoom.Peek()
	if z <= 0 {
		z = 1
	}
	md.FontSize = spec.FontSize * z
	md.LineHeight = theme.LineHeightFor(r.source.Peek())
	md.Measure = 0
	md.WideMeasure = 0
	o := &mdview.Options{
		Theme: &md,
		OnLink: func(url string) bool {
			return r.Follow(url)
		},
		OnLinkNewTab: r.followNewTab,
		LoadImage: func(raw string) (ui.ImageSource, error) {
			return r.images.Load(raw, r.imageDir())
		},
		OnImage: r.openViewerImage,
		Math: func(tex string) {
			r.showMath(tex, md.FontSize*1.2)
		},
		InlineMath: func(tex string, size float32) (mdview.InlineObject, bool) {
			return r.inlineMath(tex, size)
		},
		HTML: func(html string) { r.renderHTML(html) },
		Anchor: func() string {
			return r.anchor.Get()
		},
		AnchorBlock: func(d *parser.Document, name string) int {
			return headingAnchorBlock(d, name)
		},
		OnLaidOut: func(i int, el ui.Element) {
			r.headBox[i] = el
			r.noteMarkBlock(i, el)
			r.trackSection()
		},
		Code: map[string]func(*mdview.CodeBlockView){
			"mermaid": func(b *mdview.CodeBlockView) {
				ui.Dynamic(func() {
					if b.Open() {
						mdview.DefaultCodeBlock(b)
						return
					}
					r.showDiagram(b.Code())
				})
			},
		},
		LinkMenu: r.fillLinkMenu,
		Menu:     func(m *ui.Menu, selection string) { r.fillDocMenu(m, r.docSelection()) },
	}
	o.Extensions = parser.Default | parser.ExtDollarMath | parser.ExtFrontmatter
	o.EnableFrontmatter()
	r.bindLinks(o)
	r.applyAppearanceOptions(o)
	return o
}

func headingAnchorBlock(d *parser.Document, name string) int {
	if dec, err := url.PathUnescape(name); err == nil {
		name = dec
	}
	return mdview.HeadingBlock(d, name)
}
