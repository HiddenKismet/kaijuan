package reader

import (
	"image/color"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestHTMLFigureCaptionCentersUnderTheImage(t *testing.T) {
	dir := t.TempDir()
	writePNGColor(t, filepath.Join(dir, "pic.png"), color.RGBA{20, 80, 200, 255})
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
	im := tt.Image()
	b := im.Bounds()
	imgMin, imgMax, imgBottom := b.Max.X, b.Min.X, b.Min.Y
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			rr, gg, bb, _ := im.At(x, y).RGBA()
			if bb>>8 > 140 && rr>>8 < 80 && gg>>8 < 140 {
				if x < imgMin {
					imgMin = x
				}
				if x > imgMax {
					imgMax = x
				}
				if y > imgBottom {
					imgBottom = y
				}
			}
		}
	}
	if imgMax <= imgMin {
		t.Fatal("figure image did not paint")
	}
	capMin, capMax := b.Max.X, b.Min.X
	for y := imgBottom + 1; y < imgBottom+48 && y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			rr, gg, bb, _ := im.At(x, y).RGBA()
			if rr>>8 < 80 && gg>>8 < 80 && bb>>8 < 80 {
				if x < capMin {
					capMin = x
				}
				if x > capMax {
					capMax = x
				}
			}
		}
	}
	if capMax <= capMin {
		t.Fatal("figure caption did not paint")
	}
	imgCenter := (imgMin + imgMax) / 2
	capCenter := (capMin + capMax) / 2
	delta := imgCenter - capCenter
	if delta < 0 {
		delta = -delta
	}
	if delta > 24 {
		t.Fatalf("caption center %d is away from image center %d", capCenter, imgCenter)
	}
}
