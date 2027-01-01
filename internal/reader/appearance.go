package reader

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"mdreader/internal/mdview"
	"mdreader/internal/theme"
)

const (
	themePrefLight  = "light"
	themePrefDark   = "dark"
	themePrefSystem = "system"
)

type appearanceFile struct {
	Theme              string `json:"theme,omitempty"`
	AlwaysOnTop        bool   `json:"alwaysOnTop,omitempty"`
	WrapCode           bool   `json:"wrapCode,omitempty"`
	PreserveLineBreaks bool   `json:"preserveLineBreaks,omitempty"`
	FullWidth          bool   `json:"fullWidth,omitempty"`
}

type appearance struct {
	pref       string
	onTop      *ui.Signal[bool]
	wrap       *ui.Signal[bool]
	breaks     *ui.Signal[bool]
	wide       *ui.Signal[bool]
	full       *ui.Signal[bool]
	tick       *ui.Signal[int]
	ready      bool
	systemDark func() bool
	off        []func()
}

func parseThemePref(name string) string {
	switch name {
	case themePrefDark, themePrefSystem:
		return name
	default:
		return themePrefLight
	}
}

func appearancePath() string {
	dir := ConfigDir()
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, "appearance.json")
}

func loadAppearanceFile() (appearanceFile, bool) {
	path := appearancePath()
	if path == "" {
		return appearanceFile{}, false
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return appearanceFile{}, false
	}
	var f appearanceFile
	if json.Unmarshal(b, &f) != nil {
		return appearanceFile{}, false
	}
	if f.Theme != "" {
		f.Theme = parseThemePref(f.Theme)
	}
	return f, true
}

func saveAppearanceFile(f appearanceFile) {
	path := appearancePath()
	if path == "" {
		return
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return
	}
	b, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return
	}
	_ = os.Rename(tmp, path)
}

func (r *Reader) loadAppearance(savedTheme string) {
	pref := parseThemePref(savedTheme)
	var file appearanceFile
	ok := false
	if r.persist {
		file, ok = loadAppearanceFile()
	}
	if ok && file.Theme != "" {
		pref = file.Theme
	}
	r.look = &appearance{
		pref:   pref,
		onTop:  ui.NewSignal(ok && file.AlwaysOnTop),
		wrap:   ui.NewSignal(ok && file.WrapCode),
		breaks: ui.NewSignal(ok && file.PreserveLineBreaks),
		wide:   ui.NewSignal(ok && file.FullWidth),
		full:   ui.NewSignal(false),
		tick:   ui.NewSignal(0),
	}
	r.applyResolvedTheme()
}

func (r *Reader) saveAppearance() {
	if !r.persist || r.look == nil {
		return
	}
	saveAppearanceFile(appearanceFile{
		Theme:              r.look.pref,
		AlwaysOnTop:        r.look.onTop.Peek(),
		WrapCode:           r.look.wrap.Peek(),
		PreserveLineBreaks: r.look.breaks.Peek(),
		FullWidth:          r.look.wide.Peek(),
	})
}

func (r *Reader) bumpAppearance() {
	if r.look == nil || r.look.tick == nil {
		return
	}
	r.look.tick.Update(func(n int) int { return n + 1 })
}

func (r *Reader) appearanceTick() int {
	if r.look == nil || r.look.tick == nil {
		return 0
	}
	return r.look.tick.Get()
}

func resolvedTheme(pref string, systemDark bool) string {
	if pref == themePrefSystem {
		if systemDark {
			return string(theme.Dark)
		}
		return string(theme.Light)
	}
	if pref == themePrefDark {
		return string(theme.Dark)
	}
	return string(theme.Light)
}

func (r *Reader) applyResolvedTheme() {
	if r.look == nil {
		return
	}
	dark := false
	if r.look.pref == themePrefSystem && r.look.systemDark != nil {
		dark = r.look.systemDark()
	}
	next := resolvedTheme(r.look.pref, dark)
	if r.theme.Peek() != next {
		y := float32(0)
		if r.scroll != nil {
			y = r.viewY()
		}
		r.theme.Set(next)
		r.gen.Update(func(n int) int { return n + 1 })
		if r.scroll != nil {
			r.restoreScroll(y)
		}
	}
	r.applyChrome()
}

func (r *Reader) setThemePref(pref string) {
	if r.look == nil {
		r.loadAppearance(pref)
	}
	r.look.pref = parseThemePref(pref)
	r.applyResolvedTheme()
	r.save()
	r.saveAppearance()
	if r.refresh != nil {
		r.refresh()
	}
}

func (r *Reader) takeAppearanceThemeToggle() bool {
	if r.look == nil {
		return false
	}
	if r.look.pref != themePrefSystem {
		return false
	}
	if r.theme.Peek() == string(theme.Dark) {
		r.setThemePref(themePrefLight)
	} else {
		r.setThemePref(themePrefDark)
	}
	return true
}

