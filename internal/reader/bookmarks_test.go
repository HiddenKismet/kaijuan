package reader

import (
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestLocateQuoteUsesContextAndGoesStale(t *testing.T) {
	hay := "前言段落。\n重复句子在这里。\n中间。\n重复句子在这里。\n结尾。"
	start, end, ok := locateQuote(hay, "重复句子在这里。", "中间。\n", "\n结尾。")
	if !ok {
		t.Fatal("second copy did not match")
	}
	if got := string([]rune(hay)[start:end]); got != "重复句子在这里。" {
		t.Fatalf("matched %q", got)
	}
	if start < utf8Count("前言段落。\n重复句子在这里。\n中间。\n") {
		t.Fatalf("matched the first copy at %d", start)
	}
	if _, _, ok := locateQuote("已经改写。", "重复句子在这里。", "", ""); ok {
		t.Fatal("missing quote still matched")
	}
}

func TestBookmarkShortcutListsJumpsAndRemoves(t *testing.T) {
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	dir := t.TempDir()
	p := filepath.Join(dir, "note.md")
	src := "# Title\n\n第一段用来加书签。\n\n第二段保持不动。\n"
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: p, Persist: true})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Key(ui.Cmd|ui.Shift, ui.KeyD)
	tt.Frame()
	if err := tt.Click("书签"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	marks := r.currentMarks()
	if len(marks) != 1 || marks[0].Kind != markBookmark || marks[0].Quote != "第一段用来加书签。" {
		t.Fatalf("paragraph bookmark missing: %+v texts=%q", marks, tt.Texts())
	}
	if !tt.HasText("第一段用来加书签。") {
		t.Fatalf("bookmark missing from sidebar: %q", tt.Texts())
	}
	if strings.Contains(readFile(t, p), "bookmark") {
		t.Fatal("bookmark was written into the markdown file")
	}
	raw := readFile(t, filepath.Join(os.Getenv("MDREADER_CONFIG"), "bookmarks.json"))
	if !strings.Contains(raw, "第一段用来加书签。") {
		t.Fatalf("bookmarks.json missing the quote: %s", raw)
	}
	if err := tt.Click("移除 第一段用来加书签。"); err != nil {
		t.Fatalf("remove control missing: %v texts=%q", err, tt.Texts())
	}
	tt.Frame()
	if len(r.currentMarks()) != 0 {
		t.Fatalf("bookmark stayed after remove: %+v texts=%q", r.currentMarks(), tt.Texts())
	}
}

func TestHighlightFromMenuAndFindStillCounts(t *testing.T) {
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	dir := t.TempDir()
	p := filepath.Join(dir, "note.md")
	src := "开头一句。\n\n把这段文字划出来。\n\n结尾一句。\n"
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: p, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	box, ok := tt.Find("把这段文字划出来。")
	if !ok {
		t.Fatalf("paragraph missing: %q", tt.Texts())
	}
	tt.Drag(ui.Point{X: box.X + 2, Y: box.Y + box.H/2}, ui.Point{X: box.X + box.W - 2, Y: box.Y + box.H/2})
	tt.Frame()
	if err := tt.RightClick("把这段文字划出来。"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.ChooseMenuItem("划线"); err != nil {
		t.Fatalf("划线 missing from menu %v: %v", tt.Menu(), err)
	}
	tt.Frame()
	marks := r.currentMarks()
	if len(marks) != 1 || marks[0].Kind != markLine || marks[0].Quote != "把这段文字划出来。" {
		t.Fatalf("highlight missing: %+v", marks)
	}
	if err := tt.Click("书签"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("划线") || !tt.HasText("把这段文字划出来。") {
		t.Fatalf("highlight missing: marks=%+v texts=%q", r.currentMarks(), tt.Texts())
	}
	r.OpenFind()
	tt.Frame()
	tt.Type("一句")
	tt.Frame()
	tt.Advance(0)
	tt.Frame()
	if n := r.found.Count(); n != 2 {
		t.Fatalf("find count %d, want 2", n)
	}
}

func TestHighlightPaintsOnlyTheMarkedCopy(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "note.md")
	src := "重复句子在这里。\n\n中间隔开。\n\n重复句子在这里。\n"
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: p, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 900, 640)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	first, ok := tt.Find("重复句子在这里。")
	if !ok {
		t.Fatalf("first copy missing: %q", tt.Texts())
	}
	mid, ok := tt.Find("中间隔开。")
	if !ok {
		t.Fatalf("middle missing: %q", tt.Texts())
	}
	second := ui.Rect{X: first.X, Y: mid.Y + mid.H + 4, W: first.W, H: first.H + 8}
	tt.Drag(ui.Point{X: second.X + 2, Y: second.Y + second.H/2}, ui.Point{X: second.X + second.W - 2, Y: second.Y + second.H/2})
	tt.Frame()
	tt.RightClickAt(ui.Point{X: second.X + 8, Y: second.Y + second.H/2})
	if err := tt.ChooseMenuItem("划线"); err != nil {
		t.Fatalf("划线: %v menu=%v", err, tt.Menu())
	}
	tt.Frame()
	if len(r.currentMarks()) != 1 {
		t.Fatalf("highlight missing: %+v", r.currentMarks())
	}
	shot := tt.Image()
	firstGreen := highlightPixels(shot, first)
	secondGreen := highlightPixels(shot, second)
	if secondGreen < 8 {
		t.Fatalf("marked copy was not painted: first=%d second=%d", firstGreen, secondGreen)
	}
	if firstGreen >= 8 {
		t.Fatalf("unmarked copy was painted too: first=%d second=%d", firstGreen, secondGreen)
	}
}

