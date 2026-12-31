package reader

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func openHTMLText(t *testing.T, src string) *ui.Tester {
	t.Helper()
	dir := t.TempDir()
	p := filepath.Join(dir, "h.md")
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: p, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 1280, 800)
	t.Cleanup(tt.Close)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	return tt
}

func TestHTMLTextKeepsPunctuationAndURLs(t *testing.T) {
	tt := openHTMLText(t, "<p>See (note) and [label].</p>\n\n<p>Visit https://example.com today.</p>\n\n<p>1. not a list</p>\n")
	joined := strings.Join(tt.Texts(), "\n")
	for _, want := range []string{"See (note) and [label].", "Visit https://example.com today.", "1. not a list"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("HTML text lost %q: %q", want, tt.Texts())
		}
	}
	if strings.Contains(joined, `example\.com`) {
		t.Fatalf("HTML URL showed a backslash: %q", tt.Texts())
	}
}

func TestMarkdownMathStillRenders(t *testing.T) {
	tt := openHTMLText(t, "See \\(x^2\\).\n")
	joined := strings.Join(tt.Texts(), "\n")
	if strings.Contains(joined, "x^2") {
		t.Fatalf("markdown math stayed source text: %q", tt.Texts())
	}
}
