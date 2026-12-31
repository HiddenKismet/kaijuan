package reader

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestRenameOpenFileFollowsNewName(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	b := filepath.Join(dir, "b.md")
	if err := os.WriteFile(a, []byte("Hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: a, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 900, 640)
	t.Cleanup(tt.Close)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if err := os.Rename(a, b); err != nil {
		t.Fatal(err)
	}
	r.checkDisk()
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !samePath(r.path.Peek(), b) {
		t.Fatalf("open path stayed %q after rename, err=%q texts=%q", r.path.Peek(), r.errText.Peek(), tt.Texts())
	}
	if r.errText.Peek() != "" {
		t.Fatalf("rename left an error: %q", r.errText.Peek())
	}
	if !tt.HasText("Hello") || !tt.HasText("b.md") {
		t.Fatalf("renamed file not shown: %q", tt.Texts())
	}
	if !samePath(r.history.Current(), b) {
		t.Fatalf("history stayed on the old name: %q", r.history.Current())
	}
}

func TestDeleteOpenFileStillReportsMissing(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	if err := os.WriteFile(a, []byte("Hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: a, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 900, 640)
	t.Cleanup(tt.Close)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if err := os.Remove(a); err != nil {
		t.Fatal(err)
	}
	r.checkDisk()
	tt.Advance(20 * time.Millisecond)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if r.errText.Peek() == "" {
		t.Fatalf("deleted file did not report missing: path=%q texts=%q", r.path.Peek(), tt.Texts())
	}
	if !samePath(r.path.Peek(), a) {
		t.Fatalf("deleted file changed path to %q", r.path.Peek())
	}
}
