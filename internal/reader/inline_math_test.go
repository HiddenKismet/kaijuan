package reader

import (
	"image"
	"image/color"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestDemoMarkdownOpens(t *testing.T) {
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
	if !tt.HasText("含中文的文本公式") {
		tt.Scroll(ui.Point{X: 700, Y: 400}, 0, 1400)
		tt.Frame()
		r.ShowRead()
		tt.Frame()
	}
	if !tt.HasText("含中文的文本公式") {
		t.Fatalf("demo math line missing: %q", tt.Texts())
	}
	tt.Scroll(ui.Point{X: 700, Y: 400}, 0, 1500)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !tt.HasText("含中文的文本公式") {
		t.Fatalf("demo math line missing after scroll: %q", tt.Texts())
	}
}

func TestInlineMathBaseline(t *testing.T) {
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	formula := `速 $\color{red}{\text{速}}$`
	cases := []struct {
		name   string
		src    string
		w, h   float32
		zoom   float32
		scroll float32
	}{
		{name: "paragraph", src: formula + "。\n", w: 1100, h: 760},
		{name: "wrapped", src: "前文铺垫前文铺垫前文铺垫前文铺垫前文铺垫" + formula + "。\n", w: 640, h: 760},
		{name: "list", src: "- " + formula + "\n", w: 1100, h: 760},
		{name: "heading", src: "## " + formula + "\n", w: 1100, h: 760},
		{name: "table", src: "| 式 |\n| --- |\n| 速 $\\color{red}{\\text{速}}$ |\n", w: 1100, h: 760},
		{name: "zoom", src: formula + "。\n", w: 1100, h: 760, zoom: 1.25},
		{name: "scrolled", src: repeatPara(40) + formula + "。\n", w: 1100, h: 760, scroll: 1800},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := New(Options{Persist: false})
			t.Cleanup(r.Close)
			r.setSource(tc.src)
			r.left.Set(false)
			r.right.Set(false)
			if tc.zoom > 0 {
				r.zoom.Set(tc.zoom)
			}
			tt := ui.NewTester(r.View, tc.w, tc.h)
			t.Cleanup(tt.Close)
			tt.SetLocale("zh-Hans")
			tt.Frame()
			r.ShowRead()
			tt.Frame()
			if tc.scroll > 0 {
				tt.Scroll(ui.Point{X: tc.w / 2, Y: tc.h / 2}, 0, tc.scroll)
				tt.Frame()
				r.ShowRead()
				tt.Frame()
			}
			textBot, mathBot, ok := measureRedMathLine(tt.Image())
			if !ok {
				t.Fatalf("could not find text and red math glyphs")
			}
			if d := absInt(textBot - mathBot); d > 1 {
				t.Fatalf("bottoms differ by %d px: text %d math %d", d, textBot, mathBot)
			}
		})
	}
}

func TestMeasureDetectsFourPixelShift(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 80, 40))
	fillGlyph(img, 8, 10, 18, 28, color.RGBA{30, 30, 30, 255})
	fillGlyph(img, 36, 10, 18, 28, color.RGBA{220, 20, 20, 255})
	textBot, mathBot, ok := measureRedMathLine(img)
	if !ok || absInt(textBot-mathBot) > 1 {
		t.Fatalf("aligned glyphs: ok=%v text=%d math=%d", ok, textBot, mathBot)
	}
	shifted := image.NewRGBA(img.Bounds())
	copy(shifted.Pix, img.Pix)
	fillGlyph(shifted, 36, 10, 18, 28, color.RGBA{255, 255, 255, 255})
	fillGlyph(shifted, 36, 6, 18, 28, color.RGBA{220, 20, 20, 255})
	textBot, mathBot, ok = measureRedMathLine(shifted)
	if !ok {
		t.Fatal("shifted glyphs missing")
	}
	if absInt(textBot-mathBot) <= 1 {
		t.Fatalf("4px shift still passed: text %d math %d", textBot, mathBot)
	}
}

