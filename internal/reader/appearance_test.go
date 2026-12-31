package reader

import (
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo"
	_ "github.com/egoist/mygo/locales/zh-Hans"
	"github.com/egoist/mygo/ui"

	"mdreader/internal/theme"
)

func nativeMenuChecks(r *Reader) map[string]bool {
	item := func(cmd Command) *mygo.MenuItem {
		return &mygo.MenuItem{Label: cmd.Label}
	}
	out := map[string]bool{}
	for _, it := range AppearanceNativeItems(r, item) {
		if it == nil || it.Label == "" {
			continue
		}
		out[it.Label] = it.Checked
	}
	return out
}

func TestSavedThemeAndCtrlTStillToggle(t *testing.T) {
	cfg := t.TempDir()
	t.Setenv("MDREADER_CONFIG", cfg)
	if err := os.WriteFile(filepath.Join(cfg, "settings.json"), []byte(`{"theme":"dark","zoom":1,"sidebar":true,"left":true,"right":true}`), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Persist: true})
	t.Cleanup(r.Close)
	if r.theme.Peek() != string(theme.Dark) {
		t.Fatalf("saved dark theme lost: %q", r.theme.Peek())
	}
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyT)
	if r.theme.Peek() != string(theme.Light) {
		t.Fatalf("Ctrl+T did not leave dark: %q", r.theme.Peek())
	}
	tt.Key(ui.Cmd, ui.KeyT)
	if r.theme.Peek() != string(theme.Dark) {
		t.Fatalf("Ctrl+T did not restore dark: %q", r.theme.Peek())
	}
}

func TestNativeMenuRefreshesAfterThemeAndFullscreen(t *testing.T) {
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	r := New(Options{Persist: false})
	t.Cleanup(r.Close)
	var built map[string]bool
	r.SetMenuRefresh(func() { built = nativeMenuChecks(r) })
	built = nativeMenuChecks(r)
	if !built["浅色主题"] || built["深色主题"] || built["全屏"] {
		t.Fatalf("initial native checks: %v", built)
	}
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyT)
	if r.theme.Peek() != string(theme.Dark) {
		t.Fatalf("Ctrl+T theme %q", r.theme.Peek())
	}
	if built["浅色主题"] || !built["深色主题"] {
		t.Fatalf("native menu kept the old theme check after Ctrl+T: %v", built)
	}
	tt.Key(0, ui.KeyF11)
	if !built["全屏"] {
		t.Fatalf("native menu left 全屏 unchecked after F11: %v", built)
	}
	tt.Key(0, ui.KeyF11)
	if built["全屏"] {
		t.Fatalf("native menu kept 全屏 checked after leaving fullscreen: %v", built)
	}
}

func TestFullscreenIgnoresSidebarToggles(t *testing.T) {
	cfg := t.TempDir()
	t.Setenv("MDREADER_CONFIG", cfg)
	r := New(Options{Persist: true})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 1280, 840)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !r.left.Peek() || !r.right.Peek() {
		t.Fatal("sidebars were not open at start")
	}
	tt.Key(0, ui.KeyF11)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if err := tt.Click("文件列表"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	st := LoadSettings()
	if !st.Left || !r.left.Peek() {
		t.Fatalf("fullscreen sidebar toggle rewrote left: settings=%v live=%v", st.Left, r.left.Peek())
	}
	tt.Key(ui.Cmd|ui.Shift, ui.KeyB)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	st = LoadSettings()
	if !st.Left || !r.left.Peek() {
		t.Fatalf("Ctrl+Shift+B rewrote left in fullscreen: settings=%v live=%v", st.Left, r.left.Peek())
	}
	if err := tt.Click("大纲"); err != nil {
		t.Fatal(err)
	}
	st = LoadSettings()
	if !st.Right || !r.right.Peek() {
		t.Fatalf("fullscreen outline toggle rewrote right: settings=%v live=%v", st.Right, r.right.Peek())
	}
	tt.Key(0, ui.KeyF11)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !r.left.Peek() || !tt.HasText("打开文件或文件夹后，这里列出目录。") {
		t.Fatalf("left sidebar missing after fullscreen: left=%v texts=%q", r.left.Peek(), tt.Texts())
	}
}

