package reader

import "testing"

func TestHTMLBlockquoteKeepsACodeBlock(t *testing.T) {
	tt := openHTMLText(t, "<blockquote>\n<p>before</p>\n<pre><code>quoted code</code></pre>\n<p>after</p>\n</blockquote>\n")
	texts := tt.Texts()
	if containsText(texts, "quoted code after") {
		t.Fatalf("quoted code joined the following paragraph: %q", texts)
	}
	before, ok := tt.Find("before")
	if !ok {
		t.Fatalf("quote lost the paragraph before the code: %q", texts)
	}
	code, ok := tt.Find("quoted code")
	if !ok {
		t.Fatalf("quoted code missing: %q", texts)
	}
	after, ok := tt.Find("after")
	if !ok {
		t.Fatalf("quote lost the paragraph after the code: %q", texts)
	}
	if !(before.Y < code.Y && code.Y < after.Y) {
		t.Fatalf("quote did not keep the code between the paragraphs: before=%v code=%v after=%v", before, code, after)
	}
}