func TestCJKFractionGap(t *testing.T) {
	r := New(Options{Persist: false})
	t.Cleanup(r.Close)
	r.setSource("速度 $\\text{速度} = \\frac{\\text{路程}}{\\text{时间}}$。\n")
	r.left.Set(false)
	r.right.Set(false)
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	gap, ok := measureFractionGap(tt.Image())
	if !ok {
		t.Fatal("fraction bar missing")
	}
	if gap < 2 {
		t.Fatalf("fraction gap %d px", gap)
	}
}

func TestDemoFractionHangsBelowText(t *testing.T) {
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	line := "含中文的文本公式：速度 $\\text{速度} = \\frac{\\text{路程}}{\\text{时间}}$。\n"
	cases := []struct {
		name   string
		src    string
		scroll float32
		with   bool
	}{
		{name: "line", src: line},
		{name: "old-recipe", src: "---\ntitle: demo\n---\n\n" + repeatPara(24) + line, scroll: 1400, with: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := New(Options{Persist: false})
			t.Cleanup(r.Close)
			r.setSource(tc.src)
			r.left.Set(false)
			r.right.Set(false)
			var tt *ui.Tester
			if tc.with {
				tt = ui.NewTesterWith(r.View, 1100, 760, ui.TesterOptions{})
			} else {
				tt = ui.NewTester(r.View, 1100, 760)
			}
			t.Cleanup(tt.Close)
			tt.SetLocale("zh-Hans")
			if tc.scroll > 0 {
				tt.Scroll(ui.Point{X: 550, Y: 380}, 0, tc.scroll)
			}
			tt.Frame()
			r.ShowRead()
			tt.Frame()
			tt.Advance(0)
			textBot, mathBot, ok := measureFractionHang(tt.Image())
			if !ok {
				t.Fatal("fraction line missing")
			}
			if mathBot-textBot < 4 {
				t.Fatalf("denominator does not hang below text: text %d math %d", textBot, mathBot)
			}
		})
	}
}

func TestFractionHangDetectsRaisedDenominator(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 220, 40))
	fillGlyph(img, 8, 12, 40, 14, color.RGBA{30, 30, 30, 255})
	fillGlyph(img, 120, 4, 28, 10, color.RGBA{30, 30, 30, 255})
	fillGlyph(img, 118, 16, 32, 2, color.RGBA{30, 30, 30, 255})
	fillGlyph(img, 120, 20, 28, 6, color.RGBA{30, 30, 30, 255})
	textBot, mathBot, ok := measureFractionHang(img)
	if !ok {
		t.Fatal("raised fraction missing")
	}
	if mathBot-textBot >= 4 {
		t.Fatalf("raised denominator still passed: text %d math %d", textBot, mathBot)
	}
}

func TestDisplayMathCentered(t *testing.T) {
	r := New(Options{Persist: false})
	t.Cleanup(r.Close)
	r.setSource("前文\n\n$$\nx + y = 3\n$$\n")
	r.left.Set(false)
	r.right.Set(false)
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	cx, ok := mathBandCenter(tt.Image())
	if !ok {
		t.Fatal("display math missing")
	}
	mid := 550
	if absInt(cx-mid) > 24 {
		t.Fatalf("display math center %d, window mid %d", cx, mid)
	}
}

func TestWideDisplayMathFits(t *testing.T) {
	r := New(Options{Persist: false})
	t.Cleanup(r.Close)
	r.setSource("$$\n" + "x + y + z + w + v + u + t + s + r + q + p = 1\n$$\n")
	r.left.Set(false)
	r.right.Set(false)
	const width = 480
	tt := ui.NewTester(r.View, width, 760)
	t.Cleanup(tt.Close)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	tt.Frame()
	cx, right, ok := mathBandEdges(tt.Image())
	if !ok {
		t.Fatal("wide display math missing")
	}
	if right > width-12 {
		t.Fatalf("display math runs to x %d", right)
	}
	if absInt(cx-width/2) > 36 {
		t.Fatalf("wide display math center %d", cx)
	}
}

func TestNarrowKeepsPage(t *testing.T) {
	demo, err := filepath.Abs(filepath.Join("..", "..", "samples", "demo.md"))
	if err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: demo, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 640, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if tt.HasText("信息") || tt.HasText("打开文件") {
		t.Fatalf("narrow window still shows panels: %q", tt.Texts())
	}
	w, ok := inkWidthBand(tt.Image(), 70, 220)
	if !ok || w < 280 {
		t.Fatalf("page width %d", w)
	}
}

