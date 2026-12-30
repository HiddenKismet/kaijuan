package reader

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestRenameOpenFolderFollowsNewName(t *testing.T) {
	dir := t.TempDir()
	docs := filepath.Join(dir, "docs")
	if err := os.Mkdir(docs, 0o755); err != nil {
		t.Fatal(err)
	}
	a := filepath.Join(docs, "a.md")
	if err := os.WriteFile(a, []byte("Hello folder\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: a, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 900, 640)
	t.Cleanup(tt.Close)
	tt.Frame()
	notes := filepath.Join(dir, "notes")
	if err := os.Rename(docs, notes); err != nil {
		t.Fatal(err)
	}
	r.checkDisk()
	tt.Frame()
	moved := filepath.Join(notes, "a.md")
	if !samePath(r.path.Peek(), moved) {
		t.Fatalf("open path stayed %q after the folder rename, err=%q texts=%q", r.path.Peek(), r.errText.Peek(), tt.Texts())
	}
	if r.errText.Peek() != "" {
		t.Fatalf("folder rename left an error: %q", r.errText.Peek())
	}
	if !samePath(r.rootDir, notes) {
		t.Fatalf("library root stayed %q", r.rootDir)
	}
	if !tt.HasText("Hello folder") || !tt.HasText("notes") || !tt.HasText("a.md") {
		t.Fatalf("renamed folder not shown: %q", tt.Texts())
	}
	if !samePath(r.history.Current(), moved) {
		t.Fatalf("history stayed on the old folder: %q", r.history.Current())
	}
}

func TestMoveOpenFileIntoSubfolderFollows(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	sub := filepath.Join(dir, "sub")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(a, []byte("Hello move\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: a, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 900, 640)
	t.Cleanup(tt.Close)
	tt.Frame()
	moved := filepath.Join(sub, "a.md")
	if err := os.Rename(a, moved); err != nil {
		t.Fatal(err)
	}
	r.checkDisk()
	tt.Frame()
	if !samePath(r.path.Peek(), moved) {
		t.Fatalf("open path stayed %q after the move, err=%q texts=%q", r.path.Peek(), r.errText.Peek(), tt.Texts())
	}
	if r.errText.Peek() != "" {
		t.Fatalf("move left an error: %q", r.errText.Peek())
	}
	if !tt.HasText("Hello move") || !tt.HasText("a.md") {
		t.Fatalf("moved file not shown: %q", tt.Texts())
	}
}

func TestMoveOpenFileOutsideLibraryStaysMissing(t *testing.T) {
	dir := t.TempDir()
	lib := filepath.Join(dir, "lib")
	out := filepath.Join(dir, "out")
	if err := os.Mkdir(lib, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(out, 0o755); err != nil {
		t.Fatal(err)
	}
	a := filepath.Join(lib, "a.md")
	if err := os.WriteFile(a, []byte("Hello out\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: a, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 900, 640)
	t.Cleanup(tt.Close)
	tt.Frame()
	moved := filepath.Join(out, "a.md")
	if err := os.Rename(a, moved); err != nil {
		t.Fatal(err)
	}
	r.checkDisk()
	tt.Frame()
	if r.errText.Peek() == "" {
		t.Fatalf("move outside the library was followed: path=%q texts=%q", r.path.Peek(), tt.Texts())
	}
	if !samePath(r.path.Peek(), a) {
		t.Fatalf("move outside the library changed path to %q", r.path.Peek())
	}
}
