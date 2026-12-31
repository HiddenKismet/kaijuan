package reader

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	_ "github.com/egoist/mygo/locales/zh-Hans"
	"github.com/egoist/mygo/ui"
)

func TestFileRowMenuCopiesPathAndReveals(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "alpha.md")
	if err := os.WriteFile(a, []byte("# Alpha menu\n"), 0o644); err != nil {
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
	if err := tt.RightClick("alpha.md"); err != nil {
		t.Fatal(err)
	}
	menu := strings.Join(tt.Menu(), "\n")
	if !strings.Contains(menu, "在资源管理器中显示") || !strings.Contains(menu, "复制路径") {
		t.Fatalf("file menu %v", tt.Menu())
	}
	if err := tt.ChooseMenuItem("复制路径"); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != a && !samePath(tt.Clipboard(), a) {
		t.Fatalf("clipboard %q want %q", tt.Clipboard(), a)
	}
	if err := tt.RightClick("alpha.md"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("在资源管理器中显示"); err != nil {
		t.Fatal(err)
	}
	if r.filesUI == nil || !samePath(r.filesUI.lastReveal, a) {
		t.Fatalf("reveal %v", r.filesUI)
	}
}

func TestLinkMenuCopiesAddressAndRevealsLocalDoc(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	b := filepath.Join(dir, "b.md")
	if err := os.WriteFile(a, []byte("# Alpha\n\n[next](b.md)\n\n[web](https://example.com)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("# Beta\n"), 0o644); err != nil {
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
	box, ok := tt.Find("next")
	if !ok {
		t.Fatalf("link missing: %q", tt.Texts())
	}
	tt.RightClickAt(ui.Point{X: box.X + 8, Y: box.Y + box.H/2})
	menu := strings.Join(tt.Menu(), "\n")
	if !strings.Contains(menu, "复制链接地址") || !strings.Contains(menu, "在资源管理器中显示") {
		t.Fatalf("local link menu %v texts=%q", tt.Menu(), tt.Texts())
	}
	if err := tt.ChooseMenuItem("复制链接地址"); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != "b.md" {
		t.Fatalf("link clipboard %q", tt.Clipboard())
	}
	box, ok = tt.Find("next")
	if !ok {
		t.Fatal("link missing after copy")
	}
	tt.RightClickAt(ui.Point{X: box.X + 8, Y: box.Y + box.H/2})
	if err := tt.ChooseMenuItem("在资源管理器中显示"); err != nil {
		t.Fatalf("reveal item: %v menu=%v", err, tt.Menu())
	}
	if r.filesUI == nil || !samePath(r.filesUI.lastReveal, b) {
		got := ""
		if r.filesUI != nil {
			got = r.filesUI.lastReveal
		}
		t.Fatalf("reveal local %q", got)
	}
	webBox, ok := tt.Find("web")
	if !ok {
		t.Fatalf("web link missing: %q", tt.Texts())
	}
	tt.RightClickAt(ui.Point{X: webBox.X + 8, Y: webBox.Y + webBox.H/2})
	web := strings.Join(tt.Menu(), "\n")
	if !strings.Contains(web, "复制链接地址") {
		t.Fatalf("web link menu %v", tt.Menu())
	}
	if strings.Contains(web, "在资源管理器中显示") {
		t.Fatalf("web link offered reveal: %v", tt.Menu())
	}
}

func TestDocumentMenuFindsSelectionAndDropsCommandDump(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "note.md")
	if err := os.WriteFile(p, []byte("# Title\n\n查找这段文字 please.\n"), 0o644); err != nil {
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
	box, ok := tt.Find("查找这段文字 please.")
	if !ok {
		t.Fatalf("paragraph missing: %q", tt.Texts())
	}
	tt.Drag(ui.Point{X: box.X + 2, Y: box.Y + box.H/2}, ui.Point{X: box.X + box.W - 2, Y: box.Y + box.H/2})
	tt.RightClickAt(ui.Point{X: box.X + 8, Y: box.Y + box.H/2})
	menu := tt.Menu()
	joined := strings.Join(menu, "\n")
	if strings.Contains(joined, "切换主题") || strings.Contains(joined, "放大") {
		t.Fatalf("document menu still dumps commands: %v", menu)
	}
	if !strings.Contains(joined, "查找所选内容") {
		t.Fatalf("find selection missing: %v", menu)
	}
	if err := tt.ChooseMenuItem("查找所选内容"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !r.finding.Peek() {
		t.Fatal("find stayed closed")
	}
	if !strings.Contains(r.query.Peek(), "查找这段文字") {
		t.Fatalf("query %q", r.query.Peek())
	}
	if r.found.Count() == 0 {
		t.Fatalf("no matches for %q", r.query.Peek())
	}
}
