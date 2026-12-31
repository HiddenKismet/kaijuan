package reader

import "testing"

func TestHTMLBlockquoteKeepsAHeading(t *testing.T) {
	tt := openHTMLText(t, "<blockquote>\n<h2>Quoted head</h2>\n<p>quoted body</p>\n</blockquote>\n")
	texts := tt.Texts()
	if containsText(texts, "Quoted head quoted body") {
		t.Fatalf("quoted heading joined the following paragraph: %q", texts)
	}
	head, ok := tt.Find("Quoted head")
	if !ok {
		t.Fatalf("quoted heading missing: %q", texts)
	}
	body, ok := tt.Find("quoted body")
	if !ok {
		t.Fatalf("paragraph after the quoted heading missing: %q", texts)
	}
	if head.Y >= body.Y {
		t.Fatalf("quoted heading did not stay above the paragraph: head=%v body=%v", head, body)
	}
	if head.H <= body.H {
		t.Fatalf("quoted heading did not paint larger than the paragraph: head=%v body=%v", head, body)
	}
}
