package reader

import (
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"mdreader/internal/doc"
)

func saveShot(t *testing.T, tt *ui.Tester, path string) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, tt.Image()); err != nil {
		t.Fatal(err)
	}
}

func TestWikiLinkOpensNote(t *testing.T) {
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	b := filepath.Join(dir, "note.md")
	if err := os.WriteFile(a, []byte("# Alpha\n\nsee [[note]] and [[note|别名]] and [[note#细节]].\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("# Note\n\nbody-of-note\n\n## 细节\n\nsection-body\n"), 0o644); err != nil {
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
	if r.source.Peek() != "# Alpha\n\nsee [[note]] and [[note|别名]] and [[note#细节]].\n" {
		t.Fatalf("source rewritten: %q", r.source.Peek())
	}
	if !tt.HasText("note") || !tt.HasText("别名") {
		t.Fatalf("wikilink labels missing: %q", tt.Texts())
	}
	if strings.Contains(strings.Join(tt.Texts(), "\n"), "[[note]]") {
		t.Fatalf("raw brackets still shown: %q", tt.Texts())
	}
	clickLink(t, tt, "别名")
	if !tt.HasText("body-of-note") {
		t.Fatalf("alias did not open note: %q", tt.Texts())
	}
}

func TestWikiLinkIgnoredInCode(t *testing.T) {
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	src := "see `[[note]]` here\n\n```\n[[note]]\n```\n"
	if err := os.WriteFile(a, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "note.md"), []byte("# Note\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: a, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 900, 640)
	t.Cleanup(tt.Close)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	joined := strings.Join(tt.Texts(), "\n")
	if !strings.Contains(joined, "[[note]]") {
		t.Fatalf("code wikilink missing: %q", tt.Texts())
	}
	clickLink(t, tt, "[[note]]")
	if tt.HasText("Note") && !strings.Contains(strings.Join(tt.Texts(), "\n"), "see") {
		t.Fatalf("code wikilink opened a note: %q", tt.Texts())
	}
	if filepath.Base(r.path.Peek()) != "a.md" {
		t.Fatalf("path changed to %q", r.path.Peek())
	}
}

func TestWikiLinkIgnoredInHTMLCode(t *testing.T) {
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	src := "<code>[[note]]</code>\n"
	if err := os.WriteFile(a, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "note.md"), []byte("# Target\n\nwiki-code-opened\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: a, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 900, 640)
	t.Cleanup(tt.Close)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	joined := strings.Join(tt.Texts(), "\n")
	if !strings.Contains(joined, "[[note]]") {
		t.Fatalf("html code wikilink missing: %q", tt.Texts())
	}
	clickLink(t, tt, "[[note]]")
	if tt.HasText("wiki-code-opened") {
		t.Fatalf("html code wikilink opened a note: %q", tt.Texts())
	}
	if filepath.Base(r.path.Peek()) != "a.md" {
		t.Fatalf("path changed to %q", r.path.Peek())
	}
}

func TestMissingPathWikiDoesNotOpenBasename(t *testing.T) {
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	root := t.TempDir()
	sub := filepath.Join(root, "sub")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	a := filepath.Join(sub, "a.md")
	if err := os.WriteFile(a, []byte("see [[notes/foo]]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sub, "foo.md"), []byte("# Wrong\n\nopened-wrong-file\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: a, Persist: false})
	t.Cleanup(r.Close)
	r.OpenFolder(root)
	tt := ui.NewTester(r.View, 900, 640)
	t.Cleanup(tt.Close)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	joined := strings.Join(tt.Texts(), "\n")
	if !strings.Contains(joined, "[[notes/foo]]") {
		t.Fatalf("missing path wikilink did not stay unresolved: %q", tt.Texts())
	}
	if tt.HasText("opened-wrong-file") {
		t.Fatalf("missing path wikilink opened basename file: %q", tt.Texts())
	}
	if filepath.Base(r.path.Peek()) != "a.md" {
		t.Fatalf("path changed to %q", r.path.Peek())
	}
}

func TestWikiLinkStaysInFolder(t *testing.T) {
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	root := t.TempDir()
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "secret.md"), []byte("# Secret\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a := filepath.Join(root, "a.md")
	if err := os.WriteFile(a, []byte("see [[../"+filepath.Base(outside)+"/secret]]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: a, Persist: false})
	t.Cleanup(r.Close)
	href, _, ok := r.wikiLink("../" + filepath.Base(outside) + "/secret")
	if !ok {
		t.Fatal("wiki parse failed")
	}
	link := doc.Resolve(a, href)
	if link.Kind == doc.KindLocalDoc && strings.Contains(link.Path, "secret.md") && !insideRoot(root, link.Path) {
		t.Fatalf("wikilink escaped folder: %+v href %q", link, href)
	}
}

func TestHoverPreviewLocalAndFootnote(t *testing.T) {
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	b := filepath.Join(dir, "b.md")
	src := "# Alpha\n\nsee [next](b.md) and [gone](missing.md) and a note[^1].\n\n[^1]: footnote-preview-body\n"
	if err := os.WriteFile(a, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("# Beta\n\npreview-start-of-b\n\n## Later\n\nlater-section\n"), 0o644); err != nil {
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
	if err := tt.Hover("next"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(700 * time.Millisecond)
	if !tt.HasText("preview-start-of-b") {
		t.Fatalf("local preview missing: %q", tt.Texts())
	}
	saveShot(t, tt, filepath.Join(t.TempDir(), "links-preview.png"))
	tt.MoveTo(ui.Point{X: 20, Y: 20})
	tt.Advance(200 * time.Millisecond)
	if err := tt.Hover("[1]"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(700 * time.Millisecond)
	if !tt.HasText("footnote-preview-body") {
		t.Fatalf("footnote preview missing: %q", tt.Texts())
	}
}

func TestHoverPreviewAnchorSection(t *testing.T) {
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	b := filepath.Join(dir, "b.md")
	if err := os.WriteFile(a, []byte("see [sec](b.md#later)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("# Beta\n\npreview-start-of-b\n\n## Later\n\nlater-section-only\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: a, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if err := tt.Hover("sec"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(700 * time.Millisecond)
	if !tt.HasText("later-section-only") {
		t.Fatalf("anchor preview missing: %q", tt.Texts())
	}
	if tt.HasText("preview-start-of-b") {
		t.Fatalf("anchor preview showed the start: %q", tt.Texts())
	}
}

func TestBrokenLocalLinkMuted(t *testing.T) {
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	if err := os.WriteFile(a, []byte("see [gone](missing.md) and [ok](a.md)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: a, Persist: false})
	t.Cleanup(r.Close)
	c, ok := r.linkColor("missing.md")
	if !ok {
		t.Fatal("broken local link kept the normal link color")
	}
	muted := r.spec().Muted
	if c != muted {
		t.Fatalf("broken color %+v want %+v", c, muted)
	}
	if _, ok := r.linkColor("a.md"); ok {
		t.Fatal("existing local link was muted")
	}
	if _, ok := r.linkColor("https://example.com"); ok {
		t.Fatal("external link was muted")
	}
}

func TestPreviewRefusesRejectedAndRemote(t *testing.T) {
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	if err := os.WriteFile(a, []byte("# A\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(dir, "tool.exe")
	if err := os.WriteFile(exe, []byte("not markdown"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: a, Persist: false})
	t.Cleanup(r.Close)
	if fill := r.previewLink("tool.exe"); fill == nil {
		t.Fatal("rejected preview returned the default tip")
	}
	if fill := r.previewLink("https://example.com/x.md"); fill != nil {
		t.Fatal("external preview should keep the default tip and fetch nothing")
	}
	if fill := r.previewLink(`\\host\share\a.md`); fill == nil {
		t.Fatal("UNC preview returned the default tip")
	}
	link := doc.Resolve(a, "tool.exe")
	if link.Kind != doc.KindRejected {
		t.Fatalf("tool.exe kind %v", link.Kind)
	}
}

func TestBacklinksInInfoPane(t *testing.T) {
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	b := filepath.Join(dir, "b.md")
	c := filepath.Join(dir, "c.md")
	if err := os.WriteFile(a, []byte("# Alpha\n\nfrom a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("# Beta\n\nsee [alpha](a.md) please\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(c, []byte("# Gamma\n\nsee [[a]] please\n"), 0o644); err != nil {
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
	if err := tt.Click("信息"); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		tt.Frame()
		r.ShowRead()
		tt.Frame()
		if tt.HasText("反向链接") && tt.HasText("b.md") && tt.HasText("c.md") {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if !tt.HasText("反向链接") || !tt.HasText("b.md") || !tt.HasText("c.md") {
		t.Fatalf("backlinks missing: %q", tt.Texts())
	}
	saveShot(t, tt, filepath.Join(t.TempDir(), "links-backlinks.png"))
	clickLink(t, tt, "b.md")
	if !tt.HasText("Beta") {
		t.Fatalf("backlink did not open: %q", tt.Texts())
	}
}

func TestWikiResolveGoesThroughDocResolve(t *testing.T) {
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	if err := os.WriteFile(a, []byte("see [[note]]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: a, Persist: false})
	t.Cleanup(r.Close)
	href, _, ok := r.wikiLink("note")
	if !ok {
		t.Fatal("wiki parse failed")
	}
	link := doc.Resolve(a, href)
	if link.Kind != doc.KindLocalDoc {
		t.Fatalf("wiki href %q kind %v", href, link.Kind)
	}
	if _, _, _, ok := parseWiki(""); ok {
		t.Fatal("empty wiki parsed")
	}
	unc, _, ok := r.wikiLink(`\\host\share\a`)
	if !ok {
		t.Fatal("UNC wiki parse failed")
	}
	if got := doc.Resolve(a, unc); got.Kind != doc.KindRejected {
		t.Fatalf("UNC wiki was not rejected: href %q %+v", unc, got)
	}
	slash, _, ok := r.wikiLink(`//host/share/a`)
	if !ok {
		t.Fatal("slash UNC wiki parse failed")
	}
	if got := doc.Resolve(a, slash); got.Kind != doc.KindRejected {
		t.Fatalf("slash UNC wiki was not rejected: href %q %+v", slash, got)
	}
	decoy := filepath.Join(dir, "host", "share", "a.md")
	if err := os.MkdirAll(filepath.Dir(decoy), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(decoy, []byte("# Decoy\n\nopened-unc-decoy\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if found := findWikiFile(dir, a, []string{decoy}, `\\host\share\a`); found != "" {
		t.Fatalf("UNC wiki resolved to local file %q", found)
	}
}

func TestMissingPathWikiStaysUnresolved(t *testing.T) {
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	root := t.TempDir()
	sub := filepath.Join(root, "sub")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	a := filepath.Join(sub, "a.md")
	if err := os.WriteFile(a, []byte("see [[notes/foo]] and [[notes/foo|别名]]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sub, "foo.md"), []byte("# Wrong\n\nopened-wrong-file\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: a, Persist: false})
	t.Cleanup(r.Close)
	r.OpenFolder(root)
	tt := ui.NewTester(r.View, 900, 640)
	t.Cleanup(tt.Close)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	joined := strings.Join(tt.Texts(), "\n")
	if !strings.Contains(joined, "[[notes/foo]]") || !strings.Contains(joined, "[[notes/foo|别名]]") {
		t.Fatalf("missing path wiki did not stay unresolved: %q", tt.Texts())
	}
	href, _, _ := r.wikiLink("notes/foo")
	if href != "" {
		t.Fatalf("missing path wiki href %q", href)
	}
	if filepath.Base(r.path.Peek()) != "a.md" {
		t.Fatalf("path changed to %q", r.path.Peek())
	}
}
