package main

import (
	"image"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"

	_ "github.com/egoist/mygo/locales/zh-Hans"
	"github.com/egoist/mygo/ui"

	"mdreader/internal/reader"
)

func main() {
	_ = os.Setenv("MDREADER_CONFIG", filepath.Join(os.TempDir(), "mdreader-typeshots-config"))
	out := "build/compare"
	if len(os.Args) > 1 {
		out = os.Args[1]
	}
	_ = os.MkdirAll(out, 0o755)
	docs := []struct{ name, path string }{
		{"zh", "samples/type/zh.md"},
		{"en", "samples/type/en.md"},
		{"mixed", "samples/type/mixed.md"},
	}
	for _, d := range docs {
		abs, _ := filepath.Abs(d.path)
		for _, kind := range []struct {
			suffix string
			w, h   float32
			dark   bool
		}{
			{"light", 1280, 840, false},
			{"dark", 1280, 840, true},
			{"narrow", 640, 760, false},
		} {
			after := filepath.Join(out, "after-type-"+d.name+"-"+kind.suffix+".png")
			shot(after, abs, kind.w, kind.h, kind.dark)
			before := filepath.Join("build", "compare", "before", "type-"+d.name+"-"+kind.suffix+".png")
			pair(before, after, filepath.Join(out, "type-"+d.name+"-"+kind.suffix+".png"))
		}
	}
}

func shot(name, path string, w, h float32, dark bool) {
	r := reader.New(reader.Options{Path: path, Persist: false})
	if dark {
		r.ToggleTheme()
	}
	tt := ui.NewTesterWith(r.View, w, h, ui.TesterOptions{Dark: dark})
	tt.SetLocale("zh-Hans")
	tt.Advance(0)
	f, err := os.Create(name)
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

func pair(leftPath, rightPath, dst string) {
	left := readPNG(leftPath)
	right := readPNG(rightPath)
	h := left.Bounds().Dy()
	if right.Bounds().Dy() > h {
		h = right.Bounds().Dy()
	}
	w := left.Bounds().Dx() + right.Bounds().Dx() + 8
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(out, left.Bounds(), left, left.Bounds().Min, draw.Src)
	draw.Draw(out, image.Rect(left.Bounds().Dx()+8, 0, w, right.Bounds().Dy()), right, right.Bounds().Min, draw.Src)
	f, err := os.Create(dst)
	if err != nil {
		panic(err)
	}
	if err := png.Encode(f, out); err != nil {
		panic(err)
	}
	_ = f.Close()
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
