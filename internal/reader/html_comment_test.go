package reader

import (
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestInlineHTMLCommentStaysHidden(t *testing.T) {
	tt := openHTMLText(t, "before<!-- hidden -->after\n\n<p>html<!-- hidden -->block</p>\n\n<!-- hidden -->\n\n## Title <!-- hidden -->\n\nshown\n")
	joined := strings.Join(tt.Texts(), "\n")
	if strings.Contains(joined, "<!--") || strings.Contains(joined, "-->") || strings.Contains(joined, "hidden") {
		t.Fatalf("comment source stayed visible: %q", tt.Texts())
	}
	for _, want := range []string{"beforeafter", "htmlblock", "Title", "shown"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("missing %q: %q", want, tt.Texts())
		}
	}
}

func TestInlineHTMLCommentKeepsImageOnlyParagraph(t *testing.T) {
	dir := t.TempDir()
	writePNGColor(t, filepath.Join(dir, "pic.png"), color.RGBA{20, 80, 160, 255})
	p := filepath.Join(dir, "a.md")
	if err := os.WriteFile(p, []byte("![pic](pic.png)<!-- hidden -->\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: p, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 900, 640)
	t.Cleanup(tt.Close)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	waitForImages(tt)
	joined := strings.Join(tt.Texts(), "\n")
	if strings.Contains(joined, "<!--") || strings.Contains(joined, "hidden") || strings.Contains(joined, "[pic]") {
		t.Fatalf("comment kept the image as alt text: %q", tt.Texts())
	}
	if n := countBlue(tt.Image()); n < 20 {
		t.Fatalf("image beside a comment did not paint, blue=%d texts=%q", n, tt.Texts())
	}
}
