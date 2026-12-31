package reader

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	_ "github.com/egoist/mygo/locales/zh-Hans"
	"github.com/egoist/mygo/ui"
)

func TestDirtyTabSwitchCancelKeepsTab(t *testing.T) {
	r, tt, a, b := openDirtyTabs(t)
	r.switchTab(0)
	tt.Frame()
	enterEdit(t, tt)
	tt.Type("改")
	tt.Frame()
	if !r.Dirty() || !samePath(r.path.Peek(), a) {
		t.Fatalf("setup dirty=%v path=%q", r.Dirty(), r.path.Peek())
	}
	r.switchTab(1)
	tt.Frame()
	if !tt.HasText("保存修改？") {
		t.Fatalf("tab switch skipped the save prompt: tab=%d path=%q", r.tabs.i, r.path.Peek())
	}
	if err := tt.Click("取消"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if r.tabs.i != 0 || !samePath(r.path.Peek(), a) || !r.Dirty() || !strings.Contains(r.currentEditSource(), "改") {
		t.Fatalf("cancel left tab %d path %q dirty=%v src=%q", r.tabs.i, r.path.Peek(), r.Dirty(), r.currentEditSource())
	}
	if samePath(r.path.Peek(), b) {
		t.Fatal("cancel opened the other tab")
	}
}

func TestDirtyTabSwitchDiscardOpensOtherTab(t *testing.T) {
	r, tt, _, b := openDirtyTabs(t)
	r.switchTab(0)
	tt.Frame()
	enterEdit(t, tt)
	tt.Type("改")
	tt.Frame()
	r.switchTab(1)
	tt.Frame()
	if err := tt.Click("不保存"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if r.tabs.i != 1 || !samePath(r.path.Peek(), b) || r.Dirty() {
		t.Fatalf("discard did not open the other tab: tab=%d path=%q dirty=%v", r.tabs.i, r.path.Peek(), r.Dirty())
	}
}

func TestDirtyCloseTabCancelKeepsTab(t *testing.T) {
	r, tt, a, _ := openDirtyTabs(t)
	r.switchTab(0)
	tt.Frame()
	enterEdit(t, tt)
	tt.Type("改")
	tt.Frame()
	r.closeTabAt(0)
	tt.Frame()
	if !tt.HasText("保存修改？") {
		t.Fatalf("close tab skipped the save prompt: tabs=%d path=%q", len(r.tabs.items), r.path.Peek())
	}
	if err := tt.Click("取消"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(r.tabs.items) != 2 || r.tabs.i != 0 || !samePath(r.path.Peek(), a) || !r.Dirty() || !strings.Contains(r.currentEditSource(), "改") {
		t.Fatalf("cancel did not keep the dirty tab: tabs=%d tab=%d path=%q dirty=%v src=%q", len(r.tabs.items), r.tabs.i, r.path.Peek(), r.Dirty(), r.currentEditSource())
	}
}

func TestDirtyCloseLastTabCancelKeepsDocument(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	if err := os.WriteFile(a, []byte("# Alpha last\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	r := New(Options{Path: a, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	enterEdit(t, tt)
	tt.Type("改")
	tt.Frame()
	r.closeTab()
	tt.Frame()
	if !tt.HasText("保存修改？") {
		t.Fatalf("closing the last dirty tab skipped the save prompt: path=%q dirty=%v", r.path.Peek(), r.Dirty())
	}
	if err := tt.Click("取消"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !samePath(r.path.Peek(), a) || !r.Dirty() || !strings.Contains(r.currentEditSource(), "改") {
		t.Fatalf("cancel lost the last tab: path=%q dirty=%v src=%q", r.path.Peek(), r.Dirty(), r.currentEditSource())
	}
}

func TestDirtyNewTabCancelKeepsNextOpenInPlace(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	b := filepath.Join(dir, "b.md")
	c := filepath.Join(dir, "c.md")
	if err := os.WriteFile(a, []byte("# Alpha want\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("# Beta want\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(c, []byte("# Gamma want\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	r := New(Options{Path: a, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	enterEdit(t, tt)
	tt.Type("改")
	tt.Frame()
	r.OpenInNewTab(b)
	tt.Frame()
	if !tt.HasText("保存修改？") {
		t.Fatal("new tab did not ask to save")
	}
	if err := tt.Click("取消"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !samePath(r.path.Peek(), a) || !r.Dirty() || len(r.tabs.items) != 1 {
		t.Fatalf("cancel changed the document: tabs=%d path=%q dirty=%v", len(r.tabs.items), r.path.Peek(), r.Dirty())
	}
	r.Open(c, false)
	tt.Frame()
	if !tt.HasText("保存修改？") {
		t.Fatal("later open did not ask to save")
	}
	if err := tt.Click("不保存"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(r.tabs.items) != 1 || !samePath(r.path.Peek(), c) {
		t.Fatalf("cancelled new-tab request leaked: tabs=%d path=%q", len(r.tabs.items), r.path.Peek())
	}
}

func openDirtyTabs(t *testing.T) (*Reader, *ui.Tester, string, string) {
	t.Helper()
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	b := filepath.Join(dir, "b.md")
	if err := os.WriteFile(a, []byte("# Alpha tab\n\nalpha-body\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("# Beta tab\n\nbeta-body\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	r := New(Options{Path: a, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.OpenInNewTab(b)
	tt.Frame()
	return r, tt, a, b
}
