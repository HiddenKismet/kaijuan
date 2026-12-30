package mathtex

import (
	"testing"

	"mdreader/internal/fonts"
)

func TestLatinMathScaleRange(t *testing.T) {
	ix := xHeightFromOS2(fonts.InterBytes())
	mx := xHeightFromOS2(mathFont)
	if ix <= 0 || mx <= 0 {
		t.Fatalf("x-height missing: inter %.2f math %.2f", ix, mx)
	}
	raw := ix / mx
	s := latinMathScale()
	t.Logf("latin math x-heights inter=%.2f math=%.2f ratio=%.3f scale=%.3f", ix, mx, raw, s)
	if raw < 1.25 || raw > 1.30 {
		t.Fatalf("x-height ratio %.3f, want about 1.27", raw)
	}
	if s != 1.2 {
		t.Fatalf("latin math scale %.3f, want 1.2 after clamp", s)
	}
}
