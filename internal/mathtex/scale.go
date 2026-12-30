package mathtex

import (
	"math"
	"sync"

	"github.com/caelyreth/untie/geometry"
	"github.com/egoist/mygo/ui"

	"mdreader/internal/fonts"
)

var (
	scaleOnce sync.Once
	latinMul  float32 = 1.15
)

func latinMathScale() float32 {
	scaleOnce.Do(func() {
		latinMul = latinMathScaleOf(fonts.InterBytes(), mathFont)
	})
	return latinMul
}

func latinMathScaleOf(inter, math []byte) float32 {
	ix := xHeightFromOS2(inter)
	mx := xHeightFromOS2(math)
	if ix <= 0 || mx <= 0 {
		return 1.15
	}
	r := ix / mx
	if r < 1.1 {
		r = 1.1
	}
	if r > 1.2 {
		r = 1.2
	}
	return r
}

func xHeightFromOS2(b []byte) float32 {
	upem, sx, ok := os2Heights(b)
	if !ok || upem == 0 {
		return 0
	}
	return 100 * float32(sx) / float32(upem)
}

func snapRule(p *ui.Painter, originX, baseline float32, r geometry.Rect) ui.Rect {
	scale := p.Scale()
	if scale <= 0 {
		scale = 1
	}
	min := 1 / scale
	h := r.Height
	w := r.Width
	x := originX + r.X
	y := baseline + r.Y
	if h < min && w >= h {
		y -= (min - h) / 2
		h = min
	}
	if w < min && h > w {
		x -= (min - w) / 2
		w = min
	}
	return ui.Rect{X: snapPx(x, scale), Y: snapPx(y, scale), W: snapPx(w, scale), H: max(snapPx(h, scale), min)}
}

func snapPx(v, scale float32) float32 {
	return float32(math.Round(float64(v*scale))) / scale
}
