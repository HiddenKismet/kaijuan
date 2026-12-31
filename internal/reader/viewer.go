package reader

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	peletheme "github.com/imuxin/pele-go/theme"
	"github.com/imuxin/pele-go/token"
	peleui "github.com/imuxin/pele-go/ui"

	"mdreader/internal/theme"
)

type viewerKind uint8

const (
	viewerClosed viewerKind = iota
	viewerPic
	viewerChart
)

type viewerContent struct {
	kind  viewerKind
	src   string
	label string
	pic   ui.ImageSource
	w, h  float32
}

type viewerState struct {
	content viewerContent
	scale   float32
	x, y    float32
}

func (v viewerState) open() bool {
	return v.content.kind != viewerClosed
}

func (r *Reader) viewerOpen() bool {
	return r.viewer != nil && r.viewer.Peek().open()
}

func (r *Reader) closeViewer() bool {
	if !r.viewerOpen() {
		return false
	}
	r.viewer.Set(viewerState{})
	return true
}

func (r *Reader) openViewerImage(dest, alt string) {
	if dest == "" {
		return
	}
	pic, err := r.images.Load(dest, r.imageDir())
	if err != nil || pic == nil {
		return
	}
	w, h := ui.ImageSize(pic)
	if w <= 0 || h <= 0 {
		w, h = 40, 20
	}
	r.showViewer(viewerContent{kind: viewerPic, src: dest, label: alt, pic: pic, w: w, h: h})
}

func (r *Reader) openViewerDiagram(src string) {
	if src == "" {
		return
	}
	spec := r.spec()
	avail := r.viewerViewSize()
	got := r.diagram.Render(src, string(spec.Name), spec.Diagram, float64(avail[0]), float64(spec.FontSize))
	if got.Err != "" || got.Parsed == nil || got.Width <= 0 || got.Height <= 0 {
		return
	}
	r.showViewer(viewerContent{kind: viewerChart, src: src, label: "图表", w: float32(got.Width), h: float32(got.Height)})
}

func (r *Reader) showViewer(c viewerContent) {
	vw, vh := r.viewerViewSize()[0], r.viewerViewSize()[1]
	r.viewer.Set(viewerState{content: c, scale: fitViewerScale(c.w, c.h, vw, vh)})
}

func (r *Reader) viewerViewSize() [2]float32 {
	w, h := float32(900), float32(640)
	if r.viewW != nil {
		if got := r.viewW.Peek(); got > 0 {
			w = got
		}
	}
	if r.win != nil {
		ww, hh := r.win.Size()
		if ww > 0 {
			w = float32(ww)
		}
		if hh > 0 {
			h = float32(hh)
		}
	}
	return [2]float32{w, h}
}

func fitViewerScale(cw, ch, vw, vh float32) float32 {
	if cw <= 0 || ch <= 0 {
		return 1
	}
	aw, ah := vw-64, vh-96
	if aw < 32 {
		aw = 32
	}
	if ah < 32 {
		ah = 32
	}
	sx, sy := aw/cw, ah/ch
	if sy < sx {
		return sy
	}
	return sx
}

func clampViewerScale(z float32) float32 {
	if z < 0.1 {
		return 0.1
	}
	if z > 64 {
		return 64
	}
	return z
}

func zoomViewerAt(st viewerState, factor, px, py, vw, vh float32) viewerState {
	if !st.open() || factor <= 0 {
		return st
	}
	next := clampViewerScale(st.scale * factor)
	if next == st.scale {
		return st
	}
	cx, cy := vw/2, vh/2
	lx := (px - cx - st.x) / st.scale
	ly := (py - cy - st.y) / st.scale
	st.scale = next
	st.x = px - cx - lx*next
	st.y = py - cy - ly*next
	return st
}

func (r *Reader) zoomViewer(factor float32) bool {
	if !r.viewerOpen() {
		return false
	}
	st := r.viewer.Peek()
	vw, vh := r.viewerViewSize()[0], r.viewerViewSize()[1]
	r.viewer.Set(zoomViewerAt(st, factor, vw/2, vh/2, vw, vh))
	return true
}

func (r *Reader) resetViewer() {
	if !r.viewerOpen() {
		return
	}
	st := r.viewer.Peek()
	vw, vh := r.viewerViewSize()[0], r.viewerViewSize()[1]
	st.scale = fitViewerScale(st.content.w, st.content.h, vw, vh)
	st.x, st.y = 0, 0
	r.viewer.Set(st)
}

func (r *Reader) viewerTakesScroll(ev ui.ScrollEvent) bool {
	if !r.viewerOpen() {
		return false
	}
	_, dy := ev.Distance()
	if dy == 0 {
		return true
	}
	st := r.viewer.Peek()
	vw, vh := r.viewerViewSize()[0], r.viewerViewSize()[1]
	factor := float32(1.1)
	if dy > 0 {
		factor = 1 / 1.1
	}
	px, py := ev.X, ev.Y
	if px == 0 && py == 0 {
		px, py = vw/2, vh/2
	}
	r.viewer.Set(zoomViewerAt(st, factor, px, py, vw, vh))
	return true
}

func (r *Reader) armDiagramTap(el ui.Element, src string) {
	srcCopy := src
	el.Style(s.Cursor(s.CursorPointer)).OnClick(func() { r.openViewerDiagram(srcCopy) })
}