func TestFollowSystemThemeTracksIsDark(t *testing.T) {
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	dark := false
	r := New(Options{Persist: false})
	r.look.systemDark = func() bool { return dark }
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	r.setThemePref(themePrefSystem)
	if r.look.pref != themePrefSystem {
		t.Fatalf("pref %q", r.look.pref)
	}
	if r.theme.Peek() != string(theme.Light) {
		t.Fatalf("system light resolved to %q", r.theme.Peek())
	}
	dark = true
	r.syncSystemTheme()
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if r.theme.Peek() != string(theme.Dark) {
		t.Fatalf("system dark resolved to %q", r.theme.Peek())
	}
	tt.Key(ui.Cmd, ui.KeyT)
	if r.look.pref == themePrefSystem {
		t.Fatal("Ctrl+T stayed on follow system")
	}
	if r.theme.Peek() == string(theme.Dark) {
		t.Fatal("Ctrl+T did not change the resolved theme")
	}
}

func TestAppearanceFileKeepsSystemAndToggles(t *testing.T) {
	cfg := t.TempDir()
	t.Setenv("MDREADER_CONFIG", cfg)
	r := New(Options{Persist: true})
	r.setThemePref(themePrefSystem)
	r.ToggleAlwaysOnTop()
	r.ToggleWrapCode()
	r.TogglePreserveLineBreaks()
	r.Close()
	raw, err := os.ReadFile(filepath.Join(cfg, "appearance.json"))
	if err != nil {
		t.Fatal(err)
	}
	got := string(raw)
	for _, want := range []string{`"theme": "system"`, `"alwaysOnTop": true`, `"wrapCode": true`, `"preserveLineBreaks": true`} {
		if !strings.Contains(got, want) {
			t.Fatalf("appearance.json missing %s: %s", want, got)
		}
	}
	restored := New(Options{Persist: true})
	t.Cleanup(restored.Close)
	restored.look.systemDark = func() bool { return true }
	restored.syncSystemTheme()
	if restored.look.pref != themePrefSystem {
		t.Fatalf("restored pref %q", restored.look.pref)
	}
	if restored.theme.Peek() != string(theme.Dark) {
		t.Fatalf("restored system theme %q", restored.theme.Peek())
	}
	if !restored.look.onTop.Peek() || !restored.look.wrap.Peek() || !restored.look.breaks.Peek() {
		t.Fatalf("restored toggles onTop=%v wrap=%v breaks=%v", restored.look.onTop.Peek(), restored.look.wrap.Peek(), restored.look.breaks.Peek())
	}
}

func TestFullscreenHidesSidebarsWithoutSaving(t *testing.T) {
	cfg := t.TempDir()
	t.Setenv("MDREADER_CONFIG", cfg)
	r := New(Options{Persist: true})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 1280, 840)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !tt.HasText("文件") || !tt.HasText("大纲") {
		t.Fatalf("sidebars missing before fullscreen: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyF11)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !r.look.full.Peek() {
		t.Fatal("F11 did not enter fullscreen")
	}
	if tt.HasText("打开文件或文件夹后，这里列出目录。") {
		t.Fatalf("file list still visible in fullscreen: %q", tt.Texts())
	}
	st := LoadSettings()
	if !st.Left || !st.Right {
		t.Fatalf("fullscreen overwrote sidebar settings: %+v", st)
	}
	if !r.left.Peek() || !r.right.Peek() {
		t.Fatal("fullscreen changed live sidebar flags")
	}
	tt.Key(0, ui.KeyF11)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if r.look.full.Peek() {
		t.Fatal("F11 did not leave fullscreen")
	}
	if !tt.HasText("打开文件或文件夹后，这里列出目录。") {
		t.Fatalf("file list not restored: %q", tt.Texts())
	}
	if !r.left.Peek() || !r.right.Peek() {
		t.Fatal("sidebar flags lost after fullscreen")
	}
}

