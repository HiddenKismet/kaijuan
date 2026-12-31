package reader

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestHTMLHeadingIDAnchorScrolls(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "a.md")
	var b strings.Builder
	b.WriteString("[go](#html-head)\n\n")
	for i := 0; i < 30; i++ {
		b.WriteString("pad paragraph\n\n")
	}
	b.WriteString("<h2 id=\"html-head\">HTML heading</h2>\n\narrived\n")
	if err := os.WriteFile(p, []byte(b.String()), 0o644); err != nil {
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
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if r.scroll.Y() <= 0 {
		t.Fatalf("HTML heading id did not scroll: y=%v texts=%q", r.scroll.Y(), tt.Texts())
	}
}

func TestHTMLAnchorIDStillScrolls(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "a.md")
	var b strings.Builder
	b.WriteString("[go](#html-head)\n\n")
	for i := 0; i < 30; i++ {
		b.WriteString("pad paragraph\n\n")
	}
	b.WriteString("<a id=\"html-head\"></a>\n\narrived\n")
	if err := os.WriteFile(p, []byte(b.String()), 0o644); err != nil {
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
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if r.scroll.Y() <= 0 {
		t.Fatalf("HTML anchor id did not scroll: y=%v texts=%q", r.scroll.Y(), tt.Texts())
	}
}
