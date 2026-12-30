package diagram

import (
	"testing"

	"github.com/imuxin/pele-go/token/preset"
)

func TestRenderFlowchartChinese(t *testing.T) {
	r := New()
	src := "flowchart LR\n    开始 --> 结束"
	got := r.Render(src, "light", preset.Light(), 640, 16)
	if got.Err != "" || got.Parsed == nil || got.Drawing == nil {
		t.Fatalf("%+v", got)
	}
	if got.Width <= 0 || got.Height <= 0 {
		t.Fatalf("size %v x %v", got.Width, got.Height)
	}
	again := r.Render(src, "light", preset.Light(), 640, 16)
	if again.Drawing != got.Drawing {
		t.Fatal("cache miss")
	}
}

func TestRenderBadSource(t *testing.T) {
	r := New()
	got := r.Render("not a diagram {{{", "light", preset.Light(), 640, 16)
	if got.Err == "" {
		t.Fatal("expected error")
	}
	if got.Source == "" {
		t.Fatal("source dropped")
	}
}
