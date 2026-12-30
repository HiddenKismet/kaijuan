package mathtex

import (
	"testing"

	"github.com/caelyreth/untie/display"
	"github.com/egoist/mygo/style"
)

func TestRenderInlineAndMatrix(t *testing.T) {
	r, err := New()
	if err != nil {
		t.Fatal(err)
	}
	ink := style.Hex("#333333")
	f := r.Render(`E = mc^2`, 16, Inline, ink)
	if f.Err != "" || f.Box == nil || f.Width <= 0 || f.Ascent <= 0 {
		t.Fatalf("inline %+v", f)
	}
	m := r.Render(`\begin{pmatrix} a & b \\ c & d \end{pmatrix}`, 16, Display, ink)
	if m.Err != "" || m.Box == nil || m.Width <= 0 || m.Ascent <= 0 {
		t.Fatalf("matrix %+v", m)
	}
	again := r.Render(`E = mc^2`, 16, Inline, ink)
	if again.Width != f.Width {
		t.Fatalf("cache width %v vs %v", again.Width, f.Width)
	}
}

func TestRenderErrorKeepsSource(t *testing.T) {
	r, err := New()
	if err != nil {
		t.Fatal(err)
	}
	f := r.Render(`\notacommand{`, 16, Inline, style.Hex("#333333"))
	if f.Source == "" {
		t.Fatal("missing source")
	}
}

func TestTextCJK(t *testing.T) {
	r, err := New()
	if err != nil {
		t.Fatal(err)
	}
	f := r.Render(`\text{你好}`, 16, Inline, style.Hex("#333333"))
	if f.Box == nil {
		t.Fatalf("cjk: %s", f.Err)
	}
	if f.Box.FontUsage.NeedsFallback() || !f.Box.FontUsage.UsesFallback() {
		t.Fatalf("fallback usage %+v", f.Box.FontUsage)
	}
	frac := r.Render(`\text{速度} = \frac{\text{路程}}{\text{时间}}`, 14, Inline, style.Hex("#333333"))
	if frac.Box == nil {
		t.Fatalf("frac: %s", frac.Err)
	}
	if gap := fractionGap(frac); gap < 2 {
		t.Fatalf("fraction gap %.2f", gap)
	}
	latin := r.Render(`\text{speed}`, 16, Inline, style.Hex("#333333"))
	if latin.Box == nil {
		t.Fatalf("latin: %s", latin.Err)
	}
	if latin.Box.FontUsage.UsesFallback() {
		t.Fatalf("latin text used fallback: %+v", latin.Box.FontUsage)
	}
}

func TestLatinFractionUnchanged(t *testing.T) {
	r, err := New()
	if err != nil {
		t.Fatal(err)
	}
	ink := style.Hex("#333333")
	latin := r.Render(`\frac{a}{b}`, 16, Inline, ink)
	if latin.Box == nil {
		t.Fatalf("latin: %s", latin.Err)
	}
	cjk := r.Render(`\frac{\text{路程}}{\text{时间}}`, 16, Inline, ink)
	if cjk.Box == nil {
		t.Fatalf("cjk: %s", cjk.Err)
	}
	lg, cg := fractionGap(latin), fractionGap(cjk)
	if lg <= 0 {
		t.Fatal("latin fraction bar missing")
	}
	if cg < lg+1 {
		t.Fatalf("CJK fraction gap %.2f should exceed Latin %.2f", cg, lg)
	}
	if latin.LayoutDescent() > 16*0.9 {
		t.Fatalf("latin fraction descent %.2f looks opened", latin.LayoutDescent())
	}
}

func fractionGap(f Formula) float32 {
	if f.Box == nil {
		return 0
	}
	best := float32(1e9)
	for i, rule := range f.Box.Items {
		if rule.Kind != display.ItemRule || rule.Rect.Width < rule.Rect.Height*4 {
			continue
		}
		bar := rule.Rect.Y + rule.Rect.Height
		for j, it := range f.Box.Items {
			if j == i || it.Bound.Height <= 0 {
				continue
			}
			if it.Bound.X+it.Bound.Width < rule.Rect.X || it.Bound.X > rule.Rect.X+rule.Rect.Width {
				continue
			}
			if it.Bound.Y >= bar-0.2 {
				if g := it.Bound.Y - bar; g < best {
					best = g
				}
			}
		}
	}
	if best > 1e8 {
		return 0
	}
	return best
}
