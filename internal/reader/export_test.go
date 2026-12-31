package reader

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	_ "github.com/egoist/mygo/locales/zh-Hans"
	"github.com/egoist/mygo/ui"
)

func waitExportIdle(t *testing.T, live *ui.Tester, r *Reader) {
	t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		if !r.exportBusy() {
			live.Frame()
			r.ShowRead()
			live.Frame()
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("export still running")
}

func waitExportFile(t *testing.T, live *ui.Tester, r *Reader, path string) {
	t.Helper()
	waitExportIdle(t, live, r)
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("export file missing: %s err=%q", path, r.errText.Peek())
	}
}

func waitExportErr(t *testing.T, live *ui.Tester, r *Reader, want string) {
	t.Helper()
	waitExportIdle(t, live, r)
	if !strings.Contains(r.errText.Peek(), want) {
		t.Fatalf("missing error %q: %q", want, r.errText.Peek())
	}
}

func TestExportWholeDocumentPNG(t *testing.T) {
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	demo, err := filepath.Abs(filepath.Join("..", "..", "samples", "demo.md"))
	if err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: demo, Persist: false})
	t.Cleanup(r.Close)
	live := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(live.Close)
	live.SetLocale("zh-Hans")
	live.Frame()
	r.ShowRead()
	live.Frame()
	live.Scroll(ui.Point{X: 700, Y: 400}, 0, 900)
	live.Frame()
	y := r.scroll.Y()
	src := r.source.Peek()
	themeName := r.theme.Peek()

	out := filepath.Join(t.TempDir(), "demo.png")
	r.export.saveTo = out
	r.ExportPNG()
	waitExportFile(t, live, r, out)
	live.SetLocale("zh-Hans")
	live.Frame()
	r.ShowRead()
	live.Frame()

	if r.scroll.Y() != y {
		t.Fatalf("export moved live scroll from %v to %v", y, r.scroll.Y())
	}
	if r.source.Peek() != src || r.theme.Peek() != themeName {
		t.Fatal("export changed live document state")
	}
	if !live.HasText("Markdown 阅读器演示") {
		t.Fatalf("live view lost content: %q", live.Texts())
	}
	img := readExportPNG(t, out)
	if img.Bounds().Dy() < 1200 {
		t.Fatalf("exported image too short: %v", img.Bounds())
	}
	if img.Bounds().Dx() < 320 {
		t.Fatalf("exported image too narrow: %v", img.Bounds())
	}
	if countInk(img) < 200 {
		t.Fatalf("exported image looks blank")
	}
}

func TestExportUsesCurrentTheme(t *testing.T) {
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	dir := t.TempDir()
	p := filepath.Join(dir, "note.md")
	if err := os.WriteFile(p, []byte("# Title\n\nHello export theme.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: p, Persist: false})
	t.Cleanup(r.Close)
	live := ui.NewTester(r.View, 900, 640)
	t.Cleanup(live.Close)
	live.Frame()
	r.ShowRead()
	live.Frame()

	lightPath := filepath.Join(dir, "light.png")
	r.export.saveTo = lightPath
	r.ExportPNG()
	waitExportFile(t, live, r, lightPath)
	light := readExportPNG(t, lightPath)

	r.ToggleTheme()
	live.Frame()
	r.ShowRead()
	live.Frame()
	darkPath := filepath.Join(dir, "dark.png")
	r.export.saveTo = darkPath
	r.ExportPNG()
	waitExportFile(t, live, r, darkPath)
	dark := readExportPNG(t, darkPath)

	if sameExportPixels(light, dark) {
		t.Fatal("dark export matches light export")
	}
	if light.RGBAAt(2, 2).R < 240 {
		t.Fatalf("light page is not light: %+v", light.RGBAAt(2, 2))
	}
	if dark.RGBAAt(2, 2).R > 40 {
		t.Fatalf("dark page is not dark: %+v", dark.RGBAAt(2, 2))
	}
}

func TestExportSelectionSmallerThanDocument(t *testing.T) {
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	demo, err := filepath.Abs(filepath.Join("..", "..", "samples", "demo.md"))
	if err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: demo, Persist: false})
	t.Cleanup(r.Close)
	live := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(live.Close)
	live.SetLocale("zh-Hans")
	live.Frame()
	r.ShowRead()
	live.Frame()

	full := filepath.Join(t.TempDir(), "full.png")
	r.export.saveTo = full
	r.ExportPNG()
	waitExportFile(t, live, r, full)
	fullImg := readExportPNG(t, full)

	box, ok := live.Find("这是一份覆盖常用语法的阅读样例。打开后可以直接滚动、查找和跳转大纲。")
	if !ok {
		t.Fatal("intro missing")
	}
	live.Drag(ui.Point{X: box.X + 4, Y: box.Y + box.H/2}, ui.Point{X: box.X + box.W - 4, Y: box.Y + box.H/2})
	live.Frame()
	r.ShowRead()
	live.Frame()
	if r.currentSelection() == "" {
		t.Fatal("selection empty after drag")
	}
	sel := filepath.Join(t.TempDir(), "sel.png")
	r.export.saveTo = sel
	r.ExportSelection()
	waitExportFile(t, live, r, sel)
	selImg := readExportPNG(t, sel)
	if selImg.Bounds().Dy() >= fullImg.Bounds().Dy() {
		t.Fatalf("selection export height %d, full %d", selImg.Bounds().Dy(), fullImg.Bounds().Dy())
	}
}

