package reader

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestReopenCurrentFileKeepsScroll(t *testing.T) {
	dir := t.TempDir()
	current := filepath.Join(dir, "long.md")
	other := filepath.Join(dir, "other.md")
	var body strings.Builder
	body.WriteString("# Top\n\n")
	for i := 0; i < 40; i++ {
		body.WriteString("段落内容，用来撑开滚动。\n\n")
	}
	if err := os.WriteFile(current, []byte(body.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(other, []byte("# Other\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: current, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	r.scroll.ScrollTo(0, 400)
	tt.Frame()
	y := r.scroll.Y()
	if y < 100 {
		t.Fatalf("document did not scroll: %v", y)
	}

	row, ok := tt.Find("other.md")
	if !ok {
		t.Fatalf("sidebar row missing: %q", tt.Texts())
	}
	tt.ClickAt(ui.Point{X: 40, Y: row.Y - row.H/2})
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !samePath(r.path.Peek(), current) {
		t.Fatalf("sidebar click left the current file: %q", r.path.Peek())
	}
	if r.scroll.Y() < y-2 {
		t.Fatalf("sidebar click lost scroll %v -> %v", y, r.scroll.Y())
	}
	if r.history.CanBack() {
		t.Fatal("sidebar click added a history entry")
	}

	r.Open(current, false)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if r.scroll.Y() < y-2 {
		t.Fatalf("reopening the current file lost scroll %v -> %v", y, r.scroll.Y())
	}

	r.Open(other, false)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if r.scroll.Y() > 2 {
		t.Fatalf("opening another file kept scroll: %v", r.scroll.Y())
	}
}

func TestSameFileAnchorStillScrolls(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "long.md")
	var body strings.Builder
	body.WriteString("# Top\n\n[go](long.md#later)\n\n")
	for i := 0; i < 40; i++ {
		body.WriteString("段落内容，用来撑开滚动。\n\n")
	}
	body.WriteString("# Later\n\narrived\n")
	if err := os.WriteFile(p, []byte(body.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: p, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 900, 640)
	t.Cleanup(tt.Close)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	clickLink(t, tt, "go")
	tt.Frame()
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if r.scroll.Y() <= 0 {
		t.Fatalf("same-file anchor did not scroll: %v", r.scroll.Y())
	}
	if !tt.HasText("arrived") {
		t.Fatalf("anchor target missing: %q", tt.Texts())
	}
}
