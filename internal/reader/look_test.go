package reader

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	"mdreader/internal/doc"
)

func TestInfoPaneMetaAndDiskRefresh(t *testing.T) {
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	dir := t.TempDir()
	p := filepath.Join(dir, "note.md")
	if err := os.WriteFile(p, []byte("# Title\n\nhello world\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: p, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if err := tt.Click("信息"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	meta := doc.ReadMeta(p)
	for _, want := range []string{
		"名称", "note.md", "目录", dir, "创建时间", "修改时间", "大小",
		doc.FormatTime(meta.Created), doc.FormatTime(meta.Modified), doc.FormatSize(meta.Size),
		"词", "字符", "标题",
	} {
		if !tt.HasText(want) {
			t.Fatalf("missing %q in %q", want, tt.Texts())
		}
	}
	if tt.HasText("阅读时间") {
		t.Fatalf("reading time still shown: %q", tt.Texts())
	}
	if err := os.WriteFile(p, []byte("# Title\n\nhello world, and more words for a larger file.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r.checkDisk()
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	next := doc.ReadMeta(p)
	if next.Size == meta.Size {
		t.Fatal("file size did not change")
	}
	if !tt.HasText(doc.FormatSize(next.Size)) {
		t.Fatalf("size did not refresh: want %q in %q", doc.FormatSize(next.Size), tt.Texts())
	}
}

func TestDemoInfoSizeMatchesReference(t *testing.T) {
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	demo, err := filepath.Abs(filepath.Join("..", "..", "samples", "demo.md"))
	if err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: demo, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 1280, 840)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if err := tt.Click("信息"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !tt.HasText("1.7 KB (1,687 bytes)") {
		t.Fatalf("size text %q", tt.Texts())
	}
	if !tt.HasText(filepath.Dir(demo)) {
		t.Fatalf("directory missing: %q", tt.Texts())
	}
}

func TestCodeBlockHasNoCard(t *testing.T) {
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	demo, err := filepath.Abs(filepath.Join("..", "..", "samples", "demo.md"))
	if err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: demo, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 1280, 840)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	tt.Scroll(ui.Point{X: 700, Y: 400}, 0, 900)
	tt.Frame()
	box, ok := tt.Find("package main\n\nfunc main() {\n    println(\"hello\")\n}")
	if !ok {
		t.Fatalf("code missing: %q", tt.Texts())
	}
	img := tt.Image()
	card := 0
	x0, y0 := int(box.X)-16, int(box.Y)-8
	x1, y1 := int(box.X+box.W)+16, int(box.Y+box.H)+8
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			c := img.RGBAAt(x, y)
			if c.R == 250 && c.G == 251 && c.B == 252 {
				card++
			}
			if c.R == 230 && c.G == 230 && c.B == 234 {
				card++
			}
		}
	}
	left := img.RGBAAt(int(box.X)-10, int(box.Y+box.H/2))
	t.Logf("code card pixels=%d left=%+v box=%+v", card, left, box)
	if card > 8 {
		t.Fatalf("code block still has card fill or border: %d pixels", card)
	}
	if left.R < 252 || left.G < 252 || left.B < 252 {
		t.Fatalf("code pad is not page white: %+v", left)
	}
}

func TestDiagramNodeUsesPageFill(t *testing.T) {
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	demo, err := filepath.Abs(filepath.Join("..", "..", "samples", "demo.md"))
	if err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: demo, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 1280, 840)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	tt.Scroll(ui.Point{X: 700, Y: 400}, 0, 2100)
	tt.Frame()
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	img := tt.Image()
	pale, old := 0, 0
	b := img.Bounds()
	for y := 60; y < 500 && y < b.Max.Y; y++ {
		for x := 400; x < 900 && x < b.Max.X; x++ {
			c := img.RGBAAt(x, y)
			if c.R >= 245 && c.R <= 249 && c.G >= 245 && c.G <= 249 && c.B >= 247 && c.B <= 251 {
				pale++
			}
			if c.R >= 241 && c.R <= 244 && c.G >= 241 && c.G <= 244 && c.B >= 241 && c.B <= 244 {
				old++
			}
		}
	}
	t.Logf("diagram pale=%d old=%d", pale, old)
	if pale < 2000 {
		t.Fatalf("diagram nodes are not the pale page fill: pale=%d old=%d", pale, old)
	}
	if old > 40 {
		t.Fatalf("diagram still uses the default gray fill: old=%d", old)
	}
}

func TestOutlineRowIsQuietFill(t *testing.T) {
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	demo, err := filepath.Abs(filepath.Join("..", "..", "samples", "demo.md"))
	if err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: demo, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 1280, 840)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	box, ok := tt.Find("折叠 Markdown 阅读器演示")
	if !ok {
		t.Fatalf("outline row missing: %q", tt.Texts())
	}
	img := tt.Image()
	c := img.RGBAAt(int(box.X+box.W+40), int(box.Y+box.H/2))
	t.Logf("outline fill=%+v box=%+v", c, box)
	if c.B > c.R+8 && int(c.B) > 240 {
		t.Fatalf("outline still uses a blue pill: %+v", c)
	}
	if int(c.R) > 248 && int(c.G) > 248 && int(c.B) > 248 {
		t.Fatalf("current outline row has no full-row fill: %+v", c)
	}
}
