package reader

import (
	"image/color"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestLocalImageQueryAndFragmentPaint(t *testing.T) {
	dir := t.TempDir()
	writePNGColor(t, filepath.Join(dir, "pic.png"), color.RGBA{20, 80, 160, 255})
	p := filepath.Join(dir, "a.md")
	src := "![query](pic.png?raw=1)\n\n![frag](pic.png#frag)\n\n<img src=\"pic.png?raw=1\" alt=\"html-query\">\n"
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: p, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 900, 700)
	t.Cleanup(tt.Close)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	waitForImages(tt)
	if n := countBlue(tt.Image()); n < 20 {
		t.Fatalf("local image with a query or fragment did not paint, blue=%d texts=%q", n, tt.Texts())
	}
}
