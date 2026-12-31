package reader

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestMarkdownImageOpensViewer(t *testing.T) {
	tt, r := openPicDoc(t, "![pic](pic.png)\n")
	clickBlue(t, tt)
	if !tt.HasText("关闭") || !tt.HasText("重置") {
		t.Fatalf("viewer chrome missing: %q", tt.Texts())
	}
	if r.zoom.Peek() != 1 {
		t.Fatalf("document zoom changed: %v", r.zoom.Peek())
	}
}

func TestLinkedMarkdownImageStillOpensLink(t *testing.T) {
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
	clickBlue(t, tt)
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	tt.Frame()
	if tt.HasText("关闭") {
		t.Fatal("linked image opened the viewer")
	}
	if !tt.HasText("Linked target") {
		t.Fatalf("linked image did not open b.md: %q", tt.Texts())
	}
}

func TestHTMLImageOpensViewer(t *testing.T) {
	tt, _ := openPicDoc(t, "<img src=\"pic.png\" alt=\"pic\">\n")
	clickBlue(t, tt)
	if !tt.HasText("关闭") {
		t.Fatalf("html image did not open viewer: %q", tt.Texts())
	}
}

func TestLinkedHTMLImageStillOpensLink(t *testing.T) {
	dir := t.TempDir()
	writePNGColor(t, filepath.Join(dir, "pic.png"), color.RGBA{20, 80, 160, 255})
	if err := os.WriteFile(filepath.Join(dir, "b.md"), []byte("# Linked target\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, "a.md")
	if err := os.WriteFile(p, []byte("<a href=\"b.md\"><img src=\"pic.png\" alt=\"pic\"></a>\n"), 0o644); err != nil {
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
	clickBlue(t, tt)
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	tt.Frame()
	if tt.HasText("关闭") {
		t.Fatal("linked html image opened the viewer")
	}
	if !tt.HasText("Linked target") {
		t.Fatalf("linked html image did not open b.md: %q", tt.Texts())
	}
}

func TestDetailsImageOpensViewer(t *testing.T) {
	src := "<details open>\n<summary>更多</summary>\n\n![pic](pic.png)\n\n</details>\n"
	tt, _ := openPicDoc(t, src)
	clickBlue(t, tt)
	if !tt.HasText("关闭") {
		t.Fatalf("details image did not open viewer: %q", tt.Texts())
	}
}

func TestMermaidOpensViewer(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "a.md")
	src := "```mermaid\nflowchart TD\n    A --> B\n```\n"
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: p, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 900, 640)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	tt.Frame()
	if err := tt.Click("图表"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	if !tt.HasText("关闭") {
		t.Fatalf("mermaid did not open viewer: %q", tt.Texts())
	}
}

func TestViewerEscCloses(t *testing.T) {
	tt, _ := openPicDoc(t, "![pic](pic.png)\n")
	clickBlue(t, tt)
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Frame()
	if tt.HasText("关闭") {
		t.Fatalf("esc did not close viewer: %q", tt.Texts())
	}
}

func TestViewerWheelZoomAndReset(t *testing.T) {
	tt, r := openPicDoc(t, "![pic](pic.png)\n")
	before := blueBounds(tt.Image())
	clickBlue(t, tt)
	fitted := blueBounds(tt.Image())
	if fitted.Dx() <= before.Dx() {
		t.Fatalf("viewer did not enlarge the image: before=%v fitted=%v", before, fitted)
	}
	tt.Wheel(ui.Point{X: 450, Y: 320}, 0, -40, false, 0)
	tt.Frame()
	tt.Frame()
	zoomed := blueBounds(tt.Image())
	if zoomed.Dx() <= fitted.Dx() {
		t.Fatalf("wheel did not zoom in: fitted=%v zoomed=%v", fitted, zoomed)
	}
	if err := tt.Click("重置"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	reset := blueBounds(tt.Image())
	if viewerAbs(reset.Dx()-fitted.Dx()) > 8 {
		t.Fatalf("reset did not restore fit: fitted=%v reset=%v", fitted, reset)
	}
	if r.zoom.Peek() != 1 {
		t.Fatalf("reset changed document zoom: %v", r.zoom.Peek())
	}
}

func TestViewerDragPans(t *testing.T) {
	tt, _ := openPicDoc(t, "![pic](pic.png)\n")
	clickBlue(t, tt)
	tt.Wheel(ui.Point{X: 450, Y: 320}, 0, -80, false, 0)
	tt.Frame()
	tt.Frame()
	before := blueBounds(tt.Image())
	tt.Drag(ui.Point{X: 450, Y: 320}, ui.Point{X: 520, Y: 360})
	tt.Frame()
	tt.Frame()
	after := blueBounds(tt.Image())
	if after.Min.X == before.Min.X && after.Min.Y == before.Min.Y {
		t.Fatalf("drag did not pan: before=%v after=%v", before, after)
	}
}

func TestViewerZoomShortcutsStayOnViewer(t *testing.T) {
	tt, r := openPicDoc(t, "![pic](pic.png)\n")
	clickBlue(t, tt)
	fitted := blueBounds(tt.Image())
	tt.Key(ui.Cmd, ui.KeyEqual)
	tt.Frame()
	tt.Frame()
	zoomed := blueBounds(tt.Image())
	if zoomed.Dx() <= fitted.Dx() {
		t.Fatalf("ctrl+= did not zoom the viewer: fitted=%v zoomed=%v", fitted, zoomed)
	}
	if r.zoom.Peek() != 1 {
		t.Fatalf("ctrl+= changed document zoom: %v", r.zoom.Peek())
	}
	tt.HoldModifiers(ui.Cmd)
	tt.Wheel(ui.Point{X: 450, Y: 320}, 0, 40, false, ui.Cmd)
	tt.HoldModifiers(0)
	tt.Frame()
	tt.Frame()
	if r.zoom.Peek() != 1 {
		t.Fatalf("ctrl+wheel changed document zoom: %v", r.zoom.Peek())
	}
	tt.Key(ui.Cmd, ui.Key0)
	tt.Frame()
	tt.Frame()
	reset := blueBounds(tt.Image())
	if viewerAbs(reset.Dx()-fitted.Dx()) > 8 {
		t.Fatalf("ctrl+0 did not reset viewer: fitted=%v reset=%v", fitted, reset)
	}
}

func TestViewerScreenshot(t *testing.T) {
	tt, _ := openPicDoc(t, "![pic](pic.png)\n")
	clickBlue(t, tt)
	out := filepath.Join(t.TempDir(), "viewer.png")
	f, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, tt.Image()); err != nil {
		t.Fatal(err)
	}
	_ = f.Close()
}

func openPicDoc(t *testing.T, src string) (*ui.Tester, *Reader) {
	t.Helper()
	dir := t.TempDir()
	writePNGColor(t, filepath.Join(dir, "pic.png"), color.RGBA{20, 80, 160, 255})
	p := filepath.Join(dir, "a.md")
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: p, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 900, 640)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	waitForImages(tt)
	if n := countBlue(tt.Image()); n < 20 {
		t.Fatalf("image did not paint, blue=%d texts=%q", n, tt.Texts())
	}
	return tt, r
}

func clickBlue(t *testing.T, tt *ui.Tester) {
	t.Helper()
	shot := tt.Image()
	img := shot.Bounds()
	for y := img.Min.Y; y < img.Max.Y; y++ {
		for x := img.Min.X; x < img.Max.X; x++ {
			c := shot.RGBAAt(x, y)
			if c.B > 140 && c.R < 40 && c.G < 100 {
				tt.ClickAt(ui.Point{X: float32(x + 2), Y: float32(y + 2)})
				tt.Advance(80 * time.Millisecond)
				tt.Frame()
				tt.Frame()
				return
			}
		}
	}
	t.Fatal("no blue pixel to click")
}

func blueBounds(img *image.RGBA) image.Rectangle {
	b := img.Bounds()
	minX, minY, maxX, maxY := b.Max.X, b.Max.Y, b.Min.X, b.Min.Y
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := img.RGBAAt(x, y)
			if c.B > 140 && c.R < 40 && c.G < 100 {
				if x < minX {
					minX = x
				}
				if y < minY {
					minY = y
				}
				if x > maxX {
					maxX = x
				}
				if y > maxY {
					maxY = y
				}
			}
		}
	}
	if maxX < minX {
		return image.Rectangle{}
	}
	return image.Rect(minX, minY, maxX+1, maxY+1)
}

func viewerAbs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