func (r *Reader) viewerLayer() {
	ui.Show(func() bool { return r.viewer.Get().open() }, func() {
		ui.Overlay(func() {
			r.viewerPane()
		})
	})
}

func (r *Reader) viewerPane() {
	spec := r.spec()
	drag := ui.NewSignal(false)
	last := ui.NewSignal([2]float32{})
	moved := ui.NewSignal(false)
	stage := ui.Box().
		Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0),
			s.Background(s.RGBA(18, 18, 20, 1)), s.Overflow(s.Clip),
			s.Dynamic(func() s.Attr {
				if drag.Get() {
					return s.Cursor(s.CursorGrabbing)
				}
				return s.Cursor(s.CursorGrab)
			})).
		Focusable().
		AutoFocus(ui.FocusOptions{PreventScroll: true}).
		OnScroll(func(ev ui.ScrollEvent) bool {
			return r.viewerTakesScroll(ev)
		}).
		OnPointer(func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				if ev.Button != 0 {
					return
				}
				drag.Set(true)
				moved.Set(false)
				last.Set([2]float32{ev.X, ev.Y})
			case ui.PointerMove:
				if !drag.Peek() {
					return
				}
				prev := last.Peek()
				dx, dy := ev.X-prev[0], ev.Y-prev[1]
				if dx != 0 || dy != 0 {
					moved.Set(true)
				}
				st := r.viewer.Peek()
				st.x += dx
				st.y += dy
				r.viewer.Set(st)
				last.Set([2]float32{ev.X, ev.Y})
			case ui.PointerRelease, ui.PointerCancel:
				wasDrag := moved.Peek()
				drag.Set(false)
				if ev.Kind == ui.PointerRelease && !wasDrag && ev.Button == 0 {
					r.viewerClick(ev.X, ev.Y)
				}
			}
		}).
		DragAxis()
	stage.Children(func() {
		ui.Dynamic(func() {
			st := r.viewer.Get()
			if !st.open() {
				return
			}
			vw := ui.Current().Size().Get().Width
			vh := ui.Current().Size().Get().Height
			if vw <= 0 {
				vw, vh = r.viewerViewSize()[0], r.viewerViewSize()[1]
			}
			w, h := st.content.w*st.scale, st.content.h*st.scale
			left := (vw-w)/2 + st.x
			top := (vh-h)/2 + st.y
			switch st.content.kind {
			case viewerPic:
				pic := st.content.pic
				ui.Image(func() ui.ImageSource { return pic }).Fit(ui.FillBox).Style(
					s.Position(s.Absolute), s.Left(left), s.Top(top), s.Width(w), s.Height(h),
				).Label(st.content.label)
			case viewerChart:
				r.paintViewerChart(st, left, top, w, h)
			}
		})
		ui.Row().Style(s.Position(s.Absolute), s.Top(12), s.Right(12), s.Gap(8), s.Align(s.Center),
			s.Padding(6, 8), s.Radius(10), s.Background(spec.Page), s.BorderWidth(1), s.BorderColor(spec.Hairline)).
			Children(func() {
				ui.Text(func() string {
					return fmt.Sprintf("%d\u00a0%%", int(r.viewer.Get().scale*100+0.5))
				}).Style(s.FontSize(theme.SizeCaption), s.TextColor(spec.Muted), s.FontFeatures("tnum"), s.LineHeight(1.35), s.Padding(0, 6))
				r.viewerButton("重置", r.resetViewer)
				r.viewerButton("关闭", func() { r.closeViewer() })
			})
	})
}

func (r *Reader) paintViewerChart(st viewerState, left, top, w, h float32) {
	spec := r.spec()
	got := r.diagram.Render(st.content.src, string(spec.Name), spec.Diagram, float64(st.content.w), float64(spec.FontSize))
	if got.Parsed == nil {
		return
	}
	props := peleui.DiagramProps{Width: w, Height: h, LayoutWidth: float64(st.content.w), Label: "图表"}
	if got.Drawing != nil {
		props.Drawing = got.Drawing
	}
	ui.Box().Style(s.Position(s.Absolute), s.Left(left), s.Top(top), s.Width(w), s.Height(h)).Children(func() {
		peletheme.ScopedFunc(func() *token.Theme { return spec.Diagram }, func() {
			peleui.Diagram(got.Parsed, props)
		})
	})
}

func (r *Reader) viewerClick(x, y float32) {
	st := r.viewer.Peek()
	if !st.open() {
		return
	}
	vw, vh := r.viewerViewSize()[0], r.viewerViewSize()[1]
	if sz := ui.Current().Size().Peek(); sz.Width > 0 {
		vw, vh = sz.Width, sz.Height
	}
	w, h := st.content.w*st.scale, st.content.h*st.scale
	left := (vw-w)/2 + st.x
	top := (vh-h)/2 + st.y
	if x >= left && x <= left+w && y >= top && y <= top+h {
		return
	}
	if y < 52 && x > vw-220 {
		return
	}
	r.closeViewer()
}

func (r *Reader) viewerButton(label string, click func()) {
	spec := r.spec()
	ui.Box().
		Style(s.Padding(4, 10), s.Radius(6), s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Palette.SurfaceHover))).
		OnClick(click).
		OnPointer(func(ui.PointerEvent) {}).
		Label(label).
		Children(func() {
			ui.Text(label).Style(s.FontSize(theme.SizeUI), s.TextColor(spec.Text), s.LineHeight(1.35))
		})
}