func TestExportWaitsForLocalImage(t *testing.T) {
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	dir := t.TempDir()
	writePNGColor(t, filepath.Join(dir, "pic.png"), color.RGBA{20, 80, 160, 255})
	p := filepath.Join(dir, "pic.md")
	if err := os.WriteFile(p, []byte("# Pic\n\n![pic](pic.png)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: p, Persist: false})
	t.Cleanup(r.Close)
	live := ui.NewTester(r.View, 900, 640)
	t.Cleanup(live.Close)
	live.Frame()
	r.ShowRead()
	live.Frame()

	out := filepath.Join(dir, "pic-export.png")
	r.export.saveTo = out
	r.ExportPNG()
	waitExportFile(t, live, r, out)
	img := readExportPNG(t, out)
	if n := countBlue(img); n < 20 {
		t.Fatalf("exported image missing picture pixels, blue=%d", n)
	}
}

func TestExportRejectsOverlongDocument(t *testing.T) {
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	dir := t.TempDir()
	p := filepath.Join(dir, "long.md")
	var b strings.Builder
	for i := 0; i < 900; i++ {
		b.WriteString("段落文字，用来把导出高度推过上限。\n\n")
	}
	if err := os.WriteFile(p, []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: p, Persist: false})
	t.Cleanup(r.Close)
	live := ui.NewTester(r.View, 900, 640)
	t.Cleanup(live.Close)
	live.Frame()
	r.ShowRead()
	live.Frame()
	r.export.saveTo = filepath.Join(dir, "long.png")
	r.ExportPNG()
	waitExportErr(t, live, r, "文档过长")
	if _, err := os.Stat(r.export.saveTo); err == nil {
		t.Fatal("overlong export still wrote a file")
	}
}

func TestExportMenuShortcutAndContext(t *testing.T) {
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	demo, err := filepath.Abs(filepath.Join("..", "..", "samples", "demo.md"))
	if err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: demo, Persist: false})
	t.Cleanup(r.Close)
	live := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(live.Close)
	live.SetLocale("zh-Hans")
	live.Frame()
	r.ShowRead()
	live.Frame()

	found := false
	for _, c := range r.ExportedCommands() {
		if c.ID == "export" && c.Shortcut == "Ctrl+Shift+X" && c.Label == "导出为图片" {
			found = true
		}
	}
	if !found {
		t.Fatal("export command missing")
	}

	menuOut := filepath.Join(t.TempDir(), "menu.png")
	r.export.saveTo = menuOut
	if err := live.Click("菜单"); err != nil {
		t.Fatal(err)
	}
	live.Frame()
	r.ShowRead()
	live.Frame()
	if err := live.ChooseMenuItem("导出为图片"); err != nil {
		t.Fatalf("title menu missing export: %v menu=%q", err, live.Menu())
	}
	waitExportFile(t, live, r, menuOut)

	out := filepath.Join(t.TempDir(), "shortcut.png")
	r.export.saveTo = out
	live.Key(ui.Cmd|ui.Shift, ui.KeyX)
	waitExportFile(t, live, r, out)

	box, ok := live.Find("这是一份覆盖常用语法的阅读样例。打开后可以直接滚动、查找和跳转大纲。")
	if !ok {
		t.Fatal("intro missing")
	}
	live.Drag(ui.Point{X: box.X + 4, Y: box.Y + box.H/2}, ui.Point{X: box.X + box.W - 4, Y: box.Y + box.H/2})
	live.Frame()
	r.ShowRead()
	live.Frame()
	live.RightClickAt(ui.Point{X: box.X + 8, Y: box.Y + box.H/2})
	live.Frame()
	menu := strings.Join(live.Menu(), "\n")
	if !strings.Contains(menu, "导出所选为图片") {
		t.Fatalf("context menu missing selection export: %q", live.Menu())
	}
}