func (r *Reader) noteAppearanceTheme() {
	if r.look == nil {
		return
	}
	r.look.pref = parseThemePref(r.theme.Peek())
	r.saveAppearance()
	r.refreshAppearanceMenu()
}

func (r *Reader) refreshAppearanceMenu() {
	if r.refresh != nil {
		r.refresh()
	}
}

func (r *Reader) applyAppearanceChrome() bool {
	if r.look == nil || r.look.pref != themePrefSystem {
		return false
	}
	if r.win == nil {
		return true
	}
	mygo.Theme.SetSource(mygo.ThemeSystem)
	spec := theme.Of(theme.Parse(r.theme.Peek()))
	_ = r.win.SetBackgroundColor(spec.Chrome)
	return true
}

func (r *Reader) applyAppearanceOptions(o *mdview.Options) {
	if r.look == nil || o == nil {
		return
	}
	o.WrapCode = r.look.wrap.Peek()
	o.PreserveLineBreaks = r.look.breaks.Peek()
}

func (r *Reader) bindAppearance() {
	if r.look == nil {
		r.loadAppearance(r.theme.Peek())
	}
	r.look.ready = true
	r.look.systemDark = func() bool { return mygo.Theme.IsDark() }
	r.applyResolvedTheme()
	r.applyAlwaysOnTop()
	if r.win != nil {
		r.look.full.Set(r.win.IsFullScreen())
		r.look.off = append(r.look.off, r.win.OnEnterFullScreen(func() { r.enterFullscreen() }))
		r.look.off = append(r.look.off, r.win.OnLeaveFullScreen(func() { r.leaveFullscreen() }))
	}
	r.look.off = append(r.look.off, mygo.Theme.OnUpdated(func() {
		sync := func() { r.syncSystemTheme() }
		if r.post != nil {
			r.post(sync)
			return
		}
		sync()
	}))
}

func (r *Reader) unbindAppearance() {
	if r.look == nil {
		return
	}
	for _, off := range r.look.off {
		if off != nil {
			off()
		}
	}
	r.look.off = nil
	r.look.ready = false
	r.look.systemDark = nil
}

func (r *Reader) watchAppearance() {
	if r.look == nil {
		r.loadAppearance(r.theme.Peek())
	}
	_ = r.look.tick.Get()
	_ = r.look.full.Get()
	_ = r.look.wrap.Get()
	_ = r.look.breaks.Get()
	_ = r.look.wide.Get()
	_ = r.look.onTop.Get()
}

func (r *Reader) syncSystemTheme() {
	if r.look == nil || r.look.pref != themePrefSystem {
		return
	}
	r.applyResolvedTheme()
}

func (r *Reader) applyAlwaysOnTop() {
	if r.win == nil || r.look == nil {
		return
	}
	r.win.SetAlwaysOnTop(r.look.onTop.Peek())
}

func (r *Reader) ToggleAlwaysOnTop() {
	if r.look == nil {
		r.loadAppearance(r.theme.Peek())
	}
	r.look.onTop.Set(!r.look.onTop.Peek())
	r.applyAlwaysOnTop()
	r.bumpAppearance()
	r.saveAppearance()
	if r.refresh != nil {
		r.refresh()
	}
}

func (r *Reader) ToggleFullscreen() {
	if r.look == nil {
		r.loadAppearance(r.theme.Peek())
	}
	if r.win != nil {
		r.win.ToggleFullScreen()
		return
	}
	if r.look.full.Peek() {
		r.leaveFullscreen()
		return
	}
	r.enterFullscreen()
}

func (r *Reader) enterFullscreen() {
	if r.look == nil {
		return
	}
	r.look.full.Set(true)
	r.leftOver.Set(false)
	r.rightOver.Set(false)
	r.bumpAppearance()
	r.refreshAppearanceMenu()
}

func (r *Reader) leaveFullscreen() {
	if r.look == nil {
		return
	}
	r.look.full.Set(false)
	r.bumpAppearance()
	r.refreshAppearanceMenu()
}

func (r *Reader) sidebarsHidden() bool {
	return r.look != nil && r.look.full.Get()
}

func (r *Reader) fullscreenLocksSidebars() bool {
	return r.look != nil && r.look.full.Peek()
}

func (r *Reader) ToggleWrapCode() {
	if r.look == nil {
		r.loadAppearance(r.theme.Peek())
	}
	y := float32(0)
	if r.scroll != nil {
		y = r.viewY()
	}
	r.look.wrap.Set(!r.look.wrap.Peek())
	r.gen.Update(func(n int) int { return n + 1 })
	if r.scroll != nil {
		r.restoreScroll(y)
	}
	r.bumpAppearance()
	r.saveAppearance()
	if r.refresh != nil {
		r.refresh()
	}
}

