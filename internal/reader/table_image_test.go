package reader

import (
	"image/color"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestTableCellImagePaints(t *testing.T) {
	dir := t.TempDir()
	writePNGColor(t, filepath.Join(dir, "pic.png"), color.RGBA{20, 80, 160, 255})
	p := filepath.Join(dir, "a.md")
	src := "| pic |\n| --- |\n| ![pic](pic.png) |\n"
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
	if n := countBlue(tt.Image()); n < 20 {
		t.Fatalf("table cell image did not paint, blue=%d texts=%q", n, tt.Texts())
	}
}

func TestTableCellTextImageStaysAltText(t *testing.T) {
	dir := t.TempDir()
	writePNGColor(t, filepath.Join(dir, "pic.png"), color.RGBA{20, 80, 160, 255})
	p := filepath.Join(dir, "a.md")
	src := "| pic |\n| --- |\n| see ![pic](pic.png) |\n"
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
	if !tt.HasText("see [pic]") {
		t.Fatalf("table cell image beside text lost its alt text: %q", tt.Texts())
	}
	if n := countBlue(tt.Image()); n >= 20 {
		t.Fatalf("table cell image beside text painted as a block, blue=%d", n)
	}
}

func TestLinkedTableCellImagePaintsAndOpens(t *testing.T) {
	dir := t.TempDir()
	writePNGColor(t, filepath.Join(dir, "pic.png"), color.RGBA{20, 80, 160, 255})
	if err := os.WriteFile(filepath.Join(dir, "b.md"), []byte("# Linked target\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, "a.md")
	src := "| pic |\n| --- |\n| [![pic](pic.png)](b.md) |\n"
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
	if n := countBlue(tt.Image()); n < 20 {
		t.Fatalf("linked table cell image did not paint, blue=%d texts=%q", n, tt.Texts())
	}
	shot := tt.Image()
	img := shot.Bounds()
	clicked := false
	for y := img.Min.Y; y < img.Max.Y && !clicked; y++ {
		for x := img.Min.X; x < img.Max.X; x++ {
			c := shot.RGBAAt(x, y)
			if c.B > 140 && c.R < 40 && c.G < 100 {
				tt.ClickAt(ui.Point{X: float32(x + 2), Y: float32(y + 2)})
				clicked = true
				break
			}
		}
	}
	if !clicked {
		t.Fatal("linked table cell image had no blue pixel to click")
	}
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !tt.HasText("Linked target") {
		t.Fatalf("clicking the linked table image did not open b.md: %q", tt.Texts())
	}
}
