package reader

import (
	"image"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	s "github.com/egoist/mygo/style"

	"mdreader/internal/mdview"
	"mdreader/internal/theme"
)

func TestStandaloneHTMLImageCenters(t *testing.T) {
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	demo, err := filepath.Abs(filepath.Join("..", "..", "samples", "demo.md"))
	if err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: demo, Persist: false})
	t.Cleanup(r.Close)
	r.ShowRead()
	r.left.Set(false)
	r.right.Set(false)
	tt := ui.NewTester(r.View, 1280, 840)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	tt.Advance(0)
	tt.Frame()
	tt.Scroll(ui.Point{X: 700, Y: 400}, 0, 4000)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	tt.Advance(0)
	tt.Frame()
	htmlHead, ok := tt.Find("HTML")
	if !ok {
		t.Fatal("HTML heading missing after scroll")
	}
	x0, x1, n := imageRun(tt.Image(), int(htmlHead.Y+htmlHead.H), 300, 340)
	if n < 80 {
		t.Fatalf("HTML image not painted, rows=%d", n)
	}
	imgMid := (x0 + x1) / 2
	colMid := int(htmlHead.X + htmlHead.W/2)
	t.Logf("html image x=%d-%d mid=%d heading mid=%d w=%d", x0, x1, imgMid, colMid, x1-x0+1)
	if x1-x0+1 < 300 || x1-x0+1 > 340 {
		t.Fatalf("html image width %d, want demo.png 320", x1-x0+1)
	}
	if absInt(imgMid-colMid) > 8 {
		t.Fatalf("html image mid %d, column mid %d", imgMid, colMid)
	}
	if x0 < int(htmlHead.X)+40 {
		t.Fatalf("html image left %d still near heading left %.0f", x0, htmlHead.X)
	}
}

func TestWideMeasureCentersWithPanelsClosed(t *testing.T) {
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	demo, err := filepath.Abs(filepath.Join("..", "..", "samples", "demo.md"))
	if err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: demo, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTesterWith(r.View, 1600, 900, ui.TesterOptions{})
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	r.ToggleSidebar()
	tt.Advance(300 * time.Millisecond)
	if r.left.Peek() || r.right.Peek() {
		t.Fatalf("sidebar still open left=%v right=%v", r.left.Peek(), r.right.Peek())
	}
	img := tt.Image()
	left := img.RGBAAt(40, 200)
	if left.R < 250 || left.G < 250 || left.B < 250 {
		t.Fatalf("left edge still pane-colored: %+v", left)
	}
	title, ok := tt.Find("Markdown 阅读器演示")
	if !ok {
		t.Fatal("title missing")
	}
	mid := title.X + title.W/2
	t.Logf("wide title x=%.0f w=%.0f mid=%.0f left=%+v", title.X, title.W, mid, left)
	em := theme.SizeBody
	wantW := max(float32(em)*pageMin, 1600*pageShare)
	if want := (1600 - wantW) / 2; title.X < want-12 || title.X > want+12 {
		t.Fatalf("title left %.0f, want the page centered at %.0f", title.X, want)
	}
	r.ToggleFullWidth()
	tt.Frame()
	tt.Frame()
	title, _ = tt.Find("Markdown 阅读器演示")
	if title.X > 120 {
		t.Fatalf("full width title left %.0f, want the body to use the window", title.X)
	}
}

func imageRun(img *image.RGBA, y0, minW, maxW int) (minX, maxX, rows int) {
	b := img.Bounds()
	minX, maxX = b.Max.X, b.Min.X
	if y0 < b.Min.Y {
		y0 = b.Min.Y
	}
	bestN, bestX0, bestX1 := 0, 0, 0
	for y := y0; y < b.Max.Y; y++ {
		x := b.Min.X
		for x < b.Max.X {
			if !demoPixel(img.RGBAAt(x, y)) {
				x++
				continue
			}
			x0 := x
			for x < b.Max.X && demoPixel(img.RGBAAt(x, y)) {
				x++
			}
			w := x - x0
			if w >= minW && w <= maxW && w > bestN {
				bestN, bestX0, bestX1 = w, x0, x-1
			}
		}
		if bestN >= minW {
			rows++
			if bestX0 < minX {
				minX = bestX0
			}
			if bestX1 > maxX {
				maxX = bestX1
			}
		}
	}
	return minX, maxX, rows
}

func demoPixel(c color.RGBA) bool {
	return c.A > 200 && c.R < 140 && c.G > 130 && c.B > 130 && int(c.G)-int(c.R) > 30 && int(c.B)-int(c.R) > 30 && absInt(int(c.G)-int(c.B)) < 50
}

