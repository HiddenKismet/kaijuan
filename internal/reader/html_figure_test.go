package reader

import (
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestHTMLFigurePaintsTheImageAndCaption(t *testing.T) {
	dir := t.TempDir()
	writePNGColor(t, filepath.Join(dir, "pic.png"), color.RGBA{20, 80, 160, 255})
	p := filepath.Join(dir, "a.md")
	src := "<figure>\n<img src=\"pic.png\" alt=\"pic\">\n<figcaption>Caption</figcaption>\n</figure>\n"
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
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
	if strings.Contains(joined, "[pic]") {
		t.Fatalf("figure kept the image as alt text: %q", tt.Texts())
	}
	if !strings.Contains(joined, "Caption") {
		t.Fatalf("figure lost the caption: %q", tt.Texts())
	}
	if n := countBlue(tt.Image()); n < 20 {
		t.Fatalf("figure image did not paint, blue=%d texts=%q", n, tt.Texts())
	}
}
