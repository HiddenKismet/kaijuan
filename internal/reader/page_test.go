package reader

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func settle(tt *ui.Tester) {
	for range 8 {
		time.Sleep(5 * time.Millisecond)
		tt.Advance(80 * time.Millisecond)
	}
}

func longDoc() string {
	return "# 开头\n\n" + strings.Repeat("段落内容，用来撑开滚动。\n\n", 40) + "## 中间\n\n" + strings.Repeat("段落内容。\n\n", 40) + "## 结尾\n\n完。\n"
}

func TestEditAndReadShareOnePage(t *testing.T) {
	r, tt, _ := openEditorDoc(t, longDoc())
	settle(tt)
	side, width := r.edit.st.GutterPadding, r.edit.pageW
	if side <= 0 || width <= 0 {
		t.Fatalf("editor page not laid out: side=%v width=%v", side, width)
	}
	pane := r.edit.edView.Bounds()
	r.ShowRead()
	settle(tt)
	title := r.headBox[r.heads.Peek()[0].Index].Bounds()
	if got := title.X - pane.X; got < side-2 || got > side+2 {
		t.Fatalf("read margin %v, edit margin %v", got, side)
	}
	if title.W < width-2 || title.W > width+2 {
		t.Fatalf("read width %v, edit width %v", title.W, width)
	}
}

func TestOutlineFollowsEditing(t *testing.T) {
	r, tt, _ := openEditorDoc(t, longDoc())
	settle(tt)
	if r.Mode() != ModeEdit || len(r.heads.Peek()) != 3 {
		t.Fatalf("mode %v, outline %+v", r.Mode(), r.heads.Peek())
	}
	if !r.jumpTo("中间") {
		t.Fatal("outline did not jump while editing")
	}
	settle(tt)
	if got := r.section.Peek(); got != "中间" {
		t.Fatalf("section after jump = %q", got)
	}
	r.viewTo(1e6)
	settle(tt)
	if got := r.section.Peek(); got != "结尾" {
		t.Fatalf("section at the end = %q", got)
	}
}

func TestChosenModeStaysForNextFile(t *testing.T) {
	r, tt, path := openEditorDoc(t, "# 一\n")
	next := filepath.Join(filepath.Dir(path), "two.md")
	if err := os.WriteFile(next, []byte("# 二\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r.Open(next, false)
	settle(tt)
	if r.Mode() != ModeEdit {
		t.Fatalf("second file opened in %v, want edit", r.Mode())
	}
	r.ShowRead()
	settle(tt)
	r.Open(path, false)
	settle(tt)
	if r.Mode() != ModeRead {
		t.Fatalf("file opened in %v after choosing read", r.Mode())
	}
}

func TestOpenedPageShowsNoMarkersUntilTouched(t *testing.T) {
	src := "# 标题\n\n正文\n"
	r, tt, _ := openEditorDoc(t, src)
	settle(tt)
	hidden := func() bool {
		for _, rep := range r.edit.st.Replacements() {
			if src[rep.Start:rep.End] == "# " {
				return true
			}
		}
		return false
	}
	if !hidden() {
		t.Fatal("heading marker shows on a page only opened")
	}
	b := r.edit.edView.Bounds()
	tt.ClickAt(ui.Point{X: b.X + r.edit.st.TextX() + 20, Y: b.Y + pageTop + 15})
	settle(tt)
	if hidden() {
		t.Fatal("heading marker still hidden with the caret in the heading")
	}
}

func TestOpeningTheShownFileAgainChangesNothing(t *testing.T) {
	r, tt, path := openEditorDoc(t, longDoc())
	settle(tt)
	r.viewTo(600)
	settle(tt)
	r.openSecondInstance([]string{path}, "")
	settle(tt)
	if r.Mode() != ModeEdit || len(r.tabs.items) != 1 {
		t.Fatalf("mode %v with %d tabs, want edit in the one tab", r.Mode(), len(r.tabs.items))
	}
	if y := r.viewY(); y < 590 || y > 610 {
		t.Fatalf("page moved to %v, was at 600", y)
	}
	if r.tabs.wantNew {
		t.Fatal("the next file would open in a new tab")
	}
}

func TestFailedOpenKeepsTheMode(t *testing.T) {
	r, tt, path := openEditorDoc(t, longDoc())
	settle(tt)
	for _, bad := range []string{filepath.Join(filepath.Dir(path), "gone.md"), filepath.Join(filepath.Dir(path), "a.txt")} {
		r.Open(bad, false)
		settle(tt)
		if r.Mode() != ModeEdit || !samePath(r.path.Peek(), path) {
			t.Fatalf("after %s: mode %v on %q", filepath.Base(bad), r.Mode(), r.path.Peek())
		}
	}
}
