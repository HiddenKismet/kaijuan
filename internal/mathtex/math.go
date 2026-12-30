package mathtex

import (
	"context"
	_ "embed"
	"fmt"
	"os"
	"sync"

	"github.com/caelyreth/untie"
	"github.com/caelyreth/untie/display"
	"github.com/caelyreth/untie/font"
	"github.com/caelyreth/untie/geometry"
	"github.com/caelyreth/untie/render"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

//go:embed fonts/latinmodern-math.otf
var mathFont []byte

type Mode int

const (
	Inline Mode = iota
	Display
)

type Key struct {
	TeX  string
	Size float32
	Mode Mode
}

type Formula struct {
	Box       *display.Box
	Width     float32
	Ascent    float32
	Descent   float32
	InkLeft   float32
	InkTop    float32
	InkRight  float32
	InkBottom float32
	Err       string
	Source    string
}

type Renderer struct {
	mu    sync.Mutex
	eng   *untie.Renderer
	err   error
	cache map[Key]Formula
	order []Key
	limit int
}

func New() (*Renderer, error) {
	return &Renderer{cache: map[Key]Formula{}, limit: 256}, nil
}

func (r *Renderer) engine() (*untie.Renderer, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.eng != nil || r.err != nil {
		return r.eng, r.err
	}
	cfg := font.FontSetConfig{Math: font.FontFace{ID: "latinmodern-math", Bytes: mathFont}}
	if face, ok := cjkFallback(); ok {
		cfg.Fallbacks = []font.FontFace{face}
	}
	fonts, err := untie.LoadFontSet(cfg)
	if err != nil {
		r.err = err
		return nil, err
	}
	eng, err := untie.NewRenderer(fonts, untie.RendererOptions{CacheEntries: 256, Recovery: untie.RecoveryVisible})
	if err != nil {
		r.err = err
		return nil, err
	}
	r.eng = eng
	return r.eng, nil
}

func cjkFallback() (font.FontFace, bool) {
	for _, p := range []string{
		`C:\Windows\Fonts\msyh.ttc`,
		`C:\Windows\Fonts\simsun.ttc`,
	} {
		b, err := os.ReadFile(p)
		if err == nil && len(b) > 0 {
			return font.FontFace{ID: "cjk", Bytes: b, Index: 0}, true
		}
	}
	return font.FontFace{}, false
}

func (r *Renderer) Render(tex string, size float32, mode Mode, color style.Color) Formula {
	if size <= 0 {
		size = 16
	}
	key := Key{TeX: tex, Size: size, Mode: mode}
	r.mu.Lock()
	if f, ok := r.cache[key]; ok {
		r.mu.Unlock()
		return f
	}
	r.mu.Unlock()

	f := r.render(tex, size, mode)
	r.mu.Lock()
	if _, ok := r.cache[key]; !ok {
		if len(r.order) >= r.limit {
			old := r.order[0]
			r.order = r.order[1:]
			delete(r.cache, old)
		}
		r.cache[key] = f
		r.order = append(r.order, key)
	}
	r.mu.Unlock()
	return f
}

func (r *Renderer) render(tex string, size float32, mode Mode) (f Formula) {
	f.Source = tex
	defer func() {
		if rec := recover(); rec != nil {
			f = Formula{Source: tex, Err: fmt.Sprintf("公式渲染失败: %v", rec)}
		}
	}()
	eng, err := r.engine()
	if err != nil {
		return Formula{Source: tex, Err: err.Error()}
	}
	um := untie.Inline
	if mode == Display {
		um = untie.Display
	}
	res, err := eng.Render(context.Background(), tex, untie.RenderRequest{
		Mode:  um,
		Style: display.Style{Size: size},
	})
	if err != nil || res == nil || res.Box == nil {
		msg := "无法排版"
		if err != nil {
			msg = err.Error()
		}
		return Formula{Source: tex, Err: msg}
	}
	openFractions(res.Box, size, tex)
	left, top, right, bottom := inkOf(res.Box)
	return Formula{
		Box: res.Box, Width: res.Box.Width, Ascent: res.Box.Ascent, Descent: res.Box.Descent,
		InkLeft: left, InkTop: top, InkRight: right, InkBottom: bottom, Source: tex,
	}
}

func InlineSize(tex string, size float32) float32 {
	if size <= 0 {
		size = 16
	}
	for _, r := range tex {
		if r >= 0x2e80 {
			return size
		}
	}
	return size * latinMathScale()
}

func inkOf(box *display.Box) (left, top, right, bottom float32) {
	left, top, right, bottom = 0, -box.Ascent, box.Width, box.Descent
	_ = render.Walk(box, func(cmd render.Command) error {
		b := cmd.Bound
		if b.X < left {
			left = b.X
		}
		if b.Y < top {
			top = b.Y
		}
		if b.X+b.Width > right {
			right = b.X + b.Width
		}
		if b.Y+b.Height > bottom {
			bottom = b.Y + b.Height
		}
		return nil
	})
	return left, top, right, bottom
}

func (f Formula) LayoutAscent() float32 {
	if -f.InkTop > f.Ascent {
		return -f.InkTop
	}
	return f.Ascent
}

func (f Formula) LayoutDescent() float32 {
	if f.InkBottom > f.Descent {
		return f.InkBottom
	}
	return f.Descent
}

func (f Formula) LayoutWidth() (width, xoff float32) {
	xoff = 0
	if f.InkLeft < 0 {
		xoff = -f.InkLeft
	}
	width = f.Width + xoff
	if f.InkRight+xoff > width {
		width = f.InkRight + xoff
	}
	return width, xoff
}

func Paint(p *ui.Painter, box *display.Box, originX, baseline float32, ink style.Color) {
	if box == nil {
		return
	}
	_ = render.Walk(box, func(cmd render.Command) error {
		c := paintColor(cmd.Paint, ink)
		switch cmd.Kind {
		case render.CommandRule:
			p.Fill(snapRule(p, originX, baseline, cmd.Rect), c, 0)
		case render.CommandPath:
			path := &ui.Path{}
			for _, seg := range cmd.Path.Segments {
				switch seg.Op {
				case geometry.SegMoveTo:
					path.MoveTo(originX+cmd.At.X+seg.Points[0].X*cmd.Em, baseline+cmd.At.Y+seg.Points[0].Y*cmd.Em)
				case geometry.SegLineTo:
					path.LineTo(originX+cmd.At.X+seg.Points[0].X*cmd.Em, baseline+cmd.At.Y+seg.Points[0].Y*cmd.Em)
				case geometry.SegQuadTo:
					path.QuadTo(
						originX+cmd.At.X+seg.Points[0].X*cmd.Em, baseline+cmd.At.Y+seg.Points[0].Y*cmd.Em,
						originX+cmd.At.X+seg.Points[1].X*cmd.Em, baseline+cmd.At.Y+seg.Points[1].Y*cmd.Em,
					)
				case geometry.SegCubeTo:
					path.CubeTo(
						originX+cmd.At.X+seg.Points[0].X*cmd.Em, baseline+cmd.At.Y+seg.Points[0].Y*cmd.Em,
						originX+cmd.At.X+seg.Points[1].X*cmd.Em, baseline+cmd.At.Y+seg.Points[1].Y*cmd.Em,
						originX+cmd.At.X+seg.Points[2].X*cmd.Em, baseline+cmd.At.Y+seg.Points[2].Y*cmd.Em,
					)
				case geometry.SegClose:
					path.Close()
				}
			}
			p.FillPath(path, c)
		}
		return nil
	})
}

func paintColor(pt display.Paint, ink style.Color) style.Color {
	if pt.HasExplicit {
		return style.RGBA(pt.Explicit.R, pt.Explicit.G, pt.Explicit.B, float32(pt.Explicit.A)/255)
	}
	if pt.Role == display.RoleError {
		return style.Hex("#d1242f")
	}
	return ink
}
