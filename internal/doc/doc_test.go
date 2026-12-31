package doc

import (
	"os"
	"path/filepath"
	"testing"
	"unicode/utf16"
)

func TestDecodeUTF8BOMAndGB18030(t *testing.T) {
	s, enc, err := Decode([]byte{0xEF, 0xBB, 0xBF, 'h', 'i'})
	if err != nil || s != "hi" || enc != UTF8 {
		t.Fatalf("utf8 bom: %q %s %v", s, enc, err)
	}
	gb := []byte{0xC4, 0xE3, 0xBA, 0xC3}
	s, enc, err = Decode(gb)
	if err != nil || s != "你好" || enc != GB18030 {
		t.Fatalf("gb18030: %q %s %v", s, enc, err)
	}
}

func TestDecodeUTF16(t *testing.T) {
	u := utf16.Encode([]rune("你好"))
	le := []byte{0xFF, 0xFE}
	for _, v := range u {
		le = append(le, byte(v), byte(v>>8))
	}
	s, enc, err := Decode(le)
	if err != nil || s != "你好" || enc != UTF16LE {
		t.Fatalf("utf16le: %q %s %v", s, enc, err)
	}
}

func TestWordCountCJK(t *testing.T) {
	if n := WordCount("你好 world"); n != 3 {
		t.Fatalf("count %d", n)
	}
	if n := WordCount("hello, world"); n != 2 {
		t.Fatalf("latin %d", n)
	}
}

func TestResolveLinks(t *testing.T) {
	base := filepath.Join("notes", "a.md")
	if g := Resolve(base, "#intro"); g.Kind != KindAnchor || g.Anchor != "intro" {
		t.Fatalf("anchor %+v", g)
	}
	if g := Resolve(base, "b.md#x"); g.Kind != KindLocalDoc || filepath.Base(g.Path) != "b.md" || g.Anchor != "x" {
		t.Fatalf("local %+v", g)
	}
	if g := Resolve(base, "https://example.com"); g.Kind != KindExternal {
		t.Fatalf("http %+v", g)
	}
	if g := Resolve(base, "mailto:a@b.c"); g.Kind != KindExternal {
		t.Fatalf("mailto %+v", g)
	}
	if g := Resolve(base, "javascript:alert(1)"); g.Kind != KindRejected {
		t.Fatalf("js %+v", g)
	}
	if g := Resolve(base, "tool.exe"); g.Kind != KindRejected {
		t.Fatalf("exe %+v", g)
	}
	if g := Resolve(base, `\\host\share\a.md`); g.Kind != KindRejected {
		t.Fatalf("unc %+v", g)
	}
	if g := Resolve(base, `//host/share/a.md`); g.Kind != KindRejected {
		t.Fatalf("slash unc %+v", g)
	}
	if g := Resolve(base, `%5C%5Chost%5Cshare%5Ca.md`); g.Kind != KindRejected {
		t.Fatalf("encoded unc %+v", g)
	}
	if g := Resolve(base, `\\?\C:\notes\a.md`); g.Kind != KindRejected {
		t.Fatalf("device %+v", g)
	}
	if g := Resolve(base, "%E4%BD%A0%E5%A5%BD.md"); g.Kind != KindLocalDoc || filepath.Base(g.Path) != "你好.md" {
		t.Fatalf("percent %+v", g)
	}
	if g := Resolve(base, "#%E6%96%87%E6%9C%AC"); g.Kind != KindAnchor || g.Anchor != "文本" {
		t.Fatalf("cjk anchor %+v", g)
	}
	win := `C:\notes\b.md`
	if g := Resolve(base, win); g.Kind != KindLocalDoc || !filepath.IsAbs(g.Path) {
		t.Fatalf("win abs %+v", g)
	}
	if g := Resolve(base, "b.md#x"); !filepath.IsAbs(g.Path) {
		t.Fatalf("relative not abs %+v", g)
	}
}

func TestHistory(t *testing.T) {
	var h History
	h.Push("a.md")
	h.Push("b.md")
	h.Push("c.md")
	if h.Back() != "b.md" || h.Back() != "a.md" || h.CanBack() {
		t.Fatalf("back %s", h.Current())
	}
	if h.Forward() != "b.md" || !h.CanForward() {
		t.Fatalf("forward %s", h.Current())
	}
	h.Push("d.md")
	if h.CanForward() || h.Current() != "d.md" {
		t.Fatalf("branch %+v", h)
	}
	h.Push("D.md")
	if h.Current() != "d.md" || h.CanForward() {
		t.Fatalf("case-only push created a visit: current=%q forward=%v", h.Current(), h.CanForward())
	}
}

func TestHistoryPlace(t *testing.T) {
	var h History
	h.Push("a.md")
	h.SetPlace(Place{Anchor: "top", Offset: 12})
	h.SetScroll(40)
	h.PushAt("a.md", Place{Anchor: "later", Offset: 0})
	if !h.CanBack() || h.Current() != "a.md" || h.Place().Anchor != "later" {
		t.Fatalf("same-path jump: current=%q place=%+v back=%v", h.Current(), h.Place(), h.CanBack())
	}
	if h.Back() != "a.md" || h.Place().Anchor != "top" || h.Scroll() != 40 {
		t.Fatalf("back place=%+v scroll=%v", h.Place(), h.Scroll())
	}
	if h.Forward() != "a.md" || h.Place().Anchor != "later" {
		t.Fatalf("forward place=%+v", h.Place())
	}
	h.PushAt("a.md", Place{Anchor: "later", Offset: 1})
	if h.CanForward() || h.Place().Anchor != "later" {
		t.Fatalf("near place created a visit: %+v", h.Place())
	}
}

func TestLoadFile(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "n.md")
	if err := os.WriteFile(p, []byte("# hi"), 0o644); err != nil {
		t.Fatal(err)
	}
	d, err := Load(p)
	if err != nil || d.Source != "# hi" || d.Encoding != UTF8 {
		t.Fatalf("%+v %v", d, err)
	}
}

func TestFormatSizeAndMeta(t *testing.T) {
	if g := FormatSize(1687); g != "1.7 KB (1,687 bytes)" {
		t.Fatalf("size %q", g)
	}
	if g := FormatSize(42); g != "42 bytes" {
		t.Fatalf("small %q", g)
	}
	dir := t.TempDir()
	p := filepath.Join(dir, "n.md")
	if err := os.WriteFile(p, []byte("# hi\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	meta := ReadMeta(p)
	if meta.Dir != dir || meta.Size != 5 || meta.Created.IsZero() || meta.Modified.IsZero() {
		t.Fatalf("%+v", meta)
	}
}
