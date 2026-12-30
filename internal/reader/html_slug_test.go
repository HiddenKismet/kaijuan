package reader

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestHTMLHeadingSlugScrolls(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "a.md")
	var b strings.Builder
	b.WriteString("[go](#html-heading)\n\n")
	for i := 0; i < 30; i++ {
		b.WriteString("pad paragraph\n\n")
	}
	b.WriteString("<h2>HTML heading</h2>\n\narrived\n")
	if err := os.WriteFile(p, []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: p, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 900, 640)
	t.Cleanup(tt.Close)
	tt.Frame()
	clickLink(t, tt, "go")
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	if r.scroll.Y() <= 0 {
		t.Fatalf("HTML heading slug did not scroll: y=%v texts=%q", r.scroll.Y(), tt.Texts())
	}
}

func TestHTMLHeadingListedInOutline(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "a.md")
	src := "## Markdown Head\n\n<h2>HTML heading</h2>\n"
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: p, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 900, 640)
	t.Cleanup(tt.Close)
	tt.Frame()
	heads := r.heads.Peek()
	if len(heads) != 2 || heads[0].Text != "Markdown Head" || heads[1].Text != "HTML heading" || heads[1].Anchor != "html-heading" {
		t.Fatalf("outline heads=%+v", heads)
	}
}

func TestMarkdownHeadingSlugStillScrolls(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "a.md")
	var b strings.Builder
	b.WriteString("[go](#markdown-head)\n\n")
	for i := 0; i < 30; i++ {
		b.WriteString("pad paragraph\n\n")
	}
	b.WriteString("## Markdown Head\n\narrived\n")
	if err := os.WriteFile(p, []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: p, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 900, 640)
	t.Cleanup(tt.Close)
	tt.Frame()
	clickLink(t, tt, "go")
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	if r.scroll.Y() <= 0 {
		t.Fatalf("Markdown heading slug did not scroll: y=%v texts=%q", r.scroll.Y(), tt.Texts())
	}
}
