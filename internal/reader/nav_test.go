package reader

import (
	"image/png"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	_ "github.com/egoist/mygo/locales/zh-Hans"
	"github.com/egoist/mygo/ui"

	"mdreader/internal/doc"
)

func longNavDoc(title, extra string) string {
	var b strings.Builder
	b.WriteString("# " + title + "\n\n")
	b.WriteString(extra)
	for i := 0; i < 36; i++ {
		b.WriteString("段落内容，用来撑开滚动。\n\n")
	}
	b.WriteString("## Later\n\narrived-" + title + "\n\n")
	for i := 0; i < 12; i++ {
		b.WriteString("后文章节的段落。\n\n")
	}
	return b.String()
}

func openNavDoc(t *testing.T, persist bool, src string) (*Reader, *ui.Tester, string) {
	t.Helper()
	if persist {
		t.Setenv("MDREADER_CONFIG", t.TempDir())
	}
	dir := t.TempDir()
	p := filepath.Join(dir, "long.md")
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: p, Persist: persist})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	tt.Frame()
	return r, tt, p
}

func settleNav(tt *ui.Tester) {
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	tt.Frame()
}

func TestOutlineJumpHistoryBackForward(t *testing.T) {
	r, tt, _ := openNavDoc(t, false, longNavDoc("Top", "[go](#later)\n\n"))
	if err := tt.Click("Later"); err != nil {
		t.Fatal(err)
	}
	settleNav(tt)
	if r.scroll.Y() <= 0 {
		t.Fatalf("outline did not scroll: %v", r.scroll.Y())
	}
	if !r.history.CanBack() {
		t.Fatal("outline jump did not enter history")
	}
	yJump := r.scroll.Y()
	tt.Key(ui.Alt, ui.KeyLeft)
	settleNav(tt)
	if r.scroll.Y() > 8 {
		t.Fatalf("alt-left did not return: y=%v jump=%v", r.scroll.Y(), yJump)
	}
	if !r.history.CanForward() {
		t.Fatal("forward missing after back")
	}
	tt.Key(ui.Alt, ui.KeyRight)
	settleNav(tt)
	if r.scroll.Y() < yJump-8 {
		t.Fatalf("alt-right did not restore jump: y=%v want %v", r.scroll.Y(), yJump)
	}
}

func TestHashLinkHistoryBack(t *testing.T) {
	r, tt, _ := openNavDoc(t, false, longNavDoc("Top", "[go](#later)\n\n"))
	clickLink(t, tt, "go")
	settleNav(tt)
	if r.scroll.Y() <= 0 {
		t.Fatalf("hash link did not scroll: %v", r.scroll.Y())
	}
	if !tt.HasText("arrived-Top") {
		t.Fatalf("anchor target missing: %q", tt.Texts())
	}
	if !r.history.CanBack() {
		t.Fatal("hash link did not enter history")
	}
	r.Back()
	settleNav(tt)
	if r.scroll.Y() > 8 {
		t.Fatalf("back after hash link lost start: %v", r.scroll.Y())
	}
}

func TestDetailsInnerLinkHistoryBack(t *testing.T) {
	var b strings.Builder
	b.WriteString("<details open>\n<summary>more</summary>\n\n[go](#outer-head)\n\n</details>\n\n")
	for i := 0; i < 28; i++ {
		b.WriteString("pad paragraph\n\n")
	}
	b.WriteString("## Outer Head\n\narrived-outer\n")
	r, tt, _ := openNavDoc(t, false, b.String())
	clickLink(t, tt, "go")
	settleNav(tt)
	if r.scroll.Y() <= 0 {
		t.Fatalf("details inner link did not scroll: %v", r.scroll.Y())
	}
	if !r.history.CanBack() {
		t.Fatal("details inner link did not enter history")
	}
	r.Back()
	settleNav(tt)
	if r.scroll.Y() > 8 {
		t.Fatalf("back after details link lost start: %v", r.scroll.Y())
	}
}