func TestMeasureScalesWithZoom(t *testing.T) {
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	src := strings.Repeat("汉字排版宽度测试内容，用来填满一行并折到下一行。", 12) + "\n"
	widthAt := func(zoom float32) int {
		r := New(Options{Persist: false})
		t.Cleanup(r.Close)
		r.setSource(src)
		r.left.Set(false)
		r.right.Set(false)
		r.zoom.Set(zoom)
		tt := ui.NewTester(r.View, 1280, 840)
		t.Cleanup(tt.Close)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		r.ShowRead()
		tt.Frame()
		w, ok := bodyInkWidth(tt.Image())
		if !ok {
			t.Fatal("body text missing")
		}
		return w
	}
	w1 := widthAt(1)
	w2 := widthAt(1.25)
	// The line keeps its characters as the text grows, until the pane is full.
	if w1 < 680 || w1 > 760 {
		t.Fatalf("zoom 1 body width %d, want 44em to 46.4em", w1)
	}
	if w2 < 880 || w2 > 940 {
		t.Fatalf("zoom 1.25 body width %d, want 44em", w2)
	}
	t.Logf("window widths zoom1=%d zoom1.25=%d", w1, w2)
}

func TestHeadingSpaceAboveGreaterThanBelow(t *testing.T) {
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	r := New(Options{Persist: false})
	t.Cleanup(r.Close)
	r.setSource("前文段落。\n\n## 间距标题\n\n后文段落。\n")
	r.left.Set(false)
	r.right.Set(false)
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	bands := inkBands(tt.Image(), 80, 400)
	if len(bands) < 3 {
		t.Fatalf("need intro, heading, body; got %d bands", len(bands))
	}
	above := bands[1].y0 - bands[0].y1
	below := bands[2].y0 - bands[1].y1
	t.Logf("heading gap above=%d below=%d", above, below)
	if above <= below {
		t.Fatalf("heading space above %d <= below %d", above, below)
	}
}

