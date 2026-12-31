package reader

import (
	"os"
	"path/filepath"
	"testing"

	_ "github.com/egoist/mygo/locales/zh-Hans"
	"github.com/egoist/mygo/ui"
)

func TestPushRecentKeepsNewestUnique(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	b := filepath.Join(dir, "b.md")
	got := PushRecent(nil, a)
	got = PushRecent(got, b)
	got = PushRecent(got, a)
	if len(got) != 2 || !samePath(got[0], a) || !samePath(got[1], b) {
		t.Fatalf("%v", got)
	}
	var many []string
	for i := 0; i < 12; i++ {
		many = PushRecent(many, filepath.Join(dir, string(rune('a'+i))+".md"))
	}
	if len(many) != maxRecent {
		t.Fatalf("len %d", len(many))
	}
}

func TestRestoreLastAndRememberRecent(t *testing.T) {
	cfg := t.TempDir()
	t.Setenv("MDREADER_CONFIG", cfg)
	dir := t.TempDir()
	a := filepath.Join(dir, "alpha.md")
	b := filepath.Join(dir, "beta.md")
	if err := os.WriteFile(a, []byte("# Alpha last\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("# Beta last\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	r := New(Options{Path: a, Persist: true})
	r.Open(b, false)
	r.Close()

	got := LoadSettings()
	if !samePath(got.Last, b) {
		t.Fatalf("last %q", got.Last)
	}
	if len(got.Recent) < 2 || !samePath(got.Recent[0], b) || !samePath(got.Recent[1], a) {
		t.Fatalf("recent %v", got.Recent)
	}

	restored := New(Options{Persist: true})
	t.Cleanup(restored.Close)
	if !samePath(restored.path.Peek(), b) {
		t.Fatalf("restored %q", restored.path.Peek())
	}
	tt := ui.NewTester(restored.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	restored.ShowRead()
	tt.Frame()
	if !tt.HasText("Beta last") {
		t.Fatalf("last file missing: %q", tt.Texts())
	}
	if tt.HasText("最近打开") {
		t.Fatalf("open document still lists recent in the sidebar: %q", tt.Texts())
	}
	if !tt.HasText("alpha.md") || !tt.HasText("beta.md") {
		t.Fatalf("folder list missing: %q", tt.Texts())
	}

	cli := New(Options{Path: a, Persist: true})
	t.Cleanup(cli.Close)
	if !samePath(cli.path.Peek(), a) {
		t.Fatalf("cli path lost: %q", cli.path.Peek())
	}
}

func TestRestoreLastFolderWhenLastMissing(t *testing.T) {
	cfg := t.TempDir()
	t.Setenv("MDREADER_CONFIG", cfg)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "keep.md"), []byte("# Keep folder\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "notes"), 0o755); err != nil {
		t.Fatal(err)
	}
	SaveSettings(Settings{
		Theme: "light", Zoom: 1, Sidebar: true, Left: true, Right: true,
		Last: filepath.Join(cfg, "gone.md"), LastFolder: dir,
	})
	r := New(Options{Persist: true})
	t.Cleanup(r.Close)
	if r.path.Peek() != "" {
		t.Fatalf("opened a file from folder restore: %q", r.path.Peek())
	}
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !tt.HasText("打开一份 Markdown") {
		t.Fatalf("welcome missing after folder restore: %q", tt.Texts())
	}
	if !tt.HasText("keep.md") || !tt.HasText("notes") {
		t.Fatalf("last folder missing: %q", tt.Texts())
	}
	if tt.HasText("Keep folder") {
		t.Fatalf("folder restore opened a markdown file: %q", tt.Texts())
	}
}

func TestMissingLastShowsWelcome(t *testing.T) {
	cfg := t.TempDir()
	t.Setenv("MDREADER_CONFIG", cfg)
	SaveSettings(Settings{Theme: "light", Zoom: 1, Sidebar: true, Left: true, Right: true, Last: filepath.Join(cfg, "gone.md")})
	r := New(Options{Persist: true})
	t.Cleanup(r.Close)
	if r.path.Peek() != "" {
		t.Fatalf("opened missing last: %q", r.path.Peek())
	}
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !tt.HasText("打开一份 Markdown") || !tt.HasText("打开文件") {
		t.Fatalf("welcome missing: %q", tt.Texts())
	}
	if tt.HasText("语法示例") {
		t.Fatalf("welcome still a feature tour: %q", tt.Texts())
	}
}

func TestColdStartWelcome(t *testing.T) {
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	r := New(Options{Persist: true})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !tt.HasText("打开一份 Markdown") || !tt.HasText("打开文件") {
		t.Fatalf("welcome missing: %q", tt.Texts())
	}
	if tt.HasText("语法示例") {
		t.Fatalf("welcome still a feature tour: %q", tt.Texts())
	}
}

func TestSidebarListsCurrentFileOnce(t *testing.T) {
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	dir := t.TempDir()
	a := filepath.Join(dir, "alpha.md")
	b := filepath.Join(dir, "beta.md")
	if err := os.WriteFile(a, []byte("# Alpha\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("# Beta\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: a, Persist: true})
	t.Cleanup(r.Close)
	r.Open(b, false)
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if tt.HasText("最近打开") {
		t.Fatalf("open document listed recent: %q", tt.Texts())
	}
	n := 0
	for _, text := range tt.Texts() {
		if text == "beta.md" {
			n++
		}
	}
	if n != 2 {
		t.Fatalf("beta.md shown %d times, want title and sidebar once: %q", n, tt.Texts())
	}
}

func TestRecentOpenableFromWelcomeAndMenu(t *testing.T) {
	cfg := t.TempDir()
	t.Setenv("MDREADER_CONFIG", cfg)
	dir := t.TempDir()
	a := filepath.Join(dir, "alpha.md")
	b := filepath.Join(dir, "beta.md")
	if err := os.WriteFile(a, []byte("# Alpha recent\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("# Beta recent\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	opened := New(Options{Path: a, Persist: true})
	opened.Open(b, false)
	opened.Close()
	if err := os.Remove(b); err != nil {
		t.Fatal(err)
	}

	r := New(Options{Persist: true})
	t.Cleanup(r.Close)
	if r.path.Peek() != "" {
		t.Fatalf("opened missing last: %q", r.path.Peek())
	}
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !tt.HasText("最近打开") || !tt.HasText("alpha.md") {
		t.Fatalf("welcome recent missing: %q", tt.Texts())
	}
	if err := tt.Click("alpha.md"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !tt.HasText("Alpha recent") {
		t.Fatalf("welcome recent did not open: %q", tt.Texts())
	}

	r.showWelcome()
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if err := tt.Click("菜单"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if err := tt.Click("最近打开"); err != nil {
		t.Fatalf("file menu recent missing: %v texts=%q menu=%q", err, tt.Texts(), tt.Menu())
	}
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if err := tt.Click("alpha.md"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !tt.HasText("Alpha recent") {
		t.Fatalf("menu recent did not open: %q", tt.Texts())
	}
}

func TestClearRecentKeepsLast(t *testing.T) {
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	dir := t.TempDir()
	p := filepath.Join(dir, "keep.md")
	if err := os.WriteFile(p, []byte("# Keep\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: p, Persist: true})
	r.ClearRecent()
	r.Close()
	got := LoadSettings()
	if !samePath(got.Last, p) {
		t.Fatalf("last lost: %q", got.Last)
	}
	if len(got.Recent) != 0 {
		t.Fatalf("recent kept: %v", got.Recent)
	}
}

func TestSaveKeepsLastAndRecent(t *testing.T) {
	cfg := t.TempDir()
	t.Setenv("MDREADER_CONFIG", cfg)
	dir := t.TempDir()
	p := filepath.Join(dir, "keep.md")
	if err := os.WriteFile(p, []byte("# Keep\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: p, Persist: true})
	r.ToggleTheme()
	r.Close()
	got := LoadSettings()
	if !samePath(got.Last, p) || len(got.Recent) != 1 || !samePath(got.Recent[0], p) {
		t.Fatalf("%+v", got)
	}
	if got.Theme != "dark" {
		t.Fatalf("theme %q", got.Theme)
	}
}
