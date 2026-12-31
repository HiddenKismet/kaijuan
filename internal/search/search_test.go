package search

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
)

func TestFuzzyMatchesSubsequenceAndPinyin(t *testing.T) {
	if _, ok := Fuzzy("kj", "开卷笔记.md"); !ok {
		t.Fatal("pinyin initials kj should match 开卷笔记.md")
	}
	if _, ok := Fuzzy("kaijuan", "开卷笔记.md"); !ok {
		t.Fatal("full pinyin kaijuan should match 开卷笔记.md")
	}
	if _, ok := Fuzzy("dmo", "samples/demo.md"); !ok {
		t.Fatal("subsequence dmo should match demo.md")
	}
	if _, ok := Fuzzy("zzz", "demo.md"); ok {
		t.Fatal("zzz should not match demo.md")
	}
	hi, _ := Fuzzy("demo", "demo.md")
	lo, _ := Fuzzy("demo", "my-demo-notes.md")
	if hi <= lo {
		t.Fatalf("exact-ish name should rank higher: %d vs %d", hi, lo)
	}
}

func TestRankFilesPutsRecentFirstWhenQueryEmpty(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "alpha.md")
	b := filepath.Join(dir, "beta.md")
	c := filepath.Join(dir, "gamma.md")
	for _, p := range []string{a, b, c} {
		if err := os.WriteFile(p, []byte("# x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	files := ListMarkdown(dir)
	got := RankFiles("", files, []string{c, a})
	if len(got) < 3 {
		t.Fatalf("got %d files", len(got))
	}
	if filepath.Base(got[0].File.Path) != "gamma.md" || filepath.Base(got[1].File.Path) != "alpha.md" {
		t.Fatalf("recent order %v %v", got[0].File.Name, got[1].File.Name)
	}
}

func TestRankFilesFindsNestedMarkdownAndPinyinName(t *testing.T) {
	dir := t.TempDir()
	nested := filepath.Join(dir, "notes")
	if err := os.Mkdir(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(nested, "开卷.md")
	if err := os.WriteFile(p, []byte("# 开卷\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "skip.txt"), []byte("no"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, ".hidden"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".hidden", "secret.md"), []byte("# s\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	files := ListMarkdown(dir)
	if len(files) != 1 || files[0].Name != "开卷.md" {
		t.Fatalf("listed %#v", files)
	}
	got := RankFiles("kj", files, nil)
	if len(got) != 1 {
		t.Fatalf("rank %#v", got)
	}
}

func TestRankFilesIgnoresParentFolderOutsideOpenRoot(t *testing.T) {
	parent := t.TempDir()
	root := filepath.Join(parent, "zzvaultnamezz")
	if err := os.Mkdir(root, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"alpha.md", "beta.md"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte("# x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	nested := filepath.Join(root, "notes")
	if err := os.Mkdir(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(nested, "gamma.md"), []byte("# g\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	files := ListMarkdown(root)
	if got := RankFiles("zzvaultnamezz", files, nil); len(got) != 0 {
		t.Fatalf("parent folder name listed files: %#v", got)
	}
	got := RankFiles("notes", files, nil)
	if len(got) != 1 || got[0].File.Name != "gamma.md" {
		t.Fatalf("relative folder should match: %#v", got)
	}
}

func TestRankHeadingsFiltersByQuery(t *testing.T) {
	heads := []Heading{
		{Text: "文本", Anchor: "文本", Level: 2},
		{Text: "列表与任务", Anchor: "列表与任务", Level: 2},
	}
	got := RankHeadings("# lb", heads)
	if len(got) != 1 || got[0].Heading.Text != "列表与任务" {
		t.Fatalf("%#v", got)
	}
	all := RankHeadings("#", heads)
	if len(all) != 2 {
		t.Fatalf("hash lists headings: %#v", all)
	}
}

func TestScanGroupsHitsAndDecodesGB18030(t *testing.T) {
	dir := t.TempDir()
	utf := filepath.Join(dir, "a.md")
	if err := os.WriteFile(utf, []byte("alpha one\n\nalpha two\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gbPath := filepath.Join(dir, "gb.md")
	raw, _, err := transform.Bytes(simplifiedchinese.GB18030.NewEncoder(), []byte("这里有关键字\n"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(gbPath, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	groups, capped := Scan(dir, "alpha", ScanOpt{Cap: 10})
	if capped {
		t.Fatal("did not expect cap")
	}
	if len(groups) != 1 || len(groups[0].Hits) != 2 {
		t.Fatalf("%#v", groups)
	}
	if groups[0].Hits[0].Occurrence != 0 || groups[0].Hits[1].Occurrence != 1 {
		t.Fatalf("occurrence %#v", groups[0].Hits)
	}
	if groups[0].Hits[1].Line != 3 {
		t.Fatalf("line %d", groups[0].Hits[1].Line)
	}
	gb, _ := Scan(dir, "关键字", ScanOpt{})
	found := false
	for _, g := range gb {
		if strings.HasSuffix(g.Path, "gb.md") && len(g.Hits) == 1 {
			found = true
		}
	}
	if !found {
		t.Fatalf("gb18030 miss %#v", gb)
	}
}

func TestScanSkipsHTMLComments(t *testing.T) {
	dir := t.TempDir()
	src := "<!-- needle -->\n\nfirst needle here\n\n<!-- needle -->\n\nsecond needle here\n"
	if err := os.WriteFile(filepath.Join(dir, "a.md"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "only.md"), []byte("<!-- needle -->\nvisible\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	groups, _ := Scan(dir, "needle", ScanOpt{})
	var hits []Hit
	for _, g := range groups {
		if strings.HasSuffix(g.Path, "only.md") {
			t.Fatalf("comment-only file listed: %#v", g)
		}
		if strings.HasSuffix(g.Path, "a.md") {
			hits = g.Hits
		}
	}
	if len(hits) != 2 {
		t.Fatalf("visible hits %#v", hits)
	}
	if hits[0].Occurrence != 0 || hits[1].Occurrence != 1 {
		t.Fatalf("occurrence should follow visible hits: %#v", hits)
	}
	if hits[0].Preview != "first needle here" || hits[1].Preview != "second needle here" {
		t.Fatalf("preview %#v", hits)
	}
}

func TestScanSkipsHiddenLinkAndImageTargets(t *testing.T) {
	dir := t.TempDir()
	link := "see [label](https://example.com/needle)\n\nfirst needle here\n\nsecond needle here\n"
	if err := os.WriteFile(filepath.Join(dir, "link.md"), []byte(link), 0o644); err != nil {
		t.Fatal(err)
	}
	img := "![pic](needle.png)\n\nfirst needle here\n\nsecond needle here\n"
	if err := os.WriteFile(filepath.Join(dir, "img.md"), []byte(img), 0o644); err != nil {
		t.Fatal(err)
	}
	groups, _ := Scan(dir, "needle", ScanOpt{})
	byName := map[string][]Hit{}
	for _, g := range groups {
		byName[filepath.Base(g.Path)] = g.Hits
	}
	for _, name := range []string{"link.md", "img.md"} {
		hits := byName[name]
		if len(hits) != 2 {
			t.Fatalf("%s listed hidden markup: %#v", name, hits)
		}
		if hits[0].Occurrence != 0 || hits[1].Occurrence != 1 {
			t.Fatalf("%s occurrence %#v", name, hits)
		}
		if hits[0].Preview != "first needle here" || hits[1].Preview != "second needle here" {
			t.Fatalf("%s preview %#v", name, hits)
		}
	}
}

func TestScanFindsIndentedCodeComments(t *testing.T) {
	dir := t.TempDir()
	src := "para\n\n    <!-- hidden-code-token -->\n"
	if err := os.WriteFile(filepath.Join(dir, "code.md"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	groups, _ := Scan(dir, "hidden-code-token", ScanOpt{})
	if len(groups) != 1 || len(groups[0].Hits) != 1 {
		t.Fatalf("indented code comment missing: %#v", groups)
	}
	if groups[0].Hits[0].Occurrence != 0 {
		t.Fatalf("occurrence %#v", groups[0].Hits)
	}
}

func TestScanCapsAndHonorsCancel(t *testing.T) {
	dir := t.TempDir()
	var b strings.Builder
	for i := 0; i < 20; i++ {
		b.WriteString("hit\n")
	}
	if err := os.WriteFile(filepath.Join(dir, "many.md"), []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	groups, capped := Scan(dir, "hit", ScanOpt{Cap: 5})
	n := 0
	for _, g := range groups {
		n += len(g.Hits)
	}
	if n != 5 || !capped {
		t.Fatalf("cap n=%d capped=%v", n, capped)
	}
	stopped, _ := Scan(dir, "hit", ScanOpt{Cancel: func() bool { return true }})
	if len(stopped) != 0 {
		t.Fatalf("cancel still returned %#v", stopped)
	}
}