func highlightPixels(img *image.RGBA, box ui.Rect) int {
	n := 0
	minX, minY := int(box.X), int(box.Y)
	maxX, maxY := int(box.X+box.W), int(box.Y+box.H)
	b := img.Bounds()
	if minX < b.Min.X {
		minX = b.Min.X
	}
	if minY < b.Min.Y {
		minY = b.Min.Y
	}
	if maxX > b.Max.X {
		maxX = b.Max.X
	}
	if maxY > b.Max.Y {
		maxY = b.Max.Y
	}
	for y := minY; y < maxY; y++ {
		for x := minX; x < maxX; x++ {
			c := img.RGBAAt(x, y)
			if c.G > 140 && c.G > c.R+20 && c.G > c.B {
				n++
			}
		}
	}
	return n
}

func TestBookmarkRematchAndStaleAfterEdit(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "note.md")
	if err := os.WriteFile(p, []byte("alpha keep\n\nbravo target paragraph\n\ncharlie keep\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: p, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.appendMark(Mark{Path: p, Kind: markBookmark, Quote: "bravo target paragraph", Prefix: "alpha keep\n", Suffix: "\ncharlie keep"})
	tt.Frame()
	if err := tt.Click("书签"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if r.markStale(r.currentMarks()[0].ID) {
		t.Fatal("fresh bookmark marked stale")
	}
	if err := os.WriteFile(p, []byte("intro added\n\nalpha keep\n\nbravo target paragraph\n\ncharlie keep\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r.Reload(true)
	tt.Frame()
	if r.markStale(r.currentMarks()[0].ID) {
		t.Fatal("bookmark went stale after text was inserted above it")
	}
	if err := os.WriteFile(p, []byte("alpha keep\n\ncompletely different\n\ncharlie keep\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r.Reload(true)
	tt.Frame()
	if !r.markStale(r.currentMarks()[0].ID) {
		t.Fatal("edited quote did not become stale")
	}
	if !tt.HasText("失效") {
		t.Fatalf("stale label missing: %q", tt.Texts())
	}
}

func TestRenameKeepsBookmarks(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	b := filepath.Join(dir, "b.md")
	if err := os.WriteFile(a, []byte("rename me paragraph\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: a, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.appendMark(Mark{Path: a, Kind: markBookmark, Quote: "rename me paragraph"})
	if err := os.Rename(a, b); err != nil {
		t.Fatal(err)
	}
	r.checkDisk()
	tt.Frame()
	if !samePath(r.path.Peek(), b) {
		t.Fatalf("path stayed %q", r.path.Peek())
	}
	marks := r.currentMarks()
	if len(marks) != 1 || !samePath(marks[0].Path, b) {
		t.Fatalf("marks after rename: %+v", marks)
	}
	if r.markStale(marks[0].ID) {
		t.Fatal("renamed bookmark went stale")
	}
}

func TestBookmarkClickJumps(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "long.md")
	var b strings.Builder
	b.WriteString("# Top\n\n")
	for i := 0; i < 40; i++ {
		b.WriteString("padding paragraph to push the target down.\n\n")
	}
	b.WriteString("unique jump target paragraph\n")
	if err := os.WriteFile(p, []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: p, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.appendMark(Mark{Path: p, Kind: markBookmark, Quote: "unique jump target paragraph"})
	if err := tt.Click("书签"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	y0 := r.scroll.Y()
	if err := tt.Click("书签 unique jump target paragraph"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Advance(0)
	tt.Frame()
	if r.scroll.Y() <= y0 {
		t.Fatalf("jump did not scroll: %v -> %v", y0, r.scroll.Y())
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func utf8Count(s string) int { return len([]rune(s)) }
