package reader

import (
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	_ "github.com/egoist/mygo/locales/zh-Hans"
	"github.com/egoist/mygo/ui"
)

func TestPlainClickKeepsOneTab(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	b := filepath.Join(dir, "b.md")
	if err := os.WriteFile(a, []byte("# Alpha tab\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("# Beta tab\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: a, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if r.showTabBar() {
		t.Fatal("tab bar shown for one tab")
	}
	if err := tt.Click("b.md"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !samePath(r.path.Peek(), b) || !tt.HasText("Beta tab") {
		t.Fatalf("plain click did not navigate: path=%q texts=%q", r.path.Peek(), tt.Texts())
	}
	if r.showTabBar() || len(r.tabs.items) != 1 {
		t.Fatalf("plain click opened a tab: %d", len(r.tabs.items))
	}
}

func TestCtrlClickAndMiddleClickOpenTab(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	b := filepath.Join(dir, "b.md")
	c := filepath.Join(dir, "c.md")
	if err := os.WriteFile(a, []byte("# Alpha tab\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("# Beta tab\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(c, []byte("# Gamma tab\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: a, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.ShowRead()
	tt.Frame()

	row, ok := tt.Find("b.md")
	if !ok {
		t.Fatalf("b.md missing: %q", tt.Texts())
	}
	tt.HoldModifiers(ui.Cmd)
	tt.ClickAt(row.Center())
	tt.HoldModifiers(0)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !samePath(r.path.Peek(), b) || !tt.HasText("Beta tab") {
		t.Fatalf("ctrl-click did not open b: path=%q texts=%q", r.path.Peek(), tt.Texts())
	}
	if !r.showTabBar() || len(r.tabs.items) != 2 {
		t.Fatalf("ctrl-click tabs=%d bar=%v texts=%q", len(r.tabs.items), r.showTabBar(), tt.Texts())
	}
	if !tt.HasText("a.md") || !tt.HasText("b.md") {
		t.Fatalf("tab names missing: %q", tt.Texts())
	}

	row, ok = tt.Find("c.md")
	if !ok {
		t.Fatalf("c.md missing: %q", tt.Texts())
	}
	tt.PressButton(row.Center(), 2, 1)
	tt.ReleaseButton(row.Center(), 2)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !samePath(r.path.Peek(), c) || len(r.tabs.items) != 3 {
		t.Fatalf("middle click tabs=%d path=%q texts=%q", len(r.tabs.items), r.path.Peek(), tt.Texts())
	}
}

func TestCtrlClickLinkOpensTab(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	b := filepath.Join(dir, "b.md")
	if err := os.WriteFile(a, []byte("# Alpha tab\n\n[next](b.md)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("# Beta tab\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: a, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	link, ok := tt.Find("next")
	if !ok {
		t.Fatalf("link missing: %q", tt.Texts())
	}
	tt.HoldModifiers(ui.Cmd)
	tt.ClickAt(ui.Point{X: link.X + 8, Y: link.Y + link.H/2})
	tt.HoldModifiers(0)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !samePath(r.path.Peek(), b) || len(r.tabs.items) != 2 {
		t.Fatalf("ctrl-click link tabs=%d path=%q texts=%q", len(r.tabs.items), r.path.Peek(), tt.Texts())
	}
	if err := tt.Click("a.md"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !samePath(r.path.Peek(), a) {
		t.Fatalf("plain link path lost after tab click: %q", r.path.Peek())
	}
}

func TestFileMenuOpensTab(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	b := filepath.Join(dir, "b.md")
	if err := os.WriteFile(a, []byte("# Alpha tab\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("# Beta tab\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: a, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if err := tt.RightClick("b.md"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if err := tt.ChooseMenuItem("在新标签页打开"); err != nil {
		t.Fatalf("menu item missing: %v menu=%q texts=%q", err, tt.Menu(), tt.Texts())
	}
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !samePath(r.path.Peek(), b) || len(r.tabs.items) != 2 {
		t.Fatalf("menu did not open tab: tabs=%d path=%q", len(r.tabs.items), r.path.Peek())
	}
}

func TestOpenAlreadyOpenSwitchesTab(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	b := filepath.Join(dir, "b.md")
	if err := os.WriteFile(a, []byte("# Alpha tab\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("# Beta tab\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: a, Persist: false})
	t.Cleanup(r.Close)
	r.OpenInNewTab(b)
	if !samePath(r.path.Peek(), b) || len(r.tabs.items) != 2 {
		t.Fatalf("setup tabs=%d path=%q", len(r.tabs.items), r.path.Peek())
	}
	r.Open(a, false)
	if !samePath(r.path.Peek(), a) || r.tabs.i != 0 || len(r.tabs.items) != 2 {
		t.Fatalf("reopen did not switch: i=%d tabs=%d path=%q", r.tabs.i, len(r.tabs.items), r.path.Peek())
	}
}

func TestTabKeepsHistoryAndScroll(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	b := filepath.Join(dir, "b.md")
	c := filepath.Join(dir, "c.md")
	var body strings.Builder
	body.WriteString("# Alpha tab\n\n")
	for i := 0; i < 40; i++ {
		body.WriteString("段落内容，用来撑开滚动。\n\n")
	}
	if err := os.WriteFile(a, []byte(body.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("# Beta tab\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(c, []byte("# Gamma tab\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: a, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	r.Open(b, false)
	tt.Frame()
	if !r.history.CanBack() {
		t.Fatal("first tab lost history")
	}
	r.scroll.ScrollTo(0, 0)
	r.OpenInNewTab(c)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if r.history.CanBack() {
		t.Fatal("new tab inherited history")
	}
	r.switchTab(0)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !samePath(r.path.Peek(), b) {
		t.Fatalf("switch path %q", r.path.Peek())
	}
	if !tt.HasText("Beta tab") {
		t.Fatalf("switch lost document: %q", tt.Texts())
	}
	if !r.history.CanBack() {
		t.Fatal("switch lost history")
	}
	r.Back()
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !samePath(r.path.Peek(), a) {
		t.Fatalf("back path %q", r.path.Peek())
	}
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	r.scroll.ScrollTo(0, 400)
	tt.Frame()
	y := r.scroll.Y()
	if y < 100 {
		t.Fatalf("did not scroll: %v", y)
	}
	r.switchTab(1)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	r.switchTab(0)
	tt.Frame()
	if r.scroll.Y() < y-2 {
		t.Fatalf("scroll lost %v -> %v", y, r.scroll.Y())
	}
}

func TestTabShortcutsAndTheme(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	b := filepath.Join(dir, "b.md")
	if err := os.WriteFile(a, []byte("# Alpha tab\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("# Beta tab\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: a, Persist: false})
	t.Cleanup(r.Close)
	r.OpenInNewTab(b)
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	before := r.theme.Peek()
	tt.Key(ui.Cmd, ui.KeyT)
	if r.theme.Peek() == before {
		t.Fatal("Ctrl+T no longer switches theme")
	}
	tt.Key(ui.Cmd, ui.KeyTab)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !samePath(r.path.Peek(), a) {
		t.Fatalf("Ctrl+Tab path %q", r.path.Peek())
	}
	if !tt.HasText("Alpha tab") || tt.HasText("Beta tab") {
		t.Fatalf("Ctrl+Tab left the other document on screen: %q", tt.Texts())
	}
	tt.Key(ui.Cmd|ui.Shift, ui.KeyTab)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !samePath(r.path.Peek(), b) {
		t.Fatalf("Ctrl+Shift+Tab path %q", r.path.Peek())
	}
	tt.Key(ui.Cmd, ui.KeyW)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !samePath(r.path.Peek(), a) || len(r.tabs.items) != 1 || r.showTabBar() {
		t.Fatalf("Ctrl+W tabs=%d path=%q bar=%v", len(r.tabs.items), r.path.Peek(), r.showTabBar())
	}
	if err := tt.Click("菜单"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if err := tt.Click("关闭标签页"); err != nil {
		if err2 := tt.ChooseMenuItem("关闭标签页"); err2 != nil {
			t.Fatalf("tab commands missing from menu: %v / %v texts=%q menu=%q", err, err2, tt.Texts(), tt.Menu())
		}
	}
}

func TestRestoreTabsOnRestart(t *testing.T) {
	cfg := t.TempDir()
	t.Setenv("MDREADER_CONFIG", cfg)
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	b := filepath.Join(dir, "b.md")
	if err := os.WriteFile(a, []byte("# Alpha tab\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("# Beta tab\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: a, Persist: true})
	r.OpenInNewTab(b)
	r.Close()
	if _, err := os.Stat(filepath.Join(cfg, "tabs.json")); err != nil {
		t.Fatal(err)
	}
	got := New(Options{Persist: true})
	t.Cleanup(got.Close)
	if len(got.tabs.items) != 2 || !samePath(got.path.Peek(), b) {
		t.Fatalf("restore tabs=%d path=%q", len(got.tabs.items), got.path.Peek())
	}
	tt := ui.NewTester(got.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	got.ShowRead()
	tt.Frame()
	if !got.showTabBar() || !tt.HasText("a.md") || !tt.HasText("Beta tab") {
		t.Fatalf("restored bar missing: %q", tt.Texts())
	}
}

func TestLaunchFilesResolveAgainstCallerDir(t *testing.T) {
	wd := t.TempDir()
	got := LaunchFiles([]string{"notes/a.md", "-flag", filepath.Join(wd, "abs.md")}, wd)
	if len(got) != 2 {
		t.Fatalf("%v", got)
	}
	if !samePath(got[0], filepath.Join(wd, "notes", "a.md")) {
		t.Fatalf("relative %q", got[0])
	}
	if !samePath(got[1], filepath.Join(wd, "abs.md")) {
		t.Fatalf("abs %q", got[1])
	}
}

func TestSecondInstanceOpensNewTab(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	b := filepath.Join(dir, "b.md")
	if err := os.WriteFile(a, []byte("# Alpha tab\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("# Beta tab\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: a, Persist: false})
	t.Cleanup(r.Close)
	r.applySecondInstance([]string{"b.md"}, dir)
	if !samePath(r.path.Peek(), b) || len(r.tabs.items) != 2 {
		t.Fatalf("second instance tabs=%d path=%q", len(r.tabs.items), r.path.Peek())
	}
}

func TestTabsScreenshot(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "alpha.md")
	b := filepath.Join(dir, "beta.md")
	if err := os.WriteFile(a, []byte("# Alpha tab\n\n第一篇。\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("# Beta tab\n\n第二篇。\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: a, Persist: false})
	t.Cleanup(r.Close)
	r.OpenInNewTab(b)
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !tt.HasText("alpha.md") || !tt.HasText("beta.md") || !tt.HasText("Beta tab") {
		t.Fatalf("screenshot state: %q", tt.Texts())
	}
	out := filepath.Join(t.TempDir(), "tabs.png")
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, tt.Image()); err != nil {
		t.Fatal(err)
	}
	_ = f.Close()
}

func TestHistoryStaysInCurrentTab(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	b := filepath.Join(dir, "b.md")
	if err := os.WriteFile(a, []byte("# Alpha tab\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("# Beta tab\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: a, Persist: false})
	t.Cleanup(r.Close)
	r.Open(b, false)
	r.OpenInNewTab(a)
	r.switchTab(0)
	if !samePath(r.path.Peek(), b) || r.tabs.i != 0 {
		t.Fatalf("setup: path=%q tab=%d", r.path.Peek(), r.tabs.i)
	}

	r.Back()
	if r.tabs.i != 0 || !samePath(r.path.Peek(), a) || !samePath(r.tabs.items[0].path, a) {
		t.Fatalf("Back left tab 0: tab=%d path=%q tab0=%q", r.tabs.i, r.path.Peek(), r.tabs.items[0].path)
	}
	r.Forward()
	if r.tabs.i != 0 || !samePath(r.path.Peek(), b) || !samePath(r.tabs.items[0].path, b) {
		t.Fatalf("Forward left tab 0: tab=%d path=%q tab0=%q", r.tabs.i, r.path.Peek(), r.tabs.items[0].path)
	}
}

func TestFindPaneSitsBelowTabBar(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	b := filepath.Join(dir, "b.md")
	if err := os.WriteFile(a, []byte("# Alpha tab\n\nfind me\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("# Beta tab\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: a, Persist: false})
	t.Cleanup(r.Close)
	r.OpenInNewTab(b)
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !r.showTabBar() {
		t.Fatal("tab bar hidden with two tabs")
	}
	r.OpenFind()
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	closeAt, ok := tt.Find("关闭 a.md")
	if !ok {
		t.Fatalf("missing tab close: %q", tt.Texts())
	}
	findAt, ok := tt.Find("查找")
	if !ok {
		t.Fatalf("missing find pane: %q", tt.Texts())
	}
	if findAt.Y < closeAt.Y+closeAt.H {
		t.Fatalf("find pane covers tab close: find y=%v h=%v close y=%v h=%v", findAt.Y, findAt.H, closeAt.Y, closeAt.H)
	}
}

func TestOverlayLeavesTabCloseClickable(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	b := filepath.Join(dir, "b.md")
	if err := os.WriteFile(a, []byte("# Alpha tab\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("# Beta tab\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: a, Persist: false})
	t.Cleanup(r.Close)
	r.OpenInNewTab(b)
	tt := ui.NewTester(r.View, 640, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	r.ToggleLeft()
	tt.Frame()
	if !r.leftOver.Peek() {
		t.Fatal("narrow window did not open the files overlay")
	}
	if err := tt.Click("关闭 a.md"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if len(r.tabs.items) != 1 || !samePath(r.path.Peek(), b) {
		t.Fatalf("tab close under overlay failed: tabs=%d path=%q texts=%q", len(r.tabs.items), r.path.Peek(), tt.Texts())
	}
}
