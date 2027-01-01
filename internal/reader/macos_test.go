package reader

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestTitleBarClearsWindowControls(t *testing.T) {
	_, tt, _ := openEditorDoc(t, "# 标题\n")
	menu := func() float32 {
		b, ok := tt.Find("菜单")
		if !ok {
			t.Fatal("menu button missing")
		}
		return b.X
	}
	if x := menu(); x > 16 {
		t.Fatalf("menu button at %v with no controls on the left", x)
	}
	tt.SetTitleBar(ui.TitleBar{Height: 36, Left: 72})
	tt.Frame()
	if x := menu(); x < 72 {
		t.Fatalf("menu button at %v, under controls that end at 72", x)
	}
}

// Finder's file comes before the window does.
func TestFileHandedOverBeforeTheWindowOpens(t *testing.T) {
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	path := filepath.Join(t.TempDir(), "笔记.md")
	if err := os.WriteFile(path, []byte("# 笔记\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{})
	t.Cleanup(r.Close)
	r.openSecondInstance([]string{path}, "")
	if r.path.Peek() != "" {
		t.Fatal("opened without a window")
	}
	tt := ui.NewTester(r.View, 900, 640)
	t.Cleanup(tt.Close)
	r.flushSecondInstance()
	settle(tt)
	if !samePath(r.path.Peek(), path) {
		t.Fatalf("open file = %q, want %q", r.path.Peek(), path)
	}
	if n := len(r.tabs.items); n != 1 {
		t.Fatalf("%d tabs, want the empty one to take the file", n)
	}
}

// The window's view is up by the time the reader learns of its window.
func TestFileHandedOverAtLaunchShowsItsStart(t *testing.T) {
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	demo, err := filepath.Abs(filepath.Join("..", "..", "samples", "demo.md"))
	if err != nil {
		t.Fatal(err)
	}
	for name, open := range map[string]func(*Reader){
		"queued": func(r *Reader) { r.flushSecondInstance() },
		// macOS may run it before the first page is laid out.
		"before layout": func(r *Reader) { r.applySecondInstance([]string{demo}, "") },
	} {
		r := New(Options{})
		t.Cleanup(r.Close)
		if name == "queued" {
			r.openSecondInstance([]string{demo}, "")
		}
		tt := ui.NewTester(r.View, 1280, 840)
		t.Cleanup(tt.Close)
		open(r)
		if y := r.viewY(); y > 1 {
			t.Errorf("%s: page starts scrolled to %v", name, y)
		}
		settle(tt)
		if !samePath(r.path.Peek(), demo) {
			t.Errorf("%s: open file = %q, want %q", name, r.path.Peek(), demo)
		}
		if y := r.viewY(); y > 1 {
			t.Errorf("%s: page opened scrolled to %v, want its start", name, y)
		}
	}
}
