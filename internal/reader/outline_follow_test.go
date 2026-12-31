package reader

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestOutlineFollowsOpenedFile(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "alpha.md")
	b := filepath.Join(dir, "beta.md")
	var body strings.Builder
	body.WriteString("# Alpha\n\n")
	for i := 0; i < 8; i++ {
		body.WriteString("alpha pad\n\n")
	}
	body.WriteString("## Later\n\nlater-body\n")
	if err := os.WriteFile(a, []byte(body.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("# Beta only\n\nbeta-body\n"), 0o644); err != nil {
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
	tt.Frame()
	settleOutline(tt)
	if got := outlineTexts(r); len(got) != 2 || got[0] != "Alpha" || got[1] != "Later" {
		t.Fatalf("alpha outline %v", got)
	}
	if err := tt.Click("beta.md"); err != nil {
		t.Fatal(err)
	}
	settleOutline(tt)
	settleOutline(tt)
	if got := outlineTexts(r); len(got) != 1 || got[0] != "Beta only" {
		t.Fatalf("beta outline %v section %q", got, r.section.Peek())
	}
	if r.section.Peek() != "beta-only" {
		t.Fatalf("beta section %q", r.section.Peek())
	}
	if err := tt.Click("alpha.md"); err != nil {
		t.Fatal(err)
	}
	settleOutline(tt)
	settleOutline(tt)
	if got := outlineTexts(r); len(got) != 2 || got[0] != "Alpha" || got[1] != "Later" {
		t.Fatalf("returned alpha outline %v section %q", got, r.section.Peek())
	}
	if sec := r.section.Peek(); sec != "alpha" && sec != "later" {
		t.Fatalf("returned alpha section %q", sec)
	}
}

func settleOutline(tt *ui.Tester) {
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	tt.Frame()
}

func outlineTexts(r *Reader) []string {
	var out []string
	for _, h := range r.heads.Peek() {
		out = append(out, h.Text)
	}
	return out
}
