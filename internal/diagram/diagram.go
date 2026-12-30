package diagram

import (
	"fmt"
	"sync"

	"github.com/imuxin/pele-go"
	"github.com/imuxin/pele-go/scene"
	"github.com/imuxin/pele-go/token"
)

type Key struct {
	Source string
	Theme  string
	Width  float64
	Size   float64
}

type Result struct {
	Parsed  *pele.Diagram
	Drawing *scene.Drawing
	Width   float64
	Height  float64
	Err     string
	Source  string
}

type Renderer struct {
	mu    sync.Mutex
	cache map[Key]Result
	order []Key
	limit int
}

func New() *Renderer {
	return &Renderer{cache: map[Key]Result{}, limit: 64}
}

func (r *Renderer) Render(source, themeName string, th *token.Theme, width, fontSize float64) Result {
	key := Key{Source: source, Theme: themeName, Width: width, Size: fontSize}
	r.mu.Lock()
	if got, ok := r.cache[key]; ok {
		r.mu.Unlock()
		return got
	}
	r.mu.Unlock()
	got := render(source, th, width, fontSize)
	r.mu.Lock()
	if _, ok := r.cache[key]; !ok {
		if len(r.order) >= r.limit {
			old := r.order[0]
			r.order = r.order[1:]
			delete(r.cache, old)
		}
		r.cache[key] = got
		r.order = append(r.order, key)
	}
	r.mu.Unlock()
	return got
}

func render(source string, th *token.Theme, width, fontSize float64) (out Result) {
	out.Source = source
	defer func() {
		if rec := recover(); rec != nil {
			out = Result{Source: source, Err: fmt.Sprintf("图表渲染失败: %v", rec)}
		}
	}()
	opts := pele.Options{Theme: th, FontSize: fontSize, MaxWidth: width, FontFamily: "Inter, Microsoft YaHei"}
	parsed, err := pele.Parse(source, opts)
	if err != nil {
		return Result{Source: source, Err: err.Error()}
	}
	drawing, err := parsed.Layout(opts)
	if err != nil {
		return Result{Parsed: parsed, Source: source, Err: err.Error()}
	}
	return Result{Parsed: parsed, Drawing: &drawing, Width: drawing.Width, Height: drawing.Height, Source: source}
}
