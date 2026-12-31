package reader

import (
	"image/color"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestLinkedMarkdownImagePaintsAndOpens(t *testing.T) {
	dir := t.TempDir()
	writePNGColor(t, filepath.Join(dir, "pic.png"), color.RGBA{20, 80, 160, 255})
	if err := os.WriteFile(filepath.Join(dir, "b.md"), []byte("# Linked target\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, "a.md")
	if err := os.WriteFile(p, []byte("[![pic](pic.png)](b.md)\n"), 0o644); err != nil {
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
		t.Fatalf("linked markdown image did not paint, blue=%d texts=%q", n, tt.Texts())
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
		t.Fatal("linked image had no blue pixel to click")
	}
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !tt.HasText("Linked target") {
		t.Fatalf("clicking the linked image did not open b.md: %q", tt.Texts())
	}
}

func TestLinkedReferenceImagePaints(t *testing.T) {
	dir := t.TempDir()
	writePNGColor(t, filepath.Join(dir, "pic.png"), color.RGBA{20, 80, 160, 255})
	if err := os.WriteFile(filepath.Join(dir, "b.md"), []byte("# Linked target\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, "a.md")
	src := "[![pic][img]][go]\n\n[img]: pic.png\n[go]: b.md\n"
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
		t.Fatalf("linked reference image did not paint, blue=%d texts=%q", n, tt.Texts())
	}
}

func TestWatchShowsReplacedLinkedImage(t *testing.T) {
	dir := t.TempDir()
	pic := filepath.Join(dir, "pic.png")
	writePNGColor(t, pic, color.RGBA{20, 80, 160, 255})
	if err := os.WriteFile(filepath.Join(dir, "b.md"), []byte("# Linked target\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, "a.md")
	if err := os.WriteFile(p, []byte("[![pic](pic.png)](b.md)\n"), 0o644); err != nil {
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
		t.Fatalf("first linked image did not paint, blue=%d texts=%q", n, tt.Texts())
	}
	writePNGColor(t, pic, color.RGBA{200, 20, 20, 255})
	r.checkDisk()
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	waitForImages(tt)
	if n := countRed(tt.Image()); n < 20 {
		t.Fatalf("replaced linked image did not paint, red=%d blue=%d", n, countBlue(tt.Image()))
	}
}

func TestInlineLinkedImageStaysAltText(t *testing.T) {
	dir := t.TempDir()
	writePNGColor(t, filepath.Join(dir, "pic.png"), color.RGBA{20, 80, 160, 255})
	if err := os.WriteFile(filepath.Join(dir, "b.md"), []byte("# Linked target\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, "a.md")
	if err := os.WriteFile(p, []byte("see [![pic](pic.png)](b.md) here\n"), 0o644); err != nil {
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
	if !tt.HasText("see [pic] here") {
		t.Fatalf("inline linked image lost its alt text: %q", tt.Texts())
	}
	if n := countBlue(tt.Image()); n >= 20 {
		t.Fatalf("inline linked image painted as a block, blue=%d", n)
	}
}
