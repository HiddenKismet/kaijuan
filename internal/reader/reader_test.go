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

func countBlue(img *image.RGBA) int {
	n := 0
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := img.RGBAAt(x, y)
			if c.B > 140 && c.R < 40 && c.G < 100 {
				n++
			}
		}
	}
	return n
}

func TestWelcomeFindSidebarTheme(t *testing.T) {
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	r := New(Options{Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !tt.HasText("打开一份 Markdown") || !tt.HasText("打开文件") {
		t.Fatalf("welcome missing: %q", tt.Texts())
	}
	if tt.HasText("语法示例") {
		t.Fatalf("welcome still a feature tour: %q", tt.Texts())
	}
	if strings.Contains(strings.Join(tt.Texts(), "\n"), "源文件") {
		t.Fatalf("welcome still talks about internals: %q", tt.Texts())
	}
	tt.Key(ui.Cmd, ui.KeyF)
	if !r.finding.Peek() {
		t.Fatal("find bar closed")
	}
	if !tt.HasText("关闭") && !tt.HasText("查找") {
		t.Fatalf("find bar missing: %q", tt.Texts())
	}
	tt.Type("打开")
	if r.query.Peek() != "打开" {
		t.Fatalf("query %q", r.query.Peek())
	}
	tt.Key(ui.Cmd|ui.Shift, ui.KeyL)
	if r.left.Peek() || r.right.Peek() {
		t.Fatal("panels still open")
	}
	if err := tt.Click("文件列表"); err != nil {
		t.Fatal(err)
	}
	if !r.left.Peek() {
		t.Fatal("file list not restored")
	}
	before := r.theme.Peek()
	tt.Key(ui.Cmd, ui.KeyT)
	if r.theme.Peek() == before {
		t.Fatal("theme unchanged")
	}
}

func TestOpenLocalAndHistory(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	b := filepath.Join(dir, "b.md")
	if err := os.WriteFile(a, []byte("# Alpha\n\n[next](b.md)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("# Beta\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: a, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 900, 640)
	t.Cleanup(tt.Close)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !tt.HasText("Alpha") {
		t.Fatalf("alpha missing: %q", tt.Texts())
	}
	clickLink(t, tt, "next")
	if !tt.HasText("Beta") {
		t.Fatalf("beta missing: %q", tt.Texts())
	}
	r.Back()
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !tt.HasText("Alpha") {
		t.Fatalf("back failed: %q", tt.Texts())
	}
}

func TestBackKeepsHistoryWhenTargetIsMissing(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	b := filepath.Join(dir, "b.md")
	if err := os.WriteFile(a, []byte("# Alpha\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("# Beta\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: a, Persist: false})
	t.Cleanup(r.Close)
	r.Open(b, false)
	if err := os.Remove(a); err != nil {
		t.Fatal(err)
	}
	r.Back()
	if !samePath(r.path.Peek(), b) {
		t.Fatalf("failed back changed the open file: %q", r.path.Peek())
	}
	if !samePath(r.history.Current(), b) || !r.history.CanBack() || r.history.CanForward() {
		t.Fatalf("history moved away from the open file: current=%q back=%v forward=%v", r.history.Current(), r.history.CanBack(), r.history.CanForward())
	}
	if err := os.WriteFile(a, []byte("# Alpha\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r.Back()
	if !samePath(r.path.Peek(), a) {
		t.Fatalf("back after restore failed: %q", r.path.Peek())
	}
	if err := os.Remove(b); err != nil {
		t.Fatal(err)
	}
	r.Forward()
	if !samePath(r.path.Peek(), a) || !samePath(r.history.Current(), a) || !r.history.CanForward() {
		t.Fatalf("failed forward moved off the open file: path=%q current=%q forward=%v", r.path.Peek(), r.history.Current(), r.history.CanForward())
	}
}

func TestDropAndUnreadable(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "drop.md")
	if err := os.WriteFile(p, []byte("# Dropped\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 800, 600)
	t.Cleanup(tt.Close)
	if !tt.DropFiles(ui.Point{X: 400, Y: 300}, p) {
		t.Fatal("drop rejected")
	}
	tt.Advance(50 * time.Millisecond)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !tt.HasText("Dropped") {
		t.Fatalf("drop not shown: %q", tt.Texts())
	}
	path := r.path.Peek()
	title := r.heads.Peek()
	r.Open(filepath.Join(dir, "missing.md"), false)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if r.errText.Peek() == "" {
		t.Fatal("missing error")
	}
	if r.path.Peek() != path {
		t.Fatalf("path changed to %q", r.path.Peek())
	}
	if !tt.HasText("Dropped") {
		t.Fatalf("failed open replaced document: %q", tt.Texts())
	}
	if len(r.heads.Peek()) != len(title) {
		t.Fatalf("outline changed: %+v", r.heads.Peek())
	}
}

func TestDropIgnoresNonMarkdown(t *testing.T) {
	dir := t.TempDir()
	open := filepath.Join(dir, "open.md")
	if err := os.WriteFile(open, []byte("# Opened\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	png := filepath.Join(dir, "pic.png")
	writePNG(t, png, 12, 8)
	txt := filepath.Join(dir, "note.txt")
	if err := os.WriteFile(txt, []byte("plain text\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	next := filepath.Join(dir, "next.MD")
	if err := os.WriteFile(next, []byte("# Next\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: open, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 800, 600)
	t.Cleanup(tt.Close)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !tt.HasText("Opened") {
		t.Fatalf("open missing: %q", tt.Texts())
	}
	before := r.path.Peek()
	src := r.source.Peek()
	tt.DropFiles(ui.Point{X: 400, Y: 300}, png)
	tt.Advance(50 * time.Millisecond)
	if r.path.Peek() != before || r.source.Peek() != src || !tt.HasText("Opened") {
		t.Fatalf("png drop replaced the document: path=%q source=%q texts=%q", r.path.Peek(), r.source.Peek(), tt.Texts())
	}
	tt.DropFiles(ui.Point{X: 400, Y: 300}, txt)
	tt.Advance(50 * time.Millisecond)
	if r.path.Peek() != before || r.source.Peek() != src || !tt.HasText("Opened") {
		t.Fatalf("txt drop replaced the document: path=%q source=%q", r.path.Peek(), r.source.Peek())
	}
	if !tt.DropFiles(ui.Point{X: 400, Y: 300}, png, next) {
		t.Fatal("markdown drop rejected")
	}
	tt.Advance(50 * time.Millisecond)
	if !tt.HasText("Next") || r.path.Peek() == before {
		t.Fatalf("markdown after png not opened: path=%q texts=%q", r.path.Peek(), tt.Texts())
	}
}

func TestOpenIgnoresNonMarkdown(t *testing.T) {
	dir := t.TempDir()
	open := filepath.Join(dir, "open.md")
	if err := os.WriteFile(open, []byte("# Opened\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	png := filepath.Join(dir, "pic.png")
	writePNG(t, png, 8, 8)
	txt := filepath.Join(dir, "note.txt")
	if err := os.WriteFile(txt, []byte("plain text\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: open, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 800, 600)
	t.Cleanup(tt.Close)
	before := r.path.Peek()
	src := r.source.Peek()
	r.Open(png, false)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if r.path.Peek() != before || r.source.Peek() != src || !tt.HasText("Opened") {
		t.Fatalf("png open replaced the document: path=%q source=%q texts=%q", r.path.Peek(), r.source.Peek(), tt.Texts())
	}
	if r.errText.Peek() == "" {
		t.Fatal("png open showed no error")
	}
	r.Open(txt, false)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if r.path.Peek() != before || r.source.Peek() != src || !tt.HasText("Opened") {
		t.Fatalf("txt open replaced the document: path=%q source=%q", r.path.Peek(), r.source.Peek())
	}
	startup := New(Options{Path: png, Persist: false})
	t.Cleanup(startup.Close)
	st := ui.NewTester(startup.View, 800, 600)
	t.Cleanup(st.Close)
	if startup.path.Peek() == png || strings.Contains(startup.source.Peek(), "PNG") {
		t.Fatalf("startup opened png: path=%q source=%q texts=%q", startup.path.Peek(), startup.source.Peek(), st.Texts())
	}
}

func TestReopenSameFileDifferentCaseKeepsHistory(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	b := filepath.Join(dir, "b.md")
	if err := os.WriteFile(a, []byte("# Alpha\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("# Beta\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: a, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 900, 640)
	t.Cleanup(tt.Close)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !tt.HasText("Alpha") {
		t.Fatalf("alpha missing: %q", tt.Texts())
	}
	alt := filepath.Join(dir, "A.md")
	r.Open(alt, false)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !tt.HasText("Alpha") {
		t.Fatalf("case reopen left the document: path=%q texts=%q", r.path.Peek(), tt.Texts())
	}
	if !samePath(r.path.Peek(), a) {
		t.Fatalf("case reopen changed the open file: %q", r.path.Peek())
	}
	if r.history.CanBack() {
		t.Fatalf("case reopen added a history entry: path=%q history=%q", r.path.Peek(), r.history.Current())
	}
	r.Open(b, false)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !tt.HasText("Beta") || !r.history.CanBack() {
		t.Fatalf("opening another file did not record history: path=%q back=%v", r.path.Peek(), r.history.CanBack())
	}
}

func TestBackRestoresScroll(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	b := filepath.Join(dir, "b.md")
	var body strings.Builder
	body.WriteString("# A\n\n")
	for i := 0; i < 40; i++ {
		body.WriteString("段落内容，用来撑开滚动。\n\n")
	}
	if err := os.WriteFile(a, []byte(body.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	var other strings.Builder
	other.WriteString("# B\n\n")
	for i := 0; i < 40; i++ {
		other.WriteString("另一页的段落，用来撑开滚动。\n\n")
	}
	if err := os.WriteFile(b, []byte(other.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: a, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 900, 640)
	t.Cleanup(tt.Close)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	r.scroll.ScrollTo(0, 400)
	tt.Frame()
	ya := r.scroll.Y()
	if ya < 100 {
		t.Fatalf("a did not scroll: %v", ya)
	}
	r.Open(b, false)
	tt.Frame()
	if r.scroll.Y() > 2 {
		t.Fatalf("new document kept scroll: %v", r.scroll.Y())
	}
	r.scroll.ScrollTo(0, 240)
	tt.Frame()
	yb := r.scroll.Y()
	if yb < 100 {
		t.Fatalf("b did not scroll: %v", yb)
	}
	r.Back()
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	tt.Frame()
	if !samePath(r.path.Peek(), a) {
		t.Fatalf("back path %q", r.path.Peek())
	}
	if r.scroll.Y() < ya-2 {
		t.Fatalf("back lost scroll %v -> %v", ya, r.scroll.Y())
	}
	r.Forward()
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	tt.Frame()
	if !samePath(r.path.Peek(), b) {
		t.Fatalf("forward path %q", r.path.Peek())
	}
	if r.scroll.Y() < yb-2 {
		t.Fatalf("forward lost scroll %v -> %v", yb, r.scroll.Y())
	}
}

func TestSettingsStayOutOfUserDir(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("MDREADER_CONFIG", dir)
	SaveSettings(Settings{Theme: "dark", Zoom: 1.2, Sidebar: false})
	got := LoadSettings()
	if got.Theme != "dark" || got.Zoom != 1.2 || got.Sidebar {
		t.Fatalf("%+v", got)
	}
}

func TestRawSourceStaysUnrewritten(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "h.md")
	src := "---\ntitle: a==b==c\n---\n\nTitle\n====\n\n$a == b$\n\nsee https://ex.com/a==b==c\n\n```\n<details>\n\nx\n\n</details>\n```\n\nsay ==hello== now and `==no==`.\n\n第一行<br>第二行\n\n| a | b |\n| --- | --- |\n| x<br>y | z |\n\nhello <a href=\"https://example.com\">link rest of paragraph\n"
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: p, Persist: false})
	t.Cleanup(r.Close)
	if r.source.Peek() != src {
		t.Fatalf("raw source %q", r.source.Peek())
	}
	tt := ui.NewTester(r.View, 1100, 900)
	t.Cleanup(tt.Close)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	joined := strings.Join(tt.Texts(), "\n")
	if !strings.Contains(joined, "hello") || !strings.Contains(joined, "rest of paragraph") {
		t.Fatalf("text missing: %q", tt.Texts())
	}
	if !strings.Contains(joined, "z") {
		t.Fatalf("table broken by br: %q", tt.Texts())
	}
}

func TestDetailsKeepsInnerBlocks(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "d.md")
	src := "<details open>\n<summary>更多</summary>\n\n- 一项\n\n```\ncode-inside\n```\n\n段落文字\n\n</details>\n"
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: p, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 900, 700)
	t.Cleanup(tt.Close)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !tt.HasText("更多") || !tt.HasText("一项") || !tt.HasText("code-inside") || !tt.HasText("段落文字") {
		t.Fatalf("details inner missing: %q", tt.Texts())
	}
}

func TestHTMLImagesAndLinks(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, filepath.Join(dir, "a.png"), 12, 8)
	md := filepath.Join(dir, "h.md")
	src := "# H\n\n<p align=\"center\"><img src=\"a.png\" alt=\"centered-html\"></p>\n\n<a href=\"https://example.com\"><img src=\"a.png\" alt=\"linked-html\"></a>\n\n<div align=\"center\"><img src=\"a.png\" alt=\"div-html\"></div>\n\n<img src=\"a.png\" alt=\"one\"> <img src=\"a.png\" alt=\"two\">\n\n[html-link](b.md)\n"
	if err := os.WriteFile(md, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "b.md"), []byte("# Other\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: md, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 900, 700)
	t.Cleanup(tt.Close)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	waitForImages(tt)
	if n := countBlue(tt.Image()); n < 20 {
		t.Fatalf("html images not painted, blue=%d texts=%q", n, tt.Texts())
	}
	joined := strings.Join(tt.Texts(), "\n")
	if strings.Contains(joined, "<a href") || strings.Contains(joined, "<img") {
		t.Fatalf("html tags still showing: %q", tt.Texts())
	}
	clickLink(t, tt, "html-link")
	if !tt.HasText("Other") {
		t.Fatalf("html/md link not followed: %q", tt.Texts())
	}
}

func TestClickCJKAnchor(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "a.md")
	var b strings.Builder
	b.WriteString("# Top\n\n[文本](#文本)\n\n")
	for i := 0; i < 40; i++ {
		b.WriteString("垫高段落。\n\n")
	}
	b.WriteString("# 文本\n\n到达。\n")
	if err := os.WriteFile(p, []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: p, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 900, 640)
	t.Cleanup(tt.Close)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	r.ToggleSidebar()
	tt.Frame()
	clickLink(t, tt, "文本")
	if r.scroll.Y() <= 0 {
		t.Fatalf("cjk anchor did not scroll: %v texts=%q", r.scroll.Y(), tt.Texts())
	}
}

func TestOpenDocAnchor(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	b := filepath.Join(dir, "b.md")
	if err := os.WriteFile(a, []byte("# Alpha\n\n[go](b.md#目标)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var body strings.Builder
	body.WriteString("# Beta\n\n")
	for i := 0; i < 40; i++ {
		body.WriteString("垫高。\n\n")
	}
	body.WriteString("# 目标\n\nhere\n")
	if err := os.WriteFile(b, []byte(body.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: a, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 900, 640)
	t.Cleanup(tt.Close)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	clickLink(t, tt, "go")
	tt.Advance(80 * time.Millisecond)
	if !tt.HasText("Beta") {
		t.Fatalf("b.md missing: %q", tt.Texts())
	}
	if r.scroll.Y() <= 0 {
		t.Fatalf("new view did not scroll to anchor: %v", r.scroll.Y())
	}
}

func TestKeyboardScrollAndFind(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "long.md")
	var b strings.Builder
	b.WriteString("# Top\n\n")
	for i := 0; i < 80; i++ {
		b.WriteString("段落内容，用来撑开滚动。\n\n")
	}
	b.WriteString("# Bottom\n\n结尾。\n")
	if err := os.WriteFile(p, []byte(b.String()), 0o644); err != nil {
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
	y0 := r.scroll.Y()
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if r.scroll.Y() <= y0 {
		t.Fatalf("keyboard scroll after open: %v -> %v", y0, r.scroll.Y())
	}
	r.OpenFind()
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	yFind := r.scroll.Y()
	tt.Type("段落")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if r.query.Peek() != "段落" {
		t.Fatalf("find lost keys: %q", r.query.Peek())
	}
	if r.found.Count() == 0 {
		t.Fatal("no find matches")
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if r.query.Peek() != "段落" {
		t.Fatalf("arrow typed into find: %q", r.query.Peek())
	}
	if err := tt.Click("关闭"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if r.finding.Peek() || r.query.Peek() != "" || r.found.Count() != 0 {
		t.Fatalf("find close finding=%v query=%q count=%d y=%v", r.finding.Peek(), r.query.Peek(), r.found.Count(), yFind)
	}
}

func TestFindLabelClampsAfterReload(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "find.md")
	if err := os.WriteFile(p, []byte("alpha alpha\n\nalpha\n\nalpha\n"), 0o644); err != nil {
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
	r.OpenFind()
	tt.Frame()
	tt.Type("alpha")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	tt.Advance(0)
	tt.Frame()
	if n := r.found.Count(); n != 4 {
		t.Fatalf("match count %d, want 4; texts=%q", n, tt.Texts())
	}
	r.match.Set(3)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !tt.HasExactText("4/4") {
		t.Fatalf("find label before reload: %q", tt.Texts())
	}
	if err := os.WriteFile(p, []byte("alpha\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r.checkDisk()
	for i := 0; i < 8; i++ {
		tt.Frame()
		tt.Advance(0)
	}
	if n := r.found.Count(); n != 1 {
		t.Fatalf("match count after reload %d, want 1; texts=%q", n, tt.Texts())
	}
	if !tt.HasExactText("1/1") {
		t.Fatalf("find label after count drop: %q", tt.Texts())
	}
}

func TestFindCountClearsWhenReloadRemovesMatches(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "find.md")
	if err := os.WriteFile(p, []byte("alpha alpha\n"), 0o644); err != nil {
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
	r.OpenFind()
	tt.Frame()
	tt.Type("alpha")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	tt.Advance(0)
	tt.Frame()
	if !tt.HasExactText("1/2") {
		t.Fatalf("find label before reload: %q", tt.Texts())
	}
	if err := os.WriteFile(p, []byte("none\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r.checkDisk()
	for i := 0; i < 8; i++ {
		tt.Frame()
		tt.Advance(0)
	}
	if !tt.HasExactText("none") {
		t.Fatalf("reloaded text missing: %q", tt.Texts())
	}
	if r.found.Count() != 0 || !tt.HasExactText("0/0") {
		t.Fatalf("find stayed on the old matches: count=%d texts=%q", r.found.Count(), tt.Texts())
	}
}

func TestFindCountClearsWhenOpeningAnotherFile(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	b := filepath.Join(dir, "b.md")
	if err := os.WriteFile(a, []byte("alpha alpha\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("none\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: a, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 900, 640)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	r.OpenFind()
	tt.Frame()
	tt.Type("alpha")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	tt.Advance(0)
	tt.Frame()
	if !tt.HasExactText("1/2") {
		t.Fatalf("find label before open: %q", tt.Texts())
	}
	r.Open(b, false)
	for i := 0; i < 8; i++ {
		tt.Frame()
		tt.Advance(0)
	}
	if !tt.HasExactText("none") {
		t.Fatalf("opened text missing: %q", tt.Texts())
	}
	if r.found.Count() != 0 || !tt.HasExactText("0/0") {
		t.Fatalf("find stayed on the previous file: count=%d texts=%q", r.found.Count(), tt.Texts())
	}
}

func TestFindCountClearsWhenReloadChangesLineHeight(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "find.md")
	if err := os.WriteFile(p, []byte("alpha alpha\n"), 0o644); err != nil {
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
	r.OpenFind()
	tt.Frame()
	tt.Type("alpha")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	tt.Advance(0)
	tt.Frame()
	if !tt.HasExactText("1/2") {
		t.Fatalf("find label before reload: %q", tt.Texts())
	}
	if err := os.WriteFile(p, []byte("汉字\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r.checkDisk()
	for i := 0; i < 8; i++ {
		tt.Frame()
		tt.Advance(0)
	}
	if !tt.HasExactText("汉字") {
		t.Fatalf("reloaded text missing: %q", tt.Texts())
	}
	if r.opts == nil || r.opts.Theme == nil || r.opts.Theme.LineHeight != 1.7 {
		t.Fatalf("cjk line height: %+v", r.opts)
	}
	if r.found.Count() != 0 || !tt.HasExactText("0/0") {
		t.Fatalf("find stayed on the old matches: count=%d texts=%q", r.found.Count(), tt.Texts())
	}
}

func TestOpenLoadsImageFromTheNewFolder(t *testing.T) {
	root := t.TempDir()
	aDir := filepath.Join(root, "a")
	bDir := filepath.Join(root, "b")
	if err := os.Mkdir(aDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(bDir, 0o755); err != nil {
		t.Fatal(err)
	}
	writePNG(t, filepath.Join(bDir, "pic.png"), 40, 20)
	a := filepath.Join(aDir, "a.md")
	b := filepath.Join(bDir, "b.md")
	if err := os.WriteFile(a, []byte("# A\n\nno image\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("# B\n\n![pic](pic.png)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: a, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 900, 700)
	t.Cleanup(tt.Close)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	r.Open(b, false)
	waitForImages(tt)
	if n := countBlue(tt.Image()); n < 20 {
		t.Fatalf("image from the new folder did not paint, blue=%d texts=%q", n, tt.Texts())
	}
}

func TestOpenShowsTheImageFromTheNewFolder(t *testing.T) {
	root := t.TempDir()
	aDir := filepath.Join(root, "a")
	bDir := filepath.Join(root, "b")
	if err := os.Mkdir(aDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(bDir, 0o755); err != nil {
		t.Fatal(err)
	}
	writePNGColor(t, filepath.Join(aDir, "pic.png"), color.RGBA{20, 80, 160, 255})
	writePNGColor(t, filepath.Join(bDir, "pic.png"), color.RGBA{200, 20, 20, 255})
	a := filepath.Join(aDir, "a.md")
	b := filepath.Join(bDir, "b.md")
	if err := os.WriteFile(a, []byte("# A\n\n![pic](pic.png)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("# B\n\n![pic](pic.png)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: a, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 900, 700)
	t.Cleanup(tt.Close)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	waitForImages(tt)
	if n := countBlue(tt.Image()); n < 20 {
		t.Fatalf("first folder image did not paint, blue=%d", n)
	}
	r.Open(b, false)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	waitForImages(tt)
	if !tt.HasText("B") {
		t.Fatalf("second document missing: %q", tt.Texts())
	}
	if n := countRed(tt.Image()); n < 20 {
		t.Fatalf("second folder image did not paint, red=%d blue=%d texts=%q", n, countBlue(tt.Image()), tt.Texts())
	}
}

func TestReloadShowsReplacedLocalImage(t *testing.T) {
	dir := t.TempDir()
	pic := filepath.Join(dir, "pic.png")
	writePNGColor(t, pic, color.RGBA{20, 80, 160, 255})
	p := filepath.Join(dir, "a.md")
	if err := os.WriteFile(p, []byte("# A\n\n![pic](pic.png)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: p, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 900, 700)
	t.Cleanup(tt.Close)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	waitForImages(tt)
	if n := countBlue(tt.Image()); n < 20 {
		t.Fatalf("first image did not paint, blue=%d", n)
	}
	writePNGColor(t, pic, color.RGBA{200, 20, 20, 255})
	if err := os.WriteFile(p, []byte("# A changed\n\n![pic](pic.png)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r.checkDisk()
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	waitForImages(tt)
	if !tt.HasText("A changed") {
		t.Fatalf("reload missed the new heading: %q", tt.Texts())
	}
	if n := countRed(tt.Image()); n < 20 {
		t.Fatalf("replaced image did not paint, red=%d blue=%d", n, countBlue(tt.Image()))
	}
}

func TestWatchShowsReplacedLocalImage(t *testing.T) {
	dir := t.TempDir()
	pic := filepath.Join(dir, "pic.png")
	writePNGColor(t, pic, color.RGBA{20, 80, 160, 255})
	p := filepath.Join(dir, "a.md")
	if err := os.WriteFile(p, []byte("# A\n\n![pic](pic.png)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: p, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 900, 700)
	t.Cleanup(tt.Close)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	waitForImages(tt)
	if n := countBlue(tt.Image()); n < 20 {
		t.Fatalf("first image did not paint, blue=%d", n)
	}
	writePNGColor(t, pic, color.RGBA{200, 20, 20, 255})
	r.checkDisk()
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	waitForImages(tt)
	if r.source.Peek() != "# A\n\n![pic](pic.png)\n" {
		t.Fatalf("markdown changed: %q", r.source.Peek())
	}
	if n := countRed(tt.Image()); n < 20 {
		t.Fatalf("replaced image did not paint, red=%d blue=%d", n, countBlue(tt.Image()))
	}
}

func TestWatchShowsReplacedHTMLImage(t *testing.T) {
	dir := t.TempDir()
	pic := filepath.Join(dir, "pic.png")
	writePNGColor(t, pic, color.RGBA{20, 80, 160, 255})
	p := filepath.Join(dir, "a.md")
	if err := os.WriteFile(p, []byte("# A\n\n<img src=\"pic.png\">\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: p, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 900, 700)
	t.Cleanup(tt.Close)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	waitForImages(tt)
	if n := countBlue(tt.Image()); n < 20 {
		t.Fatalf("first html image did not paint, blue=%d", n)
	}
	writePNGColor(t, pic, color.RGBA{200, 20, 20, 255})
	r.checkDisk()
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	waitForImages(tt)
	if n := countRed(tt.Image()); n < 20 {
		t.Fatalf("replaced html image did not paint, red=%d blue=%d", n, countBlue(tt.Image()))
	}
}

func TestWatchShowsReplacedLocalImageSameStamp(t *testing.T) {
	dir := t.TempDir()
	pic := filepath.Join(dir, "pic.png")
	writePNGColor(t, pic, color.RGBA{20, 80, 160, 255})
	info, err := os.Stat(pic)
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, "a.md")
	if err := os.WriteFile(p, []byte("# A\n\n![pic](pic.png)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: p, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 900, 700)
	t.Cleanup(tt.Close)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	waitForImages(tt)
	if n := countBlue(tt.Image()); n < 20 {
		t.Fatalf("first image did not paint, blue=%d", n)
	}
	writePNGColor(t, pic, color.RGBA{200, 20, 20, 255})
	if err := os.Chtimes(pic, info.ModTime(), info.ModTime()); err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(pic)
	if err != nil {
		t.Fatal(err)
	}
	if after.Size() != info.Size() || !after.ModTime().Equal(info.ModTime()) {
		t.Fatalf("image rewrite changed the stamp: size %d -> %d", info.Size(), after.Size())
	}
	r.checkDisk()
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	waitForImages(tt)
	if n := countRed(tt.Image()); n < 20 {
		t.Fatalf("same stamp image rewrite did not paint, red=%d blue=%d", n, countBlue(tt.Image()))
	}
}

func TestWatchReloadsSameSizeSameMtime(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "a.md")
	if err := os.WriteFile(p, []byte("# One\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: p, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 900, 640)
	t.Cleanup(tt.Close)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !tt.HasText("One") {
		t.Fatalf("first heading missing: %q", tt.Texts())
	}
	if err := os.WriteFile(p, []byte("# Two\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(p, info.ModTime(), info.ModTime()); err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	if after.Size() != info.Size() || !after.ModTime().Equal(info.ModTime()) {
		t.Fatalf("rewrite changed the stamp: size %d -> %d mtime %v -> %v", info.Size(), after.Size(), info.ModTime(), after.ModTime())
	}
	r.checkDisk()
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !tt.HasText("Two") || tt.HasText("One") {
		t.Fatalf("same stamp rewrite stayed on the old heading: source=%q texts=%q", r.source.Peek(), tt.Texts())
	}
}

func TestReloadAndThemeKeepScroll(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "long.md")
	var b strings.Builder
	b.WriteString("# Top\n\n")
	for i := 0; i < 60; i++ {
		b.WriteString("段落内容，用来撑开滚动。\n\n")
	}
	if err := os.WriteFile(p, []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: p, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 900, 640)
	t.Cleanup(tt.Close)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	tt.Scroll(ui.Point{X: 450, Y: 400}, 0, 400)
	tt.Frame()
	y := r.scroll.Y()
	if y <= 0 {
		t.Fatalf("did not scroll: %v", y)
	}
	if err := os.WriteFile(p, []byte(b.String()+"更多。\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r.Reload(true)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if r.scroll.Y() < y-2 {
		t.Fatalf("reload lost scroll %v -> %v", y, r.scroll.Y())
	}
	r.ToggleTheme()
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if r.scroll.Y() < y-2 {
		t.Fatalf("theme lost scroll %v -> %v", y, r.scroll.Y())
	}
}

func TestMissingLinkErrorSurvivesWatch(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "a.md")
	if err := os.WriteFile(p, []byte("[go missing](missing.md)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: p, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 1280, 800)
	t.Cleanup(tt.Close)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	clickLink(t, tt, "go missing")
	if !tt.HasText("无法读取文件") {
		t.Fatalf("missing link left no status: %q", tt.Texts())
	}
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !tt.HasText("无法读取文件") {
		t.Fatalf("watch cleared the missing-link status: %q", tt.Texts())
	}
	if r.path.Peek() != p && filepath.Clean(r.path.Peek()) != filepath.Clean(p) {
		t.Fatalf("missing link changed the open file to %q", r.path.Peek())
	}
}

func TestWatchReportsMissingOpenFile(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "a.md")
	if err := os.WriteFile(p, []byte("# Alpha watch\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: p, Persist: false})
	t.Cleanup(r.Close)
	if err := os.Remove(p); err != nil {
		t.Fatal(err)
	}
	r.checkDisk()
	if r.errText.Peek() == "" {
		t.Fatal("missing open file left the status empty")
	}
	if r.source.Peek() != "# Alpha watch\n" {
		t.Fatalf("missing file cleared the last content: %q", r.source.Peek())
	}
	if err := os.WriteFile(p, []byte("# Alpha watch\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r.checkDisk()
	if r.errText.Peek() != "" {
		t.Fatalf("restored file kept the error: %q", r.errText.Peek())
	}
}

func TestZoomOnceAndHelpEsc(t *testing.T) {
	r := New(Options{Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 900, 640)
	t.Cleanup(tt.Close)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyEqual)
	if r.zoom.Peek() < 1.09 || r.zoom.Peek() > 1.11 {
		t.Fatalf("zoom in %v", r.zoom.Peek())
	}
	tt.Key(ui.Cmd, ui.KeyMinus)
	if r.zoom.Peek() < 0.99 || r.zoom.Peek() > 1.01 {
		t.Fatalf("zoom out %v", r.zoom.Peek())
	}
	tt.Key(0, ui.KeyF1)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !r.help.Peek() || !tt.HasText("快捷键") {
		t.Fatalf("help missing: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if r.help.Peek() {
		t.Fatal("esc did not close help")
	}
}

func TestFilesPaneHintAndTree(t *testing.T) {
	r := New(Options{Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 900, 640)
	t.Cleanup(tt.Close)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	tt.Frame()
	if !tt.HasText("打开文件或文件夹后，这里列出目录。") {
		t.Fatalf("welcome files hint missing: %q", tt.Texts())
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "alpha.md"), []byte("# Alpha tree\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "beta.md"), []byte("# Beta tree\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(dir, "notes")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sub, "nested.md"), []byte("# Nested\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r.Open(filepath.Join(dir, "alpha.md"), false)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	tt.Frame()
	if !tt.HasText("notes") || !tt.HasText("alpha.md") || !tt.HasText("beta.md") {
		t.Fatalf("folder tree missing siblings: %q", tt.Texts())
	}
	if tt.HasExactText("nested.md") {
		t.Fatalf("collapsed folder showed nested file: %q", tt.Texts())
	}
	if err := tt.Click("notes"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !tt.HasExactText("nested.md") || !tt.HasText("alpha.md") || !tt.HasText("beta.md") {
		t.Fatalf("expand hid siblings or nested file: %q", tt.Texts())
	}
	if err := tt.Click("notes"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if tt.HasExactText("nested.md") {
		t.Fatalf("collapse kept nested file: %q", tt.Texts())
	}
	if !tt.HasText("alpha.md") || !tt.HasText("beta.md") {
		t.Fatalf("collapse lost siblings: %q", tt.Texts())
	}
}

func TestWatchAddsNewMarkdownToSidebar(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "a.md")
	if err := os.WriteFile(p, []byte("# A\n"), 0o644); err != nil {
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
	if !tt.HasExactText("a.md") {
		t.Fatalf("sidebar missing a.md: %q", tt.Texts())
	}
	if err := os.WriteFile(filepath.Join(dir, "b.md"), []byte("# B\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	tt.Advance(800 * time.Millisecond)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !tt.HasExactText("b.md") {
		t.Fatalf("sidebar missed the new file: %q", tt.Texts())
	}
	if err := os.Remove(filepath.Join(dir, "b.md")); err != nil {
		t.Fatal(err)
	}
	tt.Advance(800 * time.Millisecond)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if tt.HasExactText("b.md") {
		t.Fatalf("sidebar kept the deleted file: %q", tt.Texts())
	}
}

func TestWatchAddsNewMarkdownWhileFolderWelcome(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "readme.md"), []byte("# Readme\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Persist: false})
	t.Cleanup(r.Close)
	r.OpenFolder(dir)
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if err := os.WriteFile(filepath.Join(dir, "later.md"), []byte("# Later\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	tt.Advance(800 * time.Millisecond)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !tt.HasExactText("later.md") {
		t.Fatalf("welcome sidebar missed the new file: %q", tt.Texts())
	}
}

func TestWatchDropsMissingRecentFile(t *testing.T) {
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	dir := t.TempDir()
	p := filepath.Join(dir, "gone.md")
	if err := os.WriteFile(p, []byte("# Gone\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: p, Persist: true})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	r.showWelcome()
	tt.Frame()
	if !tt.HasExactText("gone.md") {
		t.Fatalf("recent list missing gone.md: %q", tt.Texts())
	}
	if err := os.Remove(p); err != nil {
		t.Fatal(err)
	}
	tt.Advance(800 * time.Millisecond)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if tt.HasExactText("gone.md") {
		t.Fatalf("recent list kept the deleted file: %q", tt.Texts())
	}
}

func TestOpenFolderKeepsWelcome(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "readme.md"), []byte("# Readme\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "notes"), 0o755); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Persist: false})
	t.Cleanup(r.Close)
	r.OpenFolder(dir)
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if r.path.Peek() != "" {
		t.Fatalf("folder open loaded a document: %q", r.path.Peek())
	}
	if !tt.HasText("打开一份 Markdown") {
		t.Fatalf("welcome copy missing: %q", tt.Texts())
	}
	if !tt.HasText("readme.md") || !tt.HasText("notes") {
		t.Fatalf("folder contents missing: %q", tt.Texts())
	}
}

func TestOpenDirectoryPath(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "readme.md"), []byte("# Readme\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "notes"), 0o755); err != nil {
		t.Fatal(err)
	}
	cli := New(Options{Path: dir, Persist: false})
	t.Cleanup(cli.Close)
	if cli.path.Peek() != "" {
		t.Fatalf("cli directory opened a file: %q", cli.path.Peek())
	}
	tt := ui.NewTester(cli.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	cli.ShowRead()
	tt.Frame()
	if !tt.HasText("打开一份 Markdown") || !tt.HasText("readme.md") || !tt.HasText("notes") {
		t.Fatalf("cli directory: %q", tt.Texts())
	}

	r := New(Options{Persist: false})
	t.Cleanup(r.Close)
	r.Open(dir, false)
	tt2 := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt2.Close)
	tt2.SetLocale("zh-Hans")
	tt2.Frame()
	if r.path.Peek() != "" {
		t.Fatalf("Open directory loaded a file: %q", r.path.Peek())
	}
	if !tt2.HasText("readme.md") || !tt2.HasText("notes") {
		t.Fatalf("Open directory: %q", tt2.Texts())
	}
}

func TestOpenNestedFileExpandsAncestors(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "alpha.md"), []byte("# Alpha\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(dir, "notes")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	nested := filepath.Join(sub, "nested.md")
	if err := os.WriteFile(nested, []byte("# Nested file\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Persist: false})
	t.Cleanup(r.Close)
	r.OpenFolder(dir)
	r.Open(nested, false)
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !tt.HasText("Nested file") {
		t.Fatalf("nested document missing: %q", tt.Texts())
	}
	if !tt.HasExactText("nested.md") || !tt.HasText("alpha.md") || !tt.HasText("notes") {
		t.Fatalf("ancestors stayed collapsed: %q", tt.Texts())
	}
}

func TestReloadKeepsExpandedFolders(t *testing.T) {
	dir := t.TempDir()
	cur := filepath.Join(dir, "alpha.md")
	if err := os.WriteFile(cur, []byte("# Alpha\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(dir, "notes")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sub, "nested.md"), []byte("# Nested\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: cur, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if err := tt.Click("notes"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !tt.HasExactText("nested.md") {
		t.Fatalf("expand failed: %q", tt.Texts())
	}
	if err := os.WriteFile(filepath.Join(sub, "later.md"), []byte("# Later\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r.Reload(true)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !tt.HasExactText("nested.md") || !tt.HasExactText("later.md") {
		t.Fatalf("reload collapsed the folder: %q", tt.Texts())
	}
}

func TestDropFolderOpensTree(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "readme.md"), []byte("# Readme\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 800, 600)
	t.Cleanup(tt.Close)
	if !tt.DropFiles(ui.Point{X: 400, Y: 300}, dir) {
		t.Fatal("folder drop rejected")
	}
	tt.Advance(50 * time.Millisecond)
	if r.path.Peek() != "" {
		t.Fatalf("drop opened a file: %q", r.path.Peek())
	}
	if !tt.HasText("readme.md") || !tt.HasText("打开一份 Markdown") {
		t.Fatalf("folder drop: %q", tt.Texts())
	}
}

func TestOutlineTracksSection(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "long.md")
	var b strings.Builder
	b.WriteString("# Top\n\n")
	for i := 0; i < 40; i++ {
		b.WriteString("段落内容，用来撑开滚动。\n\n")
	}
	b.WriteString("# Bottom\n\n结尾。\n")
	if err := os.WriteFile(p, []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: p, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 900, 640)
	t.Cleanup(tt.Close)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if r.section.Peek() != "top" && r.section.Peek() != "" {
		t.Logf("initial section %q", r.section.Peek())
	}
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if r.scroll.Y() <= 0 {
		t.Fatalf("end did not scroll: %v", r.scroll.Y())
	}
	if r.section.Peek() != "bottom" {
		t.Fatalf("section %q want bottom; heads=%+v", r.section.Peek(), r.heads.Peek())
	}
}

func clickLink(t *testing.T, tt *ui.Tester, s string) {
	t.Helper()
	r, ok := tt.Find(s)
	if !ok {
		t.Fatalf("no %q in %q", s, tt.Texts())
	}
	tt.ClickAt(ui.Point{X: r.X + 8, Y: r.Y + r.H/2})
	tt.Frame()
}

func waitForImages(tt *ui.Tester) {
	for i := 0; i < 25; i++ {
		time.Sleep(20 * time.Millisecond)
		tt.Frame()
	}
}

func countRed(img *image.RGBA) int {
	n := 0
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := img.RGBAAt(x, y)
			if c.R > 140 && c.G < 40 && c.B < 40 {
				n++
			}
		}
	}
	return n
}

func writePNGColor(t *testing.T, path string, c color.RGBA) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 40, 20))
	for y := 0; y < 20; y++ {
		for x := 0; x < 40; x++ {
			img.Set(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

func writePNG(t *testing.T, path string, w, h int) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{20, 80, 160, 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestFailedFollowClearsAnchor(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	if err := os.WriteFile(a, []byte("# Alpha\n\n[gone](missing.md#目标)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: a, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 900, 640)
	t.Cleanup(tt.Close)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	clickLink(t, tt, "gone")
	if r.anchor.Peek() != "" {
		t.Fatalf("anchor left set: %q", r.anchor.Peek())
	}
	if r.path.Peek() != a && filepath.Clean(r.path.Peek()) != filepath.Clean(a) {
		t.Fatalf("path changed to %q", r.path.Peek())
	}
}

func TestHTMLKeepsMarkup(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "h.md")
	src := "<p><b>粗体字</b> 与 <i>斜体字</i> 和 <kbd>Ctrl</kbd></p>\n\n<h1>HTML标题</h1>\n\n<table><tr><th>列</th></tr><tr><td>单元格</td></tr></table>\n"
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: p, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 900, 700)
	t.Cleanup(tt.Close)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	for _, want := range []string{"粗体字", "斜体字", "Ctrl", "HTML标题", "单元格"} {
		if !tt.HasText(want) {
			t.Fatalf("missing %q in %q", want, tt.Texts())
		}
	}
}

func TestMegabyteDetails(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "big.md")
	var b strings.Builder
	b.Grow(1 << 20)
	for b.Len() < 1<<20 {
		b.WriteString("<details open>\n<summary>节</summary>\n\n见 [链接](https://example.com) 与 ==标记==。\n\n</details>\n\n")
	}
	if err := os.WriteFile(p, []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	r := New(Options{Path: p, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	elapsed := time.Since(start)
	t.Logf("1 MB details document opened in %s", elapsed)
	if elapsed > 8*time.Second {
		t.Fatalf("1 MB document took %s", elapsed)
	}
	if !tt.HasText("节") {
		t.Fatalf("details missing: %q", tt.Texts())
	}
}

func TestAlertsAndNestedQuote(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "alerts.md")
	src := "> outer\n>\n> > inner quote\n\n> [!NOTE]\n> note body\n\n> [!TIP]\n> tip body\n\n> [!IMPORTANT]\n> important body\n\n> [!WARNING]\n> warning body\n\n> [!CAUTION]\n> caution body\n"
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: p, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 1100, 900)
	t.Cleanup(tt.Close)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	for _, want := range []string{"outer", "inner quote", "Note", "note body", "Tip", "tip body", "Important", "important body", "Warning", "warning body", "Caution", "caution body"} {
		if !tt.HasText(want) {
			t.Fatalf("missing %q in %q", want, tt.Texts())
		}
	}
	joined := strings.Join(tt.Texts(), "\n")
	if strings.Contains(joined, "[!NOTE]") || strings.Contains(joined, "[!TIP]") {
		t.Fatalf("alert marker still showing: %q", tt.Texts())
	}
}