func TestIndependentPanels(t *testing.T) {
	r := New(Options{Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	r.ToggleLeft()
	tt.Frame()
	if r.left.Peek() || !r.right.Peek() {
		t.Fatalf("left %v right %v", r.left.Peek(), r.right.Peek())
	}
	if !tt.HasText("大纲") {
		t.Fatalf("outline closed with files: %q", tt.Texts())
	}
}

func repeatPara(n int) string {
	s := ""
	for i := 0; i < n; i++ {
		s += "段落。\n\n"
	}
	return s
}

func measureRedMathLine(img *image.RGBA) (textBot, mathBot int, ok bool) {
	b := img.Bounds()
	mathTop, mathBot := b.Max.Y, -1
	redMin, redMax := b.Max.X, -1
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if !isRed(img.RGBAAt(x, y)) {
				continue
			}
			if y < mathTop {
				mathTop = y
			}
			if y > mathBot {
				mathBot = y
			}
			if x < redMin {
				redMin = x
			}
			if x > redMax {
				redMax = x
			}
		}
	}
	if mathBot < 0 || mathBot-mathTop < 6 || redMax < 0 {
		return 0, 0, false
	}
	x0, x1 := redMin-160, redMin-2
	if x0 < b.Min.X {
		x0 = b.Min.X
	}
	textBot = -1
	textTop := b.Max.Y
	for y := mathTop - 6; y <= mathBot+6 && y < b.Max.Y; y++ {
		if y < b.Min.Y {
			continue
		}
		for x := x0; x < x1 && x < b.Max.X; x++ {
			if !isDark(img.RGBAAt(x, y)) {
				continue
			}
			if y < textTop {
				textTop = y
			}
			if y > textBot {
				textBot = y
			}
		}
	}
	if textBot < 0 || textBot-textTop < 6 {
		return 0, 0, false
	}
	return textBot, mathBot, true
}

func measureFractionHang(img *image.RGBA) (textBot, mathBot int, ok bool) {
	b := img.Bounds()
	type band struct{ y0, y1 int }
	var best band
	bestH := 0
	in := false
	y0 := 0
	flush := func(y1 int) {
		h := y1 - y0 + 1
		if h > bestH {
			bestH = h
			best = band{y0, y1}
		}
	}
	for y := b.Min.Y; y < b.Max.Y; y++ {
		hit := false
		for x := b.Min.X; x < b.Max.X; x++ {
			if ink(img.RGBAAt(x, y)) {
				hit = true
				break
			}
		}
		if hit && !in {
			in, y0 = true, y
		}
		if !hit && in {
			in = false
			flush(y - 1)
		}
	}
	if in {
		flush(b.Max.Y - 1)
	}
	if bestH < 16 {
		return 0, 0, false
	}
	inkMin, inkMax := b.Max.X, b.Min.X
	for y := best.y0; y <= best.y1; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if !ink(img.RGBAAt(x, y)) {
				continue
			}
			if x < inkMin {
				inkMin = x
			}
			if x > inkMax {
				inkMax = x
			}
		}
	}
	if inkMax-inkMin < 24 {
		return 0, 0, false
	}
	textBot, mathBot = -1, -1
	textRight := inkMin
	mathLeft := inkMax
	split := inkMin + (inkMax-inkMin)/2
	for y := best.y0; y <= best.y1; y++ {
		for x := inkMin; x < split; x++ {
			if !ink(img.RGBAAt(x, y)) {
				continue
			}
			if y > textBot {
				textBot = y
			}
			if x > textRight {
				textRight = x
			}
		}
	}
	if textBot < 0 {
		return 0, 0, false
	}
	for y := best.y0; y <= best.y1; y++ {
		for x := split; x <= inkMax; x++ {
			if !ink(img.RGBAAt(x, y)) {
				continue
			}
			if x < mathLeft {
				mathLeft = x
			}
			if y > mathBot {
				mathBot = y
			}
		}
	}
	if mathBot < 0 || mathLeft-textRight < 8 {
		return 0, 0, false
	}
	return textBot, mathBot, true
}

