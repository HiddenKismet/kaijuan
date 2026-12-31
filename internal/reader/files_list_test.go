package reader

import (
	"os"
	"path/filepath"
	"testing"
	"time"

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
	tt.Key(ui.Alt, ui.KeyPageDown)
	tt.Frame()
	if filepath.Base(r.path.Peek()) != "第2章.md" {
		t.Fatalf("next %q", r.path.Peek())
	}
	tt.Key(ui.Alt, ui.KeyPageDown)
	tt.Frame()
	if filepath.Base(r.path.Peek()) != "第10章.md" {
		t.Fatalf("next after 2 %q", r.path.Peek())
	}
	tt.Key(ui.Alt, ui.KeyPageUp)
	tt.Frame()
	if filepath.Base(r.path.Peek()) != "第2章.md" {
		t.Fatalf("prev %q", r.path.Peek())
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
	if err := tt.Click("排序"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.ChooseMenuItem("按修改时间排序"); err != nil {
		t.Fatalf("sort menu: %v items=%v", err, tt.Menu())
	}
	tt.Frame()
	got := namesOf(r.files.Peek())
	if len(got) < 2 || got[0] != "zeta.md" || got[1] != "alpha.md" {
		t.Fatalf("sidebar after mtime sort %v", got)
	}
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