func TestAlwaysOnTopShortcutAndMenu(t *testing.T) {
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	r := New(Options{Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	tt.Key(ui.Cmd|ui.Shift, ui.KeyT)
	if !r.look.onTop.Peek() {
		t.Fatal("Ctrl+Shift+T did not pin the window")
	}
	if err := tt.Click("菜单"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	menu := strings.Join(tt.Menu(), "\n")
	for _, want := range []string{"窗口置顶", "跟随系统", "代码自动换行", "保留段内换行", "全屏"} {
		if !strings.Contains(menu, want) {
			t.Fatalf("appearance menu missing %q: %q", want, tt.Menu())
		}
	}
}

func TestWrapAndPreserveLineBreaks(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "wrap.md")
	long := "WRAPSTART" + strings.Repeat("x", 80) + "WRAPEND"
	src := "alpha\nbravo\n\n```\n" + long + "\n```\n\n<details open>\n<summary>more</summary>\n\ninnerone\ninnertwo\n\n```\n" + long + "\n```\n\n</details>\n\n<div>\nhtmlone\nhtmltwo\n\n<pre>" + long + "</pre>\n</div>\n"
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: p, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 900, 1400)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.ShowRead()
	tt.Frame()

	if !tt.HasExactText("alpha bravo") {
		t.Fatalf("soft break already preserved: %q", tt.Texts())
	}
	if !tt.HasExactText("innerone innertwo") {
		t.Fatalf("details soft break already preserved: %q", tt.Texts())
	}
	if !tt.HasExactText("htmlone htmltwo") {
		t.Fatalf("HTML soft break already preserved: %q", tt.Texts())
	}
	code, ok := tt.Find(long)
	if !ok {
		t.Fatalf("code line missing: %q", tt.Texts())
	}
	unwrappedH := code.H

	tt.Key(ui.Alt|ui.Shift, ui.KeyZ)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !tt.HasExactText("alpha\nbravo") {
		t.Fatalf("Alt+Shift+Z did not keep the line break: %q", tt.Texts())
	}
	if !tt.HasExactText("innerone\ninnertwo") {
		t.Fatalf("details did not keep the line break: %q", tt.Texts())
	}
	if !tt.HasExactText("htmlone\nhtmltwo") {
		t.Fatalf("HTML view did not keep the line break: %q", tt.Texts())
	}

	tt.Key(ui.Alt, ui.KeyZ)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	code, ok = tt.Find(long)
	if !ok {
		t.Fatalf("wrapped code line missing: %q", tt.Texts())
	}
	if code.H <= unwrappedH+4 {
		t.Fatalf("Alt+Z did not wrap code: before=%v after=%v", unwrappedH, code.H)
	}
}

func TestAppearanceScreenshot(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "shot.md")
	src := "# 外观\n\nalpha\nbravo\n\n```\nWRAPSTART" + strings.Repeat("n", 60) + "WRAPEND\n```\n"
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	dark := true
	r := New(Options{Path: p, Persist: false})
	r.look.systemDark = func() bool { return dark }
	t.Cleanup(r.Close)
	r.setThemePref(themePrefSystem)
	r.ToggleWrapCode()
	r.TogglePreserveLineBreaks()
	tt := ui.NewTesterWith(r.View, 1280, 840, ui.TesterOptions{Dark: true})
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.SetSystemMenus(false)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if err := tt.Click("菜单"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	out := filepath.Join(t.TempDir(), "appearance-menu.png")
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, tt.Image()); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("跟随系统") || !tt.HasText("代码自动换行") || !tt.HasText("窗口置顶") {
		t.Fatalf("menu screenshot missing items: %q", tt.Texts())
	}
	if !tt.HasExactText("alpha\nbravo") {
		t.Fatalf("screenshot document did not keep line breaks: %q", tt.Texts())
	}
}
