package main

import (
	"image"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"time"

	_ "github.com/egoist/mygo/locales/zh-Hans"
	"github.com/egoist/mygo/ui"

	"mdreader/internal/reader"
)

func main() {
	_ = os.Setenv("MDREADER_CONFIG", filepath.Join(os.TempDir(), "mdreader-shots-config"))
	out := filepath.Join("build", "shots")
	_ = os.MkdirAll(out, 0o755)
	demo, _ := filepath.Abs(filepath.Join("samples", "demo.md"))
	alerts, _ := filepath.Abs(filepath.Join("samples", "alerts.md"))

	shot := func(name, path string, w, h float32, dark bool, setup func(*reader.Reader, *ui.Tester)) {
		r := reader.New(reader.Options{Path: path, Persist: false})
		if dark {
			r.ToggleTheme()
		}
		tt := ui.NewTesterWith(r.View, w, h, ui.TesterOptions{Dark: dark})
		tt.SetLocale("zh-Hans")
		if setup != nil {
			setup(r, tt)
		}
		tt.Advance(0)
		f, err := os.Create(filepath.Join(out, name))
		if err != nil {
			panic(err)
		}
		if err := png.Encode(f, tt.Image()); err != nil {
			panic(err)
		}
		_ = f.Close()
		tt.Close()
		r.Close()
	}

	const w, h float32 = 1280, 840
	shot("light.png", demo, w, h, false, nil)
	shot("dark.png", demo, w, h, true, nil)
	shot("narrow.png", demo, 640, 760, false, nil)
	shot("find.png", demo, w, h, false, func(r *reader.Reader, tt *ui.Tester) {
		r.OpenFind()
		tt.Type("公式")
		tt.Frame()
	})
	shot("files.png", demo, w, h, false, nil)
	shot("help.png", demo, w, h, false, func(r *reader.Reader, tt *ui.Tester) {
		r.ToggleHelp()
		tt.Frame()
	})
	shot("scroll-mid.png", demo, w, h, false, func(r *reader.Reader, tt *ui.Tester) {
		tt.Scroll(ui.Point{X: 700, Y: 400}, 0, 900)
		tt.Frame()
	})
	shot("math.png", demo, w, h, false, func(r *reader.Reader, tt *ui.Tester) {
		tt.Scroll(ui.Point{X: 700, Y: 400}, 0, 1400)
		tt.Frame()
	})
	shot("math-dark.png", demo, w, h, true, func(r *reader.Reader, tt *ui.Tester) {
		tt.Scroll(ui.Point{X: 700, Y: 400}, 0, 1400)
		tt.Frame()
	})
	shot("diagram.png", demo, w, h, false, func(r *reader.Reader, tt *ui.Tester) {
		tt.Scroll(ui.Point{X: 700, Y: 400}, 0, 2100)
		tt.Frame()
	})
	shot("diagram-dark.png", demo, w, h, true, func(r *reader.Reader, tt *ui.Tester) {
		tt.Scroll(ui.Point{X: 700, Y: 400}, 0, 2100)
		tt.Frame()
	})
	shot("diagram-narrow.png", demo, 640, 760, false, func(r *reader.Reader, tt *ui.Tester) {
		tt.Scroll(ui.Point{X: 400, Y: 400}, 0, 2100)
		tt.Frame()
	})
	shot("scroll-end.png", demo, w, h, false, func(r *reader.Reader, tt *ui.Tester) {
		tt.Scroll(ui.Point{X: 700, Y: 400}, 0, 4000)
		tt.Frame()
	})
	shot("wide.png", demo, 1600, 900, false, func(r *reader.Reader, tt *ui.Tester) {
		tt.Frame()
		r.ToggleSidebar()
		tt.Advance(300 * time.Millisecond)
	})
	mixed, _ := filepath.Abs(filepath.Join("samples", "type", "mixed.md"))
	shot("mixed-lower.png", mixed, w, h, false, func(r *reader.Reader, tt *ui.Tester) {
		tt.Scroll(ui.Point{X: 700, Y: 400}, 0, 900)
		tt.Frame()
	})
	shot("alerts.png", alerts, w, h, false, nil)
	shot("alerts-dark.png", alerts, w, h, true, nil)
	shot("info.png", demo, w, h, false, func(r *reader.Reader, tt *ui.Tester) {
		_ = tt.Click("信息")
		tt.Frame()
	})
	cropInlineMath(filepath.Join(out, "math.png"), filepath.Join(out, "inline-math.png"))
	writeCompare()
	r := reader.New(reader.Options{Persist: false})
	tt := ui.NewTester(r.View, w, h)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	f, err := os.Create(filepath.Join(out, "welcome.png"))
	if err != nil {
		panic(err)
	}
	_ = png.Encode(f, tt.Image())
	_ = f.Close()
	tt.Close()
	r.Close()
}