func (r *Reader) TogglePreserveLineBreaks() {
	if r.look == nil {
		r.loadAppearance(r.theme.Peek())
	}
	y := float32(0)
	if r.scroll != nil {
		y = r.viewY()
	}
	r.look.breaks.Set(!r.look.breaks.Peek())
	r.gen.Update(func(n int) int { return n + 1 })
	if r.scroll != nil {
		r.restoreScroll(y)
	}
	r.bumpAppearance()
	r.saveAppearance()
	if r.refresh != nil {
		r.refresh()
	}
}

func (r *Reader) appearancePeek() int {
	if r.look == nil || r.look.tick == nil {
		return 0
	}
	return r.look.tick.Peek()
}

// ToggleFullWidth switches the page between its reading width and the whole
// pane.
func (r *Reader) ToggleFullWidth() {
	if r.look == nil {
		r.loadAppearance(r.theme.Peek())
	}
	r.look.wide.Set(!r.look.wide.Peek())
	r.saveAppearance()
	r.refreshAppearanceMenu()
}

func appearanceCommands() []commandMeta {
	return []commandMeta{
		{ID: "theme-light", Label: "浅色主题", Shortcut: "", Mods: 0, Key: 0},
		{ID: "theme-dark", Label: "深色主题", Shortcut: "", Mods: 0, Key: 0},
		{ID: "theme-system", Label: "跟随系统", Shortcut: "", Mods: 0, Key: 0},
		{ID: "always-on-top", Label: "窗口置顶", Shortcut: "Ctrl+Shift+T", Mods: ui.Cmd | ui.Shift, Key: ui.KeyT},
		{ID: "fullscreen", Label: "全屏", Shortcut: "F11", Mods: 0, Key: ui.KeyF11},
		{ID: "wrap-code", Label: "代码自动换行", Shortcut: "Alt+Z", Mods: ui.Alt, Key: ui.KeyZ},
		{ID: "preserve-breaks", Label: "保留段内换行", Shortcut: "Alt+Shift+Z", Mods: ui.Alt | ui.Shift, Key: ui.KeyZ},
		{ID: "full-width", Label: "正文铺满窗口", Shortcut: "", Mods: 0, Key: 0},
	}
}

func (r *Reader) addAppearanceRuns(run map[string]func()) {
	run["theme-light"] = func() { r.setThemePref(themePrefLight) }
	run["theme-dark"] = func() { r.setThemePref(themePrefDark) }
	run["theme-system"] = func() { r.setThemePref(themePrefSystem) }
	run["always-on-top"] = r.ToggleAlwaysOnTop
	run["fullscreen"] = r.ToggleFullscreen
	run["wrap-code"] = r.ToggleWrapCode
	run["preserve-breaks"] = r.TogglePreserveLineBreaks
	run["full-width"] = r.ToggleFullWidth
}

func (r *Reader) fillAppearanceMenu(m *ui.Menu) {
	if r.look == nil {
		r.loadAppearance(r.theme.Peek())
	}
	byID := map[string]Command{}
	for _, c := range r.commands() {
		byID[c.ID] = c
	}
	item := func(id string, checked bool) {
		c := byID[id]
		m.Item(c.Label).Trailing(c.Shortcut).Checked(checked).OnClick(c.Run)
	}
	m.Separator()
	item("theme-light", r.look.pref == themePrefLight)
	item("theme-dark", r.look.pref == themePrefDark)
	item("theme-system", r.look.pref == themePrefSystem)
	item("always-on-top", r.look.onTop.Peek())
	item("fullscreen", r.look.full.Peek())
	item("wrap-code", r.look.wrap.Peek())
	item("preserve-breaks", r.look.breaks.Peek())
	item("full-width", r.look.wide.Peek())
}

func AppearanceNativeItems(r *Reader, item func(Command) *mygo.MenuItem) []*mygo.MenuItem {
	cmds := map[string]Command{}
	for _, c := range r.ExportedCommands() {
		cmds[c.ID] = c
	}
	check := func(id string, on bool) *mygo.MenuItem {
		it := item(cmds[id])
		it.Type = mygo.MenuItemCheckbox
		it.Checked = on
		return it
	}
	pref := themePrefLight
	onTop, full, wrap, breaks, wide := false, false, false, false, false
	if r.look != nil {
		pref = r.look.pref
		onTop = r.look.onTop.Peek()
		full = r.look.full.Peek()
		wrap = r.look.wrap.Peek()
		breaks = r.look.breaks.Peek()
		wide = r.look.wide.Peek()
	}
	return []*mygo.MenuItem{
		mygo.Separator(),
		check("theme-light", pref == themePrefLight),
		check("theme-dark", pref == themePrefDark),
		check("theme-system", pref == themePrefSystem),
		check("always-on-top", onTop),
		check("fullscreen", full),
		check("wrap-code", wrap),
		check("preserve-breaks", breaks),
		check("full-width", wide),
	}
}