func TestExportWidthMatchesLivePageAt1100(t *testing.T) {
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	demo, err := filepath.Abs(filepath.Join("..", "..", "samples", "demo.md"))
	if err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: demo, Persist: false})
	t.Cleanup(r.Close)
	live := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(live.Close)
	live.SetLocale("zh-Hans")
	live.Frame()
	r.ShowRead()
	live.Frame()
	if !r.left.Peek() || !r.right.Peek() {
		t.Fatal("need both sidebars open")
	}
	box, ok := live.Find("这是一份覆盖常用语法的阅读样例。打开后可以直接滚动、查找和跳转大纲。")
	if !ok {
		t.Fatal("intro missing")
	}
	if box.H < 40 {
		t.Fatalf("live intro did not wrap at 1100: %+v", box)
	}
	out := filepath.Join(t.TempDir(), "width.png")
	r.export.saveTo = out
	r.ExportPNG()
	waitExportFile(t, live, r, out)
	img := readExportPNG(t, out)
	want := 1100 - 241 - 261
	if img.Bounds().Dx() != want {
		t.Fatalf("export width %d, live page %d", img.Bounds().Dx(), want)
	}
}

func TestExportMenuIgnoresSelection(t *testing.T) {
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	demo, err := filepath.Abs(filepath.Join("..", "..", "samples", "demo.md"))
	if err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: demo, Persist: false})
	t.Cleanup(r.Close)
	live := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(live.Close)
	live.SetLocale("zh-Hans")
	live.Frame()
	r.ShowRead()
	live.Frame()

	full := filepath.Join(t.TempDir(), "full.png")
	r.export.saveTo = full
	r.ExportPNG()
	waitExportFile(t, live, r, full)
	fullH := readExportPNG(t, full).Bounds().Dy()

	box, ok := live.Find("这是一份覆盖常用语法的阅读样例。打开后可以直接滚动、查找和跳转大纲。")
	if !ok {
		t.Fatal("intro missing")
	}
	live.Drag(ui.Point{X: box.X + 4, Y: box.Y + box.H/2}, ui.Point{X: box.X + box.W - 4, Y: box.Y + box.H/2})
	live.Frame()
	r.ShowRead()
	live.Frame()
	if r.currentSelection() == "" {
		t.Fatal("selection empty after drag")
	}

	menuOut := filepath.Join(t.TempDir(), "menu-sel.png")
	r.export.saveTo = menuOut
	if err := live.Click("菜单"); err != nil {
		t.Fatal(err)
	}
	live.Frame()
	r.ShowRead()
	live.Frame()
	if err := live.ChooseMenuItem("导出为图片"); err != nil {
		t.Fatal(err)
	}
	waitExportFile(t, live, r, menuOut)
	menuH := readExportPNG(t, menuOut).Bounds().Dy()
	if menuH < fullH-20 {
		t.Fatalf("title menu exported selection height %d, whole document %d", menuH, fullH)
	}

	nativeOut := filepath.Join(t.TempDir(), "native-sel.png")
	r.export.saveTo = nativeOut
	r.ExportMenuItems()[0].Click(nil, nil)
	waitExportFile(t, live, r, nativeOut)
	nativeH := readExportPNG(t, nativeOut).Bounds().Dy()
	if nativeH < fullH-20 {
		t.Fatalf("native menu exported selection height %d, whole document %d", nativeH, fullH)
	}

	short := filepath.Join(t.TempDir(), "shortcut-sel.png")
	r.export.saveTo = short
	live.Key(ui.Cmd|ui.Shift, ui.KeyX)
	waitExportFile(t, live, r, short)
	shortH := readExportPNG(t, short).Bounds().Dy()
	if shortH >= fullH-20 {
		t.Fatalf("Ctrl+Shift+X exported whole document height %d, want selection", shortH)
	}
}

func TestExportEmptyDocument(t *testing.T) {
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	r := New(Options{Persist: false})
	t.Cleanup(r.Close)
	live := ui.NewTester(r.View, 900, 640)
	t.Cleanup(live.Close)
	live.Frame()
	r.ShowRead()
	live.Frame()
	r.export.saveTo = filepath.Join(t.TempDir(), "empty.png")
	r.ExportPNG()
	waitExportErr(t, live, r, "没有打开的文档")
}

func readExportPNG(t *testing.T, path string) *image.RGBA {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	out, ok := img.(*image.RGBA)
	if ok {
		return out
	}
	b := img.Bounds()
	rgba := image.NewRGBA(b)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			rgba.Set(x, y, img.At(x, y))
		}
	}
	return rgba
}

func countInk(img *image.RGBA) int {
	n := 0
	b := img.Bounds()
	bg := img.RGBAAt(b.Min.X+2, b.Min.Y+2)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := img.RGBAAt(x, y)
			if c.R != bg.R || c.G != bg.G || c.B != bg.B {
				n++
			}
		}
	}
	return n
}

func sameExportPixels(a, b *image.RGBA) bool {
	if a.Bounds() != b.Bounds() {
		return false
	}
	return bytes.Equal(a.Pix, b.Pix)
}
