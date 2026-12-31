package reader

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	_ "github.com/egoist/mygo/locales/zh-Hans"
	"github.com/egoist/mygo/ui"
)

func TestQuickOpenFindsFileByPinyinAndOpensIt(t *testing.T) {
	dir := t.TempDir()
	other := filepath.Join(dir, "notes.md")
	target := filepath.Join(dir, "开卷.md")
	if err := os.WriteFile(other, []byte("# Notes\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte("# 开卷正文\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: other, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyP)
	tt.Frame()
	if r.search.mode.Peek() != searchQuick {
		t.Fatal("quick open stayed closed")
	}
	if !tt.HasText("快速打开") && !tt.HasText("搜索文件") {
		t.Fatalf("quick overlay missing: %q", tt.Texts())
	}
	tt.Type("kj")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !tt.HasText("开卷.md") {
		t.Fatalf("pinyin match missing: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if r.search.mode.Peek() != searchOff {
		t.Fatal("quick open stayed open")
	}
	if !samePath(r.path.Peek(), target) {
		t.Fatalf("opened %q", r.path.Peek())
	}
	if !tt.HasText("开卷正文") {
		t.Fatalf("opened text missing: %q", tt.Texts())
	}
}

func TestQuickOpenEmptyListsRecentFirst(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "alpha.md")
	b := filepath.Join(dir, "beta.md")
	if err := os.WriteFile(a, []byte("# Alpha\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("# Beta\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: a, Persist: false})
	t.Cleanup(r.Close)
	r.recent.Set([]string{b, a})
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	r.OpenQuick()
	tt.Frame()
	items := r.search.items.Peek()
	if len(items) < 2 {
		t.Fatalf("items %#v", items)
	}
	if items[0].Title != "beta.md" {
		t.Fatalf("recent first: %#v", items)
	}
}

func TestQuickOpenJumpsToHeading(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "doc.md")
	src := "# Top\n\nintro\n\n## Later heading\n\n" + searchRepeatPara(40)
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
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
	tt.Advance(50 * time.Millisecond)
	tt.Frame()
	r.OpenQuick()
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	tt.Type("# later")
	tt.Frame()
	if !tt.HasText("Later heading") {
		t.Fatalf("heading missing: %q items=%#v heads=%#v", tt.Texts(), r.search.items.Peek(), r.heads.Peek())
	}
	y0 := r.scroll.Y()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	tt.Frame()
	if r.scroll.Y() <= y0 {
		t.Fatalf("heading jump did not scroll: %v -> %v", y0, r.scroll.Y())
	}
}

func TestFolderSearchGroupsHitsAndLandsOnMatch(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	b := filepath.Join(dir, "b.md")
	if err := os.WriteFile(a, []byte("alpha here\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	body := "padding\n\nkeep alpha later\n"
	if err := os.WriteFile(b, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: a, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	tt.Key(ui.Cmd|ui.Shift, ui.KeyF)
	tt.Frame()
	if r.search.mode.Peek() != searchFolder {
		t.Fatal("folder search stayed closed")
	}
	if !tt.HasText("在文件夹中查找") {
		t.Fatalf("sidebar search missing: %q", tt.Texts())
	}
	tt.Type("alpha")
	waitSearch(t, tt, r)
	if !tt.HasText("a.md") || !tt.HasText("b.md") {
		t.Fatalf("grouped files missing: %q status=%q groups=%#v", tt.Texts(), r.search.status.Peek(), r.search.groups.Peek())
	}
	var hit string
	for _, g := range r.search.groups.Peek() {
		if samePath(g.Path, b) && len(g.Hits) > 0 {
			hit = g.Hits[0].Preview
		}
	}
	if hit == "" {
		t.Fatal("no hit in b.md")
	}
	if err := tt.Click(hit); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 10; i++ {
		tt.Frame()
		r.ShowRead()
		tt.Frame()
		tt.Advance(0)
	}
	if !samePath(r.path.Peek(), b) {
		t.Fatalf("opened %q", r.path.Peek())
	}
	if !r.finding.Peek() || r.query.Peek() != "alpha" {
		t.Fatalf("find not used: finding=%v query=%q", r.finding.Peek(), r.query.Peek())
	}
	if r.found.Count() == 0 {
		t.Fatal("find did not land on a match")
	}
}

func TestFolderSearchKeepsFileTreeWidth(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "notes.md")
	if err := os.WriteFile(p, []byte("# Notes\n\nbody\n"), 0o644); err != nil {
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
	before, ok := tt.Find("Notes")
	if !ok {
		t.Fatalf("heading missing: %q", tt.Texts())
	}
	r.OpenFolderSearch()
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	after, ok := tt.Find("Notes")
	if !ok {
		t.Fatalf("heading missing after search: %q", tt.Texts())
	}
	if after.X != before.X {
		t.Fatalf("folder search moved the document: x %.1f -> %.1f", before.X, after.X)
	}
}

func TestFolderSearchSkipsCommentsAndLandsOnListedHit(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "a.md")
	src := "<!-- needle -->\n\nfirst needle here\n\n<!-- needle -->\n\nsecond needle here\n"
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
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
	r.OpenFolderSearch()
	tt.Frame()
	tt.Type("needle")
	waitSearch(t, tt, r)
	groups := r.search.groups.Peek()
	if len(groups) != 1 || len(groups[0].Hits) != 2 {
		t.Fatalf("comment hits listed: %#v status=%q", groups, r.search.status.Peek())
	}
	if err := tt.Click("first needle here"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 10; i++ {
		tt.Frame()
		r.ShowRead()
		tt.Frame()
		tt.Advance(0)
	}
	if r.found.Count() != 2 {
		t.Fatalf("find count %d, want 2 visible matches", r.found.Count())
	}
	if r.match.Peek() != 0 {
		t.Fatalf("click landed on match %d, want the listed first visible hit", r.match.Peek())
	}
}

func TestFolderSearchLandsPastHiddenMarkup(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "a.md")
	src := "see [label](https://example.com/needle)\n\nfirst needle here\n\nsecond needle here\n"
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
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
	if !tt.HasText("see label") && !tt.HasText("label") {
		t.Fatalf("link text missing: %q", tt.Texts())
	}
	if tt.HasText("https://example.com/needle") {
		t.Fatalf("link URL stayed visible: %q", tt.Texts())
	}
	r.OpenFolderSearch()
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	tt.Type("needle")
	waitSearch(t, tt, r)
	groups := r.search.groups.Peek()
	if len(groups) != 1 || len(groups[0].Hits) != 2 {
		t.Fatalf("hidden URL listed: %#v status=%q", groups, r.search.status.Peek())
	}
	if err := tt.Click("first needle here"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 10; i++ {
		tt.Frame()
		r.ShowRead()
		tt.Frame()
		tt.Advance(0)
	}
	if r.found.Count() != 2 {
		t.Fatalf("find count %d, want 2 visible matches", r.found.Count())
	}
	if r.match.Peek() != 0 {
		t.Fatalf("click landed on match %d, want the listed first visible hit", r.match.Peek())
	}
}

func TestFolderSearchLandsPastHiddenImageTarget(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "a.md")
	src := "![pic](needle.png)\n\nfirst needle here\n\nsecond needle here\n"
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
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
	r.OpenFolderSearch()
	tt.Frame()
	tt.Type("needle")
	waitSearch(t, tt, r)
	groups := r.search.groups.Peek()
	if len(groups) != 1 || len(groups[0].Hits) != 2 {
		t.Fatalf("hidden image target listed: %#v status=%q", groups, r.search.status.Peek())
	}
	if err := tt.Click("first needle here"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 10; i++ {
		tt.Frame()
		r.ShowRead()
		tt.Frame()
		tt.Advance(0)
	}
	if r.found.Count() != 2 {
		t.Fatalf("find count %d, want 2 visible matches", r.found.Count())
	}
	if r.match.Peek() != 0 {
		t.Fatalf("click landed on match %d, want the listed first visible hit", r.match.Peek())
	}
}

func TestFolderSearchFindsIndentedCodeComment(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "a.md")
	src := "para\n\n    <!-- hidden-code-token -->\n"
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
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
	if !tt.HasText("<!-- hidden-code-token -->") && !tt.HasText("hidden-code-token") {
		t.Fatalf("indented code stayed hidden: %q", tt.Texts())
	}
	r.OpenFolderSearch()
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	tt.Type("hidden-code-token")
	waitSearch(t, tt, r)
	if r.search.status.Peek() == "没有找到" {
		t.Fatalf("indented code was not searched: %q groups=%#v", tt.Texts(), r.search.groups.Peek())
	}
	groups := r.search.groups.Peek()
	if len(groups) != 1 || len(groups[0].Hits) != 1 {
		t.Fatalf("indented code hits %#v status=%q", groups, r.search.status.Peek())
	}
}

func TestFolderSearchCancelsStaleQuery(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "a.md")
	if err := os.WriteFile(p, []byte("alpha beta\n"), 0o644); err != nil {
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
	r.OpenFolderSearch()
	tt.Frame()
	r.search.folderQ.Set("alpha")
	r.startFolderSearch()
	r.search.folderQ.Set("beta")
	r.startFolderSearch()
	waitSearch(t, tt, r)
	if r.search.folderQ.Peek() != "beta" {
		t.Fatalf("query %q", r.search.folderQ.Peek())
	}
	for _, g := range r.search.groups.Peek() {
		for _, h := range g.Hits {
			if h.Preview == "alpha beta" && r.search.status.Peek() == "没有找到" {
				t.Fatal("stale alpha results replaced beta")
			}
		}
	}
	if tt.HasText("没有找到") {
		t.Fatalf("beta should hit: %q", tt.Texts())
	}
}

func TestSearchScreenshots(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "开卷.md")
	b := filepath.Join(dir, "notes.md")
	if err := os.WriteFile(a, []byte("# 开卷\n\n文件夹搜索会找到这里的关键字。\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("# Notes\n\n关键字也在第二份笔记。\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: b, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 1280, 840)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	r.OpenQuick()
	tt.Frame()
	tt.Type("kj")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	tt.Advance(250 * time.Millisecond)
	tt.Frame()
	writeShot(t, tt, "quick-open.png")
	r.closeQuick()
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	r.OpenFolderSearch()
	tt.Frame()
	tt.Type("关键字")
	waitSearch(t, tt, r)
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	writeShot(t, tt, "folder-search.png")
}

func waitSearch(t *testing.T, tt *ui.Tester, r *Reader) {
	t.Helper()
	for i := 0; i < 40; i++ {
		tt.Frame()
		r.ShowRead()
		tt.Frame()
		tt.Advance(20 * time.Millisecond)
		if !r.search.busy.Peek() && r.search.status.Peek() != "正在搜索…" {
			return
		}
	}
	t.Fatalf("search still busy: %q", r.search.status.Peek())
}

func writeShot(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	dir := t.TempDir()
	f, err := os.Create(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, tt.Image()); err != nil {
		t.Fatal(err)
	}
}

func searchRepeatPara(n int) string {
	s := ""
	for i := 0; i < n; i++ {
		s += "padding paragraph so the later heading starts off screen.\n\n"
	}
	return s
}