func TestAutospaceWidensCopyUnchanged(t *testing.T) {
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	on := lineInkWidth(t, "用Go写\n", true)
	off := lineInkWidth(t, "用Go写\n", false)
	want := 2 * theme.Autospace * theme.SizeBody
	got := float32(on - off)
	t.Logf("autospace on=%d off=%d delta=%.2f want=%.2f", on, off, got, want)
	if abs32(got-want) > 2 {
		t.Fatalf("autospace delta %.2f, want %.2f ±2", got, want)
	}
	r := New(Options{Persist: false})
	t.Cleanup(r.Close)
	r.setSource("用Go写\n")
	r.left.Set(false)
	r.right.Set(false)
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if err := tt.Click("用Go写"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	if !tt.Command("copy") {
		tt.Key(ui.Cmd, ui.KeyC)
	}
	clip := tt.Clipboard()
	if !strings.Contains(clip, "用Go写") {
		t.Fatalf("clipboard %q", clip)
	}
	if strings.Contains(clip, "用 Go") || strings.Contains(clip, "Go 写") {
		t.Fatalf("autospace inserted characters: %q", clip)
	}
}

func TestPrettyWrapCost(t *testing.T) {
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	var b strings.Builder
	line := "Pretty wrapping is measured on a paragraph that wraps across several lines of Latin text so the last line is not a single leftover word. "
	for i := 0; i < 80; i++ {
		b.WriteString(strings.Repeat(line, 4))
		b.WriteString("\n\n")
	}
	src := b.String()
	pretty := layoutCost(t, src, false)
	plain := layoutCost(t, src, true)
	t.Logf("multi-line latin layout pretty=%s plain=%s", pretty, plain)
	if pretty > 3*time.Second {
		t.Fatalf("pretty wrapping too expensive: %s", pretty)
	}
}

func TestFindMatchAfterCode(t *testing.T) {
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	var b strings.Builder
	b.WriteString("alpha before\n\n```\nalpha in code\n```\n\n")
	for i := 0; i < 30; i++ {
		b.WriteString("padding paragraph so the later match starts off screen.\n\n")
	}
	b.WriteString("alpha after code\n")
	r := New(Options{Persist: false})
	t.Cleanup(r.Close)
	r.setSource(b.String())
	r.left.Set(false)
	r.right.Set(false)
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	r.OpenFind()
	tt.Type("alpha")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	tt.Advance(0)
	tt.Frame()
	if n := r.found.Count(); n != 3 {
		t.Fatalf("match count %d, want 3", n)
	}
	r.match.Set(2)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	tt.Advance(0)
	tt.Frame()
	box, ok := tt.Find("alpha after code")
	if !ok {
		t.Fatal("match after the code block missing")
	}
	if box.Y < 40 || box.Y > 720 {
		t.Fatalf("match after code at y=%.0f, not in view", box.Y)
	}
	tt.Type("x")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if r.match.Peek() != 0 {
		t.Fatalf("query change left match index %d", r.match.Peek())
	}
}

func TestNarrowToggleOpensOverlay(t *testing.T) {
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	r := New(Options{Persist: false})
	t.Cleanup(r.Close)
	r.setSource("窄窗。\n")
	tt := ui.NewTester(r.View, 640, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	left, right := r.left.Peek(), r.right.Peek()
	r.ToggleLeft()
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if r.left.Peek() != left || r.right.Peek() != right {
		t.Fatalf("narrow toggle flipped saved panels: left %v right %v", r.left.Peek(), r.right.Peek())
	}
	if !tt.HasText("打开文件") {
		t.Fatalf("narrow toggle did not open files overlay: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if r.leftOver.Peek() || tt.HasText("打开文件") {
		t.Fatal("esc did not close the files overlay")
	}
	r.ToggleLeft()
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	tt.ClickAt(ui.Point{X: 200, Y: 400})
	tt.Frame()
	if r.leftOver.Peek() {
		t.Fatal("outside click did not close the files overlay")
	}
}

func TestNarrowOverlayClosesOnPick(t *testing.T) {
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	b := filepath.Join(dir, "b.md")
	if err := os.WriteFile(a, []byte("# Alpha heading\n\nbody\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("# Beta heading\n\nbody\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: a, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 640, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	r.ToggleLeft()
	tt.Frame()
	if err := tt.Click("b.md"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	tt.Frame()
	if r.leftOver.Peek() {
		t.Fatal("choosing a file left the overlay open")
	}
	if !tt.HasText("Beta heading") {
		t.Fatalf("file pick did not open b.md: %q", tt.Texts())
	}
	r.ToggleRight()
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	tt.Frame()
	tt.ClickAt(ui.Point{X: 520, Y: 120})
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if r.rightOver.Peek() {
		t.Fatal("choosing a heading left the overlay open")
	}
}

func lineInkWidth(t *testing.T, src string, autospace bool) int {
	t.Helper()
	r := New(Options{Persist: false})
	t.Cleanup(r.Close)
	r.setSource(src)
	tt := ui.NewTester(func() {
		o := r.makeOptions()
		spec := theme.Of(theme.Light)
		md := *spec.Markdown
		md.FontSize = spec.FontSize
		if !autospace {
			md.Autospace = 0
		}
		o.Theme = &md
		ui.Column().Style(s.Padding(48)).Children(func() {
			mdview.View(r.source, o)
		})
	}, 1100, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	w, ok := inkWidthBand(tt.Image(), 0, 200)
	if !ok {
		t.Fatalf("line %q missing", src)
	}
	return w
}

func layoutCost(t *testing.T, src string, disablePretty bool) time.Duration {
	t.Helper()
	r := New(Options{Persist: false})
	t.Cleanup(r.Close)
	r.setSource(src)
	r.left.Set(false)
	r.right.Set(false)
	start := time.Now()
	tt := ui.NewTester(func() {
		o := r.makeOptions()
		o.DisablePretty = disablePretty
		mdview.View(r.source, o)
	}, 1100, 760)
	t.Cleanup(tt.Close)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	return time.Since(start)
}

func abs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func bodyInkWidth(img *image.RGBA) (int, bool) {
	b := img.Bounds()
	minX, maxX := b.Max.X, b.Min.X
	for y := 70; y < b.Max.Y-40; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if !ink(img.RGBAAt(x, y)) {
				continue
			}
			if x < minX {
				minX = x
			}
			if x > maxX {
				maxX = x
			}
		}
	}
	if maxX < minX {
		return 0, false
	}
	return maxX - minX + 1, true
}

type inkBand struct{ y0, y1 int }

func inkBands(img *image.RGBA, y0, y1 int) []inkBand {
	b := img.Bounds()
	if y1 > b.Max.Y {
		y1 = b.Max.Y
	}
	var out []inkBand
	in := false
	start := 0
	for y := y0; y < y1; y++ {
		hit := false
		for x := b.Min.X + 40; x < b.Max.X-40; x++ {
			if ink(img.RGBAAt(x, y)) {
				hit = true
				break
			}
		}
		if hit && !in {
			in, start = true, y
		}
		if !hit && in {
			in = false
			if y-1-start >= 6 {
				out = append(out, inkBand{start, y - 1})
			}
		}
	}
	if in && y1-1-start >= 6 {
		out = append(out, inkBand{start, y1 - 1})
	}
	return out
}

func TestHTMLRoundFixes(t *testing.T) {
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	dir := t.TempDir()
	writePNG(t, filepath.Join(dir, "badge.png"), 88, 20)
	if err := os.WriteFile(filepath.Join(dir, "b.md"), []byte("# Badge target\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	src := strings.Join([]string{
		"<p align=\"center\">居中折行的 HTML 段落需要足够长，才能在当前窗口的栏宽里折成两行以上，用来检查第二行是否仍然居中。后面再补一段同样长的说明，保证宽窗口里也会折行。</p>",
		"",
		"<p>第一块 HTML。</p>",
		"<p>第二块 HTML。</p>",
		"",
		"<p><b> x </b> and <strong> y </strong></p>",
		"",
		"<h2>Head<br>ing</h2>",
		"",
		"<table><tr><th>列</th></tr><tr><td>cell<br>line</td></tr></table>",
		"",
		"<a href=\"b.md\"><img src=\"badge.png\" alt=\"badge-one\"></a> <a href=\"b.md\"><img src=\"badge.png\" alt=\"badge-two\"></a>",
		"",
		"before ** x ** after",
		"",
	}, "\n")
	p := filepath.Join(dir, "h.md")
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: p, Persist: false})
	t.Cleanup(r.Close)
	r.left.Set(false)
	r.right.Set(false)
	tt := ui.NewTester(r.View, 1100, 900)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	waitForImages(tt)
	joined := strings.Join(tt.Texts(), "\n")
	if strings.Contains(joined, "**") {
		t.Fatalf("bold markers still showing: %q", tt.Texts())
	}
	if !strings.Contains(joined, "x") || !strings.Contains(joined, "y") {
		t.Fatalf("inner-space bold missing: %q", tt.Texts())
	}
	head, ok := tt.Find("Head ing")
	if !ok {
		t.Fatalf("heading br split or dropped: %q", tt.Texts())
	}
	cell, ok := tt.Find("cell line")
	if !ok {
		c1, ok1 := tt.Find("cell")
		c2, ok2 := tt.Find("line")
		if !ok1 || !ok2 {
			t.Fatalf("table cell br split: %q", tt.Texts())
		}
		if abs32(c1.Y-c2.Y) > 28 {
			t.Fatalf("br split table cell: cell y=%.0f line y=%.0f", c1.Y, c2.Y)
		}
		cell = c1
	}
	if head.H <= 0 || cell.H <= 0 {
		t.Fatal("heading or cell has no box")
	}
	one, ok1 := tt.Find("badge-one")
	two, ok2 := tt.Find("badge-two")
	if !ok1 || !ok2 {
		t.Fatalf("badge images missing: %q", tt.Texts())
	}
	if abs32(one.Y-two.Y) > 4 {
		t.Fatalf("badges not one row: y=%.0f and %.0f", one.Y, two.Y)
	}
	if two.X < one.X+one.W-2 {
		t.Fatalf("badges overlap or stacked: one x=%.0f w=%.0f two x=%.0f", one.X, one.W, two.X)
	}
	a, okA := tt.Find("第一块 HTML。")
	b, okB := tt.Find("第二块 HTML。")
	if !okA || !okB {
		t.Fatalf("html blocks missing: %q", tt.Texts())
	}
	gap := b.Y - (a.Y + a.H)
	t.Logf("html block gap=%.1f", gap)
	if gap < 8 {
		t.Fatalf("html blocks too tight: gap %.1f", gap)
	}
	center, ok := tt.Find("居中折行的 HTML 段落需要足够长，才能在当前窗口的栏宽里折成两行以上，用来检查第二行是否仍然居中。后面再补一段同样长的说明，保证宽窗口里也会折行。")
	if !ok {
		t.Fatal("centered html paragraph missing")
	}
	img := tt.Image()
	bands := inkBands(img, int(center.Y), int(center.Y+center.H)+2)
	if len(bands) < 2 {
		t.Fatalf("centered html did not wrap, bands=%d box=%+v", len(bands), center)
	}
	lefts := make([]int, 0, len(bands))
	rights := make([]int, 0, len(bands))
	for _, band := range bands {
		minX, maxX := img.Bounds().Max.X, img.Bounds().Min.X
		for y := band.y0; y <= band.y1; y++ {
			for x := int(center.X); x < int(center.X+center.W); x++ {
				if ink(img.RGBAAt(x, y)) {
					if x < minX {
						minX = x
					}
					if x > maxX {
						maxX = x
					}
				}
			}
		}
		lefts = append(lefts, minX)
		rights = append(rights, maxX)
	}
	t.Logf("centered html line lefts=%v rights=%v box x=%.0f w=%.0f", lefts, rights, center.X, center.W)
	if lefts[1]-lefts[0] < 20 && absInt(lefts[1]-int(center.X)) < 12 {
		t.Fatalf("wrapped centered html still left aligned: lefts=%v", lefts)
	}
	if err := tt.Click("badge-one"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	tt.Frame()
	if !tt.HasText("Badge target") {
		t.Fatalf("badge link did not open: %q", tt.Texts())
	}
}