func measureFractionGap(img *image.RGBA) (int, bool) {
	b := img.Bounds()
	right := -1
	for y := b.Min.Y + 40; y < b.Max.Y-40; y++ {
		for x := b.Max.X - 24; x >= b.Min.X; x-- {
			if ink(img.RGBAAt(x, y)) && x > right {
				right = x
			}
		}
	}
	if right < 0 {
		return 0, false
	}
	left := right
	for x := right; x >= b.Min.X; x-- {
		hit := false
		for y := b.Min.Y + 40; y < b.Max.Y-40; y++ {
			if ink(img.RGBAAt(x, y)) {
				hit = true
				break
			}
		}
		if !hit && right-x > 8 {
			break
		}
		if hit {
			left = x
		}
	}
	if right-left < 12 {
		return 0, false
	}
	best := -1
	for y := b.Min.Y + 40; y < b.Max.Y-8; y++ {
		n := 0
		for x := left; x <= right; x++ {
			if ink(img.RGBAAt(x, y)) {
				n++
			}
		}
		if n*2 < right-left {
			continue
		}
		empty := 0
		for yy := y + 1; yy < b.Max.Y-4; yy++ {
			hit := false
			for x := left + 2; x <= right-2; x++ {
				if ink(img.RGBAAt(x, yy)) {
					hit = true
					break
				}
			}
			if !hit {
				empty++
				continue
			}
			if empty > best {
				best = empty
			}
			break
		}
	}
	if best < 0 {
		return 0, false
	}
	return best, true
}

func ink(c color.RGBA) bool {
	if c.A <= 160 {
		return false
	}
	if c.R >= 200 && c.G <= 40 && c.B <= 40 {
		return true
	}
	return c.R < 120 && absInt(int(c.R)-int(c.G)) < 40 && absInt(int(c.G)-int(c.B)) < 40
}

func mathBandCenter(img *image.RGBA) (int, bool) {
	cx, _, ok := mathBandEdges(img)
	return cx, ok
}

func mathBandEdges(img *image.RGBA) (center, right int, ok bool) {
	b := img.Bounds()
	type band struct{ y0, y1, minx, maxx int }
	var bands []band
	in := false
	y0 := 0
	for y := b.Min.Y + 40; y < b.Max.Y-10; y++ {
		hit := false
		for x := b.Min.X + 8; x < b.Max.X-8; x++ {
			if ink(img.RGBAAt(x, y)) {
				hit = true
				break
			}
		}
		if hit && !in {
			in, y0 = true, y
		}
		if !hit && in {
			in = false
			if y-y0 >= 8 {
				minx, maxx := b.Max.X, b.Min.X
				for yy := y0; yy < y; yy++ {
					for x := b.Min.X + 8; x < b.Max.X-8; x++ {
						if ink(img.RGBAAt(x, yy)) {
							if x < minx {
								minx = x
							}
							if x > maxx {
								maxx = x
							}
						}
					}
				}
				bands = append(bands, band{y0, y, minx, maxx})
			}
		}
	}
	if len(bands) == 0 {
		return 0, 0, false
	}
	last := bands[len(bands)-1]
	return (last.minx + last.maxx) / 2, last.maxx, true
}

func inkWidthBand(img *image.RGBA, y0, y1 int) (int, bool) {
	b := img.Bounds()
	minx, maxx := b.Max.X, b.Min.X
	for y := y0; y < y1 && y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if isDark(img.RGBAAt(x, y)) {
				if x < minx {
					minx = x
				}
				if x > maxx {
					maxx = x
				}
			}
		}
	}
	if maxx <= minx {
		return 0, false
	}
	return maxx - minx, true
}

func fillGlyph(img *image.RGBA, x, y, w, h int, c color.RGBA) {
	for yy := y; yy < y+h; yy++ {
		for xx := x; xx < x+w; xx++ {
			img.SetRGBA(xx, yy, c)
		}
	}
}

func isRed(c color.RGBA) bool {
	return c.A > 160 && c.R >= 200 && c.G <= 40 && c.B <= 40
}

func isDark(c color.RGBA) bool {
	if c.A <= 160 || isRed(c) {
		return false
	}
	return c.R < 90 && absInt(int(c.R)-int(c.G)) < 28 && absInt(int(c.G)-int(c.B)) < 28
}

func absInt(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
