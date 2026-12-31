package reader

import (
	"image/color"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestHeadingImagePaints(t *testing.T) {
	dir := t.TempDir()
	writePNGColor(t, filepath.Join(dir, "pic.png"), color.RGBA{20, 80, 160, 255})
	p := filepath.Join(dir, "a.md")
	if err := os.WriteFile(p, []byte("# ![pic](pic.png)\n"), 0o644); err != nil {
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
	if n := countBlue(tt.Image()); n < 20 {
		t.Fatalf("heading image did not paint, blue=%d texts=%q", n, tt.Texts())
	}
}

func TestHeadingTextImageStaysAltText(t *testing.T) {
	dir := t.TempDir()
	writePNGColor(t, filepath.Join(dir, "pic.png"), color.RGBA{20, 80, 160, 255})
	p := filepath.Join(dir, "a.md")
	if err := os.WriteFile(p, []byte("# see ![pic](pic.png)\n"), 0o644); err != nil {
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
	if !tt.HasText("see [pic]") {
		t.Fatalf("heading image beside text lost its alt text: %q", tt.Texts())
	}
	if n := countBlue(tt.Image()); n >= 20 {
		t.Fatalf("heading image beside text painted as a block, blue=%d", n)
	}
}
