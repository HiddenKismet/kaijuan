package reader

import (
	"image/color"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestWrappedMarkdownImagesPaint(t *testing.T) {
	cases := []struct {
		name string
		src  string
	}{
		{"emphasis", "*![pic](pic.png)*\n"},
		{"strong", "**![pic](pic.png)**\n"},
		{"strike", "~~![pic](pic.png)~~\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			writePNGColor(t, filepath.Join(dir, "pic.png"), color.RGBA{20, 80, 160, 255})
			p := filepath.Join(dir, "a.md")
			if err := os.WriteFile(p, []byte(c.src), 0o644); err != nil {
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
				t.Fatalf("%s image did not paint, blue=%d texts=%q", c.name, n, tt.Texts())
			}
		})
	}
}

func TestInlineEmphasizedImageStaysAltText(t *testing.T) {
	dir := t.TempDir()
	writePNGColor(t, filepath.Join(dir, "pic.png"), color.RGBA{20, 80, 160, 255})
	p := filepath.Join(dir, "a.md")
	if err := os.WriteFile(p, []byte("see *![pic](pic.png)* here\n"), 0o644); err != nil {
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
		t.Fatalf("inline emphasized image lost its alt text: %q", tt.Texts())
	}
	if n := countBlue(tt.Image()); n >= 20 {
		t.Fatalf("inline emphasized image painted as a block, blue=%d", n)
	}
}

func TestLinkedEmphasizedImagePaintsAndOpens(t *testing.T) {
	dir := t.TempDir()
	writePNGColor(t, filepath.Join(dir, "pic.png"), color.RGBA{20, 80, 160, 255})
	if err := os.WriteFile(filepath.Join(dir, "b.md"), []byte("# Linked target\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, "a.md")
	if err := os.WriteFile(p, []byte("[*![pic](pic.png)*](b.md)\n"), 0o644); err != nil {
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
		t.Fatalf("linked emphasized image did not paint, blue=%d texts=%q", n, tt.Texts())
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
		t.Fatal("linked emphasized image had no blue pixel to click")
	}
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !tt.HasText("Linked target") {
		t.Fatalf("clicking the linked emphasized image did not open b.md: %q", tt.Texts())
	}
}
