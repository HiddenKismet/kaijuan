package reader

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func detailsAnchorDoc(open bool, target string) string {
	var b strings.Builder
	b.WriteString("[go](#" + target + ")\n\n")
	for i := 0; i < 28; i++ {
		b.WriteString("pad paragraph\n\n")
	}
	if open {
		b.WriteString("<details open>\n")
	} else {
		b.WriteString("<details>\n")
	}
	b.WriteString("<summary>more</summary>\n\n")
	for i := 0; i < 18; i++ {
		b.WriteString("inside pad\n\n")
	}
	if target == "mark" {
		b.WriteString("<a id=\"mark\"></a>\n\narrived-mark\n\n")
	} else {
		b.WriteString("## Inner Head\n\narrived-inner\n\n")
	}
	b.WriteString("</details>\n")
	return b.String()
}

func openDetailsDoc(t *testing.T, src string) (*Reader, *ui.Tester) {
	t.Helper()
	dir := t.TempDir()
	p := filepath.Join(dir, "a.md")
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: p, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 1280, 800)
	t.Cleanup(tt.Close)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	return r, tt
}

func headingInView(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	at, ok := tt.Find(label)
	if !ok || at.Y < 0 || at.Y >= 800 {
		t.Fatalf("%q not in view: %v ok=%v texts=%q", label, at, ok, tt.Texts())
	}
}

func TestDetailsHeadingSlugScrolls(t *testing.T) {
	r, tt := openDetailsDoc(t, detailsAnchorDoc(true, "inner-head"))
	clickLink(t, tt, "go")
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if r.scroll.Y() <= 0 {
		t.Fatalf("details heading slug did not scroll: y=%v", r.scroll.Y())
	}
	headingInView(t, tt, "Inner Head")
	headingInView(t, tt, "arrived-inner")
}

func TestClosedDetailsHeadingSlugOpensAndScrolls(t *testing.T) {
	r, tt := openDetailsDoc(t, detailsAnchorDoc(false, "inner-head"))
	if tt.HasText("arrived-inner") {
		t.Fatalf("closed details already showed the heading: %q", tt.Texts())
	}
	clickLink(t, tt, "go")
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !tt.HasExactText("▾") {
		t.Fatalf("closed details stayed closed: %q", tt.Texts())
	}
	if r.scroll.Y() <= 0 {
		t.Fatalf("closed details heading slug did not scroll: y=%v", r.scroll.Y())
	}
	headingInView(t, tt, "Inner Head")
	headingInView(t, tt, "arrived-inner")
}

func TestOutlineScrollsToHeadingInsideDetails(t *testing.T) {
	r, tt := openDetailsDoc(t, detailsAnchorDoc(true, "inner-head"))
	tt.ClickAt(ui.Point{X: 1100, Y: 90})
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if r.scroll.Y() <= 0 {
		t.Fatalf("outline did not scroll to the details heading: y=%v", r.scroll.Y())
	}
	headingInView(t, tt, "arrived-inner")
}

func TestLinkInsideDetailsScrollsToOuterHeading(t *testing.T) {
	var b strings.Builder
	b.WriteString("<details open>\n<summary>more</summary>\n\n[go](#outer-head)\n\n</details>\n\n")
	for i := 0; i < 28; i++ {
		b.WriteString("pad paragraph\n\n")
	}
	b.WriteString("## Outer Head\n\narrived-outer\n")
	r, tt := openDetailsDoc(t, b.String())
	clickLink(t, tt, "go")
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if r.scroll.Y() <= 0 {
		t.Fatalf("link inside details did not scroll to the outer heading: y=%v", r.scroll.Y())
	}
	headingInView(t, tt, "Outer Head")
	headingInView(t, tt, "arrived-outer")
}

func nestedDetailsAnchorDoc(open bool) string {
	var b strings.Builder
	b.WriteString("[go](#deep-head)\n\n")
	for i := 0; i < 28; i++ {
		b.WriteString("pad paragraph\n\n")
	}
	tag := "<details>\n"
	if open {
		tag = "<details open>\n"
	}
	b.WriteString(tag)
	b.WriteString("<summary>outer</summary>\n\n")
	b.WriteString(tag)
	b.WriteString("<summary>inner</summary>\n\n")
	for i := 0; i < 12; i++ {
		b.WriteString("inside pad\n\n")
	}
	b.WriteString("## Deep Head\n\narrived-deep\n\n</details>\n\n</details>\n")
	return b.String()
}

func TestNestedDetailsHeadingSlugScrolls(t *testing.T) {
	r, tt := openDetailsDoc(t, nestedDetailsAnchorDoc(true))
	clickLink(t, tt, "go")
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if r.scroll.Y() <= 0 {
		t.Fatalf("nested details heading slug did not scroll: y=%v", r.scroll.Y())
	}
	headingInView(t, tt, "Deep Head")
	headingInView(t, tt, "arrived-deep")
}

func TestClosedNestedDetailsHeadingSlugOpensAndScrolls(t *testing.T) {
	r, tt := openDetailsDoc(t, nestedDetailsAnchorDoc(false))
	if tt.HasText("arrived-deep") {
		t.Fatalf("closed nested details already showed the heading: %q", tt.Texts())
	}
	clickLink(t, tt, "go")
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if r.scroll.Y() <= 0 {
		t.Fatalf("closed nested details heading slug did not scroll: y=%v", r.scroll.Y())
	}
	headingInView(t, tt, "Deep Head")
	headingInView(t, tt, "arrived-deep")
}

func TestOutlineScrollsToHeadingInsideNestedDetails(t *testing.T) {
	r, tt := openDetailsDoc(t, nestedDetailsAnchorDoc(true))
	if !tt.HasText("Deep Head") {
		t.Fatalf("outline did not list Deep Head: %q", tt.Texts())
	}
	tt.ClickAt(ui.Point{X: 1100, Y: 90})
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if r.scroll.Y() <= 0 {
		t.Fatalf("outline did not scroll to the nested details heading: y=%v", r.scroll.Y())
	}
	headingInView(t, tt, "arrived-deep")
}

func TestClosedDetailsHTMLIDOpensAndScrolls(t *testing.T) {
	r, tt := openDetailsDoc(t, detailsAnchorDoc(false, "mark"))
	clickLink(t, tt, "go")
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	if !tt.HasExactText("▾") {
		t.Fatalf("closed details stayed closed for the html id: %q", tt.Texts())
	}
	if r.scroll.Y() <= 0 {
		t.Fatalf("html id inside closed details did not scroll: y=%v", r.scroll.Y())
	}
	headingInView(t, tt, "arrived-mark")
}
