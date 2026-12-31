package reader

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo"
	_ "github.com/egoist/mygo/locales/zh-Hans"
	"github.com/egoist/mygo/ui"
)

func TestNaturalSortPutsChapter2BeforeChapter10(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"第10章.md", "第2章.md", "第1章.md"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("# "+name+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got := namesOf(ListTree(dir, "", nil))
	want := []string{"第1章.md", "第2章.md", "第10章.md"}
	if len(got) != len(want) {
		t.Fatalf("got %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("order %v, want %v", got, want)
		}
	}
}

func TestSortByModifiedTimeNewestFirst(t *testing.T) {
	dir := t.TempDir()
	old := filepath.Join(dir, "old.md")
	mid := filepath.Join(dir, "mid.md")
	newer := filepath.Join(dir, "newer.md")
	for _, p := range []string{old, mid, newer} {
		if err := os.WriteFile(p, []byte("# x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	base := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	if err := os.Chtimes(old, base, base); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(mid, base.Add(time.Hour), base.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(newer, base.Add(2*time.Hour), base.Add(2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	got := namesOf(listTree(dir, "", nil, sortByMtime))
	want := []string{"newer.md", "mid.md", "old.md"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("mtime order %v, want %v", got, want)
		}
	}
}

func TestFileSortPersistsInFilesJSON(t *testing.T) {
	cfg := t.TempDir()
	t.Setenv("MDREADER_CONFIG", cfg)
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	if err := os.WriteFile(a, []byte("# A\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: a, Persist: true})
	r.setFileSort(sortByMtime)
	r.Close()
	if _, err := os.Stat(filepath.Join(cfg, "files.json")); err != nil {
		t.Fatal(err)
	}
	restored := New(Options{Persist: true})
	t.Cleanup(restored.Close)
	if restored.fileSortMode() != sortByMtime {
		t.Fatalf("sort %q", restored.fileSortMode())
	}
}

func TestAltPageMovesInSidebarOrder(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"第10章.md", "第2章.md", "第1章.md"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("# "+name+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	first := filepath.Join(dir, "第1章.md")
	r := New(Options{Path: first, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	tt.Key(ui.Alt, ui.KeyPageDown)
	tt.Frame()
	if filepath.Base(r.path.Peek()) != "第2章.md" {
		t.Fatalf("next %q", r.path.Peek())
	}
	tt.Key(ui.Alt, ui.KeyPageDown)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if filepath.Base(r.path.Peek()) != "第10章.md" {
		t.Fatalf("next after 2 %q", r.path.Peek())
	}
	tt.Key(ui.Alt, ui.KeyPageUp)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if filepath.Base(r.path.Peek()) != "第2章.md" {
		t.Fatalf("prev %q", r.path.Peek())
	}
}

func TestCollapsedFolderKeepsPrevNextDistinct(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	sub := filepath.Join(dir, "notes")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	b := filepath.Join(sub, "b.md")
	if err := os.WriteFile(a, []byte("# A collapse\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("# B collapse\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: a, Persist: false})
	t.Cleanup(r.Close)
	var native []*mygo.MenuItem
	r.SetMenuRefresh(func() { native = FilesGotoItems(r) })
	native = FilesGotoItems(r)
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if err := tt.Click("notes"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if err := tt.Click("b.md"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !samePath(r.path.Peek(), b) {
		t.Fatalf("open nested %q", r.path.Peek())
	}
	if err := tt.Click("notes"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if names := namesOf(r.files.Peek()); len(names) != 1 || names[0] != "a.md" {
		t.Fatalf("collapsed visible files %v", names)
	}
	if !samePath(r.path.Peek(), b) {
		t.Fatalf("collapse changed open file to %q", r.path.Peek())
	}
	prev, next := r.neighborFile(-1), r.neighborFile(1)
	if samePath(prev, a) && samePath(next, a) {
		t.Fatalf("collapsed open file made both neighbors a.md prev=%q next=%q", prev, next)
	}
	if prev != "" && next != "" && samePath(prev, next) {
		t.Fatalf("prev and next both landed on %q", prev)
	}
	if prev != "" {
		t.Fatalf("previous landed on %q", prev)
	}
	if !samePath(next, a) {
		t.Fatalf("next %q, want a.md after the collapsed folder", next)
	}
	if nativeGotoEnabled(native, "上一篇") {
		t.Fatal("native previous stayed enabled after the open file was collapsed away")
	}
	if !nativeGotoEnabled(native, "下一篇") {
		t.Fatal("native next stayed disabled after collapse")
	}
	tt.Key(ui.Alt, ui.KeyPageUp)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if samePath(r.path.Peek(), a) {
		t.Fatalf("Alt+PageUp jumped from the collapsed file to %q", r.path.Peek())
	}
	if !samePath(r.path.Peek(), b) {
		t.Fatalf("Alt+PageUp left the collapsed file for %q", r.path.Peek())
	}
}

func TestSortMenuChangesSidebarOrder(t *testing.T) {
	dir := t.TempDir()
	old := filepath.Join(dir, "alpha.md")
	newer := filepath.Join(dir, "zeta.md")
	if err := os.WriteFile(old, []byte("# Alpha sort\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(newer, []byte("# Zeta sort\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	base := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	if err := os.Chtimes(old, base, base); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(newer, base.Add(time.Hour), base.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: old, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if err := tt.Click("排序"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if err := tt.ChooseMenuItem("按修改时间排序"); err != nil {
		t.Fatalf("sort menu: %v items=%v", err, tt.Menu())
	}
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	got := namesOf(r.files.Peek())
	if len(got) < 2 || got[0] != "zeta.md" || got[1] != "alpha.md" {
		t.Fatalf("sidebar after mtime sort %v", got)
	}
}

func TestNativeGotoMenuFollowsSidebarAfterExpandAndDiskChange(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	sub := filepath.Join(dir, "notes")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	nested := filepath.Join(sub, "b.md")
	if err := os.WriteFile(a, []byte("# A\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(nested, []byte("# B\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: a, Persist: false})
	t.Cleanup(r.Close)
	var native []*mygo.MenuItem
	r.SetMenuRefresh(func() { native = FilesGotoItems(r) })
	native = FilesGotoItems(r)
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if nativeGotoEnabled(native, "上一篇") {
		t.Fatalf("collapsed folder left previous enabled: live=%q", r.neighborFile(-1))
	}
	if err := tt.Click("notes"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if r.neighborFile(-1) == "" {
		t.Fatalf("expand did not reveal a previous file files=%v texts=%q", r.files.Peek(), tt.Texts())
	}
	if !nativeGotoEnabled(native, "上一篇") {
		t.Fatalf("native previous stayed disabled after expand, live previous %q", r.neighborFile(-1))
	}
	extra := filepath.Join(dir, "c.md")
	if err := os.WriteFile(extra, []byte("# C\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r.checkDisk()
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if r.neighborFile(1) == "" {
		t.Fatalf("disk add did not create a next file: files=%v", namesOf(r.files.Peek()))
	}
	if !nativeGotoEnabled(native, "下一篇") {
		t.Fatalf("native next stayed disabled after a file was added, live next %q", r.neighborFile(1))
	}
	if err := os.Remove(nested); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(extra); err != nil {
		t.Fatal(err)
	}
	r.checkDisk()
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if r.neighborFile(-1) != "" || r.neighborFile(1) != "" {
		t.Fatalf("disk remove left neighbors prev=%q next=%q", r.neighborFile(-1), r.neighborFile(1))
	}
	if nativeGotoEnabled(native, "上一篇") || nativeGotoEnabled(native, "下一篇") {
		t.Fatal("native goto stayed enabled after the other files were removed")
	}
}

func nativeGotoEnabled(items []*mygo.MenuItem, label string) bool {
	for _, it := range items {
		if it.Label == label {
			return !it.Disabled
		}
	}
	return false
}

func namesOf(entries []FileEntry) []string {
	var out []string
	for _, e := range entries {
		if !e.Dir {
			out = append(out, e.Name)
		}
	}
	return out
}