func TestSidebarSwitchRestoresPlace(t *testing.T) {
	cfg := t.TempDir()
	t.Setenv("MDREADER_CONFIG", cfg)
	dir := t.TempDir()
	a := filepath.Join(dir, "alpha.md")
	b := filepath.Join(dir, "beta.md")
	if err := os.WriteFile(a, []byte(longNavDoc("Alpha", "")), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("# Beta only\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: a, Persist: true})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	tt.Frame()
	r.scroll.ScrollTo(0, 420)
	settleNav(tt)
	ya := r.scroll.Y()
	if ya < 100 {
		t.Fatalf("alpha did not scroll: %v", ya)
	}
	if err := tt.Click("beta.md"); err != nil {
		t.Fatal(err)
	}
	settleNav(tt)
	if !samePath(r.path.Peek(), b) {
		t.Fatalf("did not open beta: %q", r.path.Peek())
	}
	if err := tt.Click("alpha.md"); err != nil {
		t.Fatal(err)
	}
	settleNav(tt)
	settleNav(tt)
	settleNav(tt)
	if !samePath(r.path.Peek(), a) {
		t.Fatalf("did not return to alpha: %q", r.path.Peek())
	}
	if r.scroll.Y() < ya-40 {
		t.Fatalf("sidebar return lost place %v -> %v section=%q", ya, r.scroll.Y(), r.section.Peek())
	}
}

func TestRestartRestoresPlace(t *testing.T) {
	cfg := t.TempDir()
	t.Setenv("MDREADER_CONFIG", cfg)
	dir := t.TempDir()
	p := filepath.Join(dir, "keep.md")
	if err := os.WriteFile(p, []byte(longNavDoc("Keep", "")), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: p, Persist: true})
	tt := ui.NewTester(r.View, 1100, 760)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	tt.Frame()
	r.scroll.ScrollTo(0, 420)
	settleNav(tt)
	ya := r.scroll.Y()
	if ya < 100 {
		t.Fatalf("did not scroll: %v", ya)
	}
	section := r.section.Peek()
	r.Close()
	tt.Close()

	restored := New(Options{Persist: true})
	t.Cleanup(restored.Close)
	rt := ui.NewTester(restored.View, 1100, 760)
	t.Cleanup(rt.Close)
	rt.SetLocale("zh-Hans")
	restored.ShowRead()
	settleNav(rt)
	settleNav(rt)
	settleNav(rt)
	if restored.scroll.Y() < ya-40 {
		t.Fatalf("restart lost place %v -> %v section=%q want %q texts=%q", ya, restored.scroll.Y(), restored.section.Peek(), section, rt.Texts())
	}
}

func TestAnchorLinkIgnoresSavedPlace(t *testing.T) {
	cfg := t.TempDir()
	t.Setenv("MDREADER_CONFIG", cfg)
	dir := t.TempDir()
	a := filepath.Join(dir, "from.md")
	b := filepath.Join(dir, "to.md")
	if err := os.WriteFile(a, []byte("# From\n\n[go](to.md#later)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte(longNavDoc("To", "")), 0o644); err != nil {
		t.Fatal(err)
	}
	first := New(Options{Path: b, Persist: true})
	ft := ui.NewTester(first.View, 1100, 760)
	ft.Frame()
	first.scroll.ScrollTo(0, 80)
	settleNav(ft)
	first.Close()
	ft.Close()

	r := New(Options{Path: a, Persist: true})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	clickLink(t, tt, "go")
	settleNav(tt)
	if !samePath(r.path.Peek(), b) {
		t.Fatalf("link did not open to.md: %q", r.path.Peek())
	}
	if r.scroll.Y() < 100 {
		t.Fatalf("anchored link restored saved place instead of heading: y=%v", r.scroll.Y())
	}
	if !tt.HasText("arrived-To") {
		t.Fatalf("anchor target missing: %q", tt.Texts())
	}
}

func TestZoomAndWidthKeepPlace(t *testing.T) {
	r, tt, _ := openNavDoc(t, false, longNavDoc("Zoom", ""))
	if err := tt.Click("Later"); err != nil {
		t.Fatal(err)
	}
	settleNav(tt)
	before := r.capturePlace()
	y0 := r.scroll.Y()
	if before.Anchor != "later" || y0 < 100 {
		t.Fatalf("did not reach later: y=%v place=%+v", y0, before)
	}
	assertKept := func(when string) {
		t.Helper()
		got := r.capturePlace()
		if got.Anchor != before.Anchor {
			t.Fatalf("%s lost section %q -> %q y %v -> %v offset %v -> %v", when, before.Anchor, got.Anchor, y0, r.scroll.Y(), before.Offset, got.Offset)
		}
		if navAbs(got.Offset-before.Offset) > 8 {
			t.Fatalf("%s lost offset %v -> %v y %v -> %v", when, before.Offset, got.Offset, y0, r.scroll.Y())
		}
		if r.scroll.Y() < 100 {
			t.Fatalf("%s scrolled back to the top: y=%v place=%+v", when, r.scroll.Y(), got)
		}
	}
	r.ZoomIn()
	settleNav(tt)
	assertKept("zoom in")
	r.ZoomOut()
	settleNav(tt)
	assertKept("zoom out")
	tt.Resize(900, 760)
	settleNav(tt)
	assertKept("width")
	r.ToggleLeft()
	settleNav(tt)
	assertKept("sidebar")
}

func TestNavCapAndPersistFile(t *testing.T) {
	cfg := t.TempDir()
	t.Setenv("MDREADER_CONFIG", cfg)
	r := New(Options{Persist: true})
	t.Cleanup(r.Close)
	for i := 0; i < maxNavPlaces+5; i++ {
		r.navStore(filepath.Join(cfg, "doc"+strconv.Itoa(i)+".md"), doc.Place{Anchor: "later", Offset: float32(i)})
	}
	if len(r.spots.places) != maxNavPlaces {
		t.Fatalf("cap %d", len(r.spots.places))
	}
	r.saveNav()
	if _, err := os.Stat(filepath.Join(cfg, "nav.json")); err != nil {
		t.Fatal(err)
	}
}

func TestNavScreenshotRestoredPlace(t *testing.T) {
	r, tt, _ := openNavDoc(t, false, longNavDoc("Shot", ""))
	r.scroll.ScrollTo(0, 420)
	settleNav(tt)
	out := filepath.Join(t.TempDir(), "nav-reading-place.png")
	f, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, tt.Image()); err != nil {
		t.Fatal(err)
	}
	_ = f.Close()
}
