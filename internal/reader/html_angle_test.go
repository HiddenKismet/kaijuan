package reader

import (
	"strings"
	"testing"
)

func TestHTMLAngleAutolinkStaysVisible(t *testing.T) {
	tt := openHTMLText(t, "<p>See <https://example.com> today.</p>\n\n<p><https://example.com/a?q=1></p>\n\n<p>Write <reader@example.com> today.</p>\n\n<p><a href=\"https://example.com\">shown</a> and <b>bold</b>.</p>\n\nSee <https://example.com/md> today.\n")
	joined := strings.Join(tt.Texts(), "\n")
	for _, want := range []string{
		"See https://example.com today.",
		"https://example.com/a?q=1",
		"Write reader@example.com today.",
		"shown",
		"bold",
		"See https://example.com/md today.",
	} {
		if !strings.Contains(joined, want) {
			t.Fatalf("missing %q: %q", want, tt.Texts())
		}
	}
	if strings.Contains(joined, `example\.com`) {
		t.Fatalf("URL showed a backslash: %q", tt.Texts())
	}
}