func cropInlineMath(src, dst string) {
	f, err := os.Open(src)
	if err != nil {
		panic(err)
	}
	img, err := png.Decode(f)
	_ = f.Close()
	if err != nil {
		panic(err)
	}
	b := img.Bounds()
	bestY, bestN := 0, 0
	for y := 80; y < b.Dy()-40; y++ {
		n := 0
		for x := 240; x < 900 && x < b.Dx(); x++ {
			r, g, bl, a := img.At(x, y).RGBA()
			if a > 0x8000 && r+g+bl < 0x18000 {
				n++
			}
		}
		if n > bestN {
			bestN, bestY = n, y
		}
	}
	top := bestY - 28
	if top < 0 {
		top = 0
	}
	bot := bestY + 36
	if bot > b.Dy() {
		bot = b.Dy()
	}
	crop := image.NewRGBA(image.Rect(0, 0, 520, bot-top))
	draw.Draw(crop, crop.Bounds(), img, image.Pt(250, top), draw.Src)
	out, err := os.Create(dst)
	if err != nil {
		panic(err)
	}
	if err := png.Encode(out, crop); err != nil {
		panic(err)
	}
	_ = out.Close()
}

func writeCompare() {
	dir := filepath.Join("build", "compare")
	_ = os.MkdirAll(dir, 0o755)
	pairs := [][3]string{
		{"light-top.png", "build/reference/light-top.png", "build/shots/light.png"},
		{"light-outline.png", "build/reference/light-outline.png", "build/shots/light.png"},
		{"light-files-top.png", "build/reference/light-files-top.png", "build/shots/files.png"},
		{"code-table.png", "build/reference/light-code-table.png", "build/shots/scroll-mid.png"},
		{"math.png", "build/reference/light-math.png", "build/shots/math.png"},
		{"alerts.png", "build/reference/light-top.png", "build/shots/alerts.png"},
		{"html-end.png", "build/reference/light-html-end.png", "build/shots/scroll-end.png"},
		{"info.png", "build/reference/light-details-info.png", "build/shots/info.png"},
	}
	for _, p := range pairs {
		left := readPNG(p[1])
		right := readPNG(p[2])
		h := left.Bounds().Dy()
		if right.Bounds().Dy() > h {
			h = right.Bounds().Dy()
		}
		w := left.Bounds().Dx() + right.Bounds().Dx() + 8
		out := image.NewRGBA(image.Rect(0, 0, w, h))
		draw.Draw(out, left.Bounds(), left, left.Bounds().Min, draw.Src)
		draw.Draw(out, image.Rect(left.Bounds().Dx()+8, 0, w, right.Bounds().Dy()), right, right.Bounds().Min, draw.Src)
		f, err := os.Create(filepath.Join(dir, p[0]))
		if err != nil {
			panic(err)
		}
		if err := png.Encode(f, out); err != nil {
			panic(err)
		}
		_ = f.Close()
	}
}

func readPNG(path string) image.Image {
	f, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	img, err := png.Decode(f)
	_ = f.Close()
	if err != nil {
		panic(err)
	}
	return img
}
