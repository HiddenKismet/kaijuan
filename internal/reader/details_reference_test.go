package reader

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestDetailsResolvesFootnoteAndReference(t *testing.T) {
	src := "Outside see[^1] and [shown][ref].\n\n<details open>\n<summary>more</summary>\n\nInside see[^1] and [shown][ref].\n\n</details>\n\n[^1]: arrived-footnote\n\n[ref]: https://example.com\n"
	_, tt := openDetailsDoc(t, src)
	if tt.HasText("[^1]") || tt.HasText("[shown][ref]") {
		t.Fatalf("details left a reference unresolved: %q", tt.Texts())
	}
	if !tt.HasText("Inside see") || !tt.HasText("shown") {
		t.Fatalf("details did not show the resolved reference: %q", tt.Texts())
	}
}

func TestFootnoteDefinedInsideDetailsKeepsItsBody(t *testing.T) {
	src := "Outside see[^1].\n\n<details open>\n<summary>more</summary>\n\n[^1]: arrived-inside\n\n</details>\n"
	_, tt := openDetailsDoc(t, src)
	if !tt.HasText("arrived-inside") {
		t.Fatalf("footnote body defined inside details disappeared: %q", tt.Texts())
	}
	if n := strings.Count(strings.Join(tt.Texts(), "\n"), "arrived-inside"); n != 1 {
		t.Fatalf("footnote body showed %d times: %q", n, tt.Texts())
	}
}

func TestDetailsFootnoteClickReachesTheNote(t *testing.T) {
	var b strings.Builder
	b.WriteString("<details open>\n<summary>more</summary>\n\nInside see[^1]\n\n</details>\n\n")
	for i := 0; i < 28; i++ {
		b.WriteString("pad paragraph\n\n")
	}
	b.WriteString("[^1]: arrived-footnote\n")
	r, tt := openDetailsDoc(t, b.String())
	mark, ok := tt.Find("[1]")
	if !ok {
		t.Fatalf("details footnote marker missing: %q", tt.Texts())
	}
	tt.ClickAt(ui.Point{X: mark.X + 2, Y: mark.Y + mark.H/2})
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	at, ok := tt.Find("arrived-footnote")
	if !ok || at.Y < 0 || at.Y >= 800 {
		t.Fatalf("details footnote click did not reach the note: y=%v at=%v ok=%v", r.scroll.Y(), at, ok)
	}
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	back, ok := tt.Find("↩")
	if !ok {
		t.Fatalf("footnote return link missing: %q", tt.Texts())
	}
	tt.ClickAt(ui.Point{X: back.X + back.W/2, Y: back.Y + back.H/2})
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	r.ShowRead()
	tt.Frame()
	ref, ok := tt.Find("Inside see")
	if !ok || ref.Y < 0 || ref.Y >= 800 {
		t.Fatalf("footnote return did not reach the details reference: y=%v at=%v ok=%v", r.scroll.Y(), ref, ok)
	}
}
