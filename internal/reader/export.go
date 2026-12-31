package reader

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mdreader/internal/mdview"
	"mdreader/internal/theme"
)

const (
	exportMaxHeight = 16384
	exportProbeH    = 480
	exportWait      = 15 * time.Second
	exportPad       = 48
	exportPadNarrow = 16
	exportBottomPad = 48
	exportMinWidth  = 320
	exportFallbackW = 800
)

type exportState struct {
	saveTo string
	last   string
	mu     sync.Mutex
	busy   bool
}

type exportJob struct {
	src    string
	theme  string
	dir    string
	saveTo string
	zoom   float32
	line   float32
	width  float32
	dark   bool
}

func newExport() *exportState { return &exportState{} }

func (r *Reader) exportCommands() []Command {
	return []Command{{
		ID:       "export",
		Label:    "导出为图片",
		Shortcut: "Ctrl+Shift+X",
		Mods:     ui.Cmd | ui.Shift,
		Key:      ui.KeyX,
		Run:      r.ExportShortcut,
	}}
}

func (r *Reader) fillExportMenu(m *ui.Menu) {
	m.Item("导出为图片").Trailing("Ctrl+Shift+X").OnClick(r.ExportPNG)
}

func (r *Reader) addExportMenu(m *ui.Menu, selection string) {
	if strings.TrimSpace(selection) == "" {
		return
	}
	m.Item("导出所选为图片").OnClick(r.ExportSelection)
}

func (r *Reader) ExportMenuItems() []*mygo.MenuItem {
	return []*mygo.MenuItem{{
		Label: "导出为图片",
		Click: func(*mygo.MenuItem, *mygo.Window) { r.ExportPNG() },
	}}
}

func (r *Reader) ExportPNG() {
	r.scheduleExport("", false)
}

func (r *Reader) ExportShortcut() {
	r.scheduleExport(r.currentSelection(), false)
}

func (r *Reader) ExportSelection() {
	r.scheduleExport(r.currentSelection(), true)
}

func (r *Reader) scheduleExport(selection string, selectionOnly bool) {
	if selectionOnly && strings.TrimSpace(selection) == "" {
		r.setErr("请先选中要导出的内容")
		return
	}
	job := r.snapshotExport(selection)
	if r.export != nil {
		r.export.mu.Lock()
		r.export.busy = true
		r.export.mu.Unlock()
	}
	go r.runExport(job)
}

func (r *Reader) snapshotExport(selection string) exportJob {
	src := r.source.Peek()
	if strings.TrimSpace(selection) != "" {
		src = selection
	}
	saveTo := ""
	if r.export != nil {
		saveTo = r.export.saveTo
	}
	themeName := r.theme.Peek()
	return exportJob{
		src:    src,
		theme:  themeName,
		dir:    r.imageDir(),
		saveTo: saveTo,
		zoom:   r.zoom.Peek(),
		line:   r.line.Peek(),
		width:  r.exportPageWidth(),
		dark:   theme.Parse(themeName) == theme.Dark,
	}
}

func (r *Reader) runExport(job exportJob) {
	if r.export != nil {
		defer func() {
			r.export.mu.Lock()
			r.export.busy = false
			r.export.mu.Unlock()
		}()
	}
	var img *image.RGBA
	var err error
	for i := 0; i < 12; i++ {
		img, err = r.renderExportJob(job)
		if err == nil || !exportRetry(err) {
			break
		}
		time.Sleep(40 * time.Millisecond)
	}
	r.finishExport(job, img, err)
}

func (r *Reader) exportBusy() bool {
	if r.export == nil {
		return false
	}
	r.export.mu.Lock()
	defer r.export.mu.Unlock()
	return r.export.busy
}

func exportRetry(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "尚未完成渲染") || strings.Contains(msg, "尚未加载完成")
}

func (r *Reader) finishExport(job exportJob, img *image.RGBA, err error) {
	if err == nil && job.saveTo != "" {
		if werr := writeExportPNG(job.saveTo, img); werr != nil {
			err = fmt.Errorf("无法保存图片：%s", werr.Error())
			img = nil
		} else if r.export != nil {
			r.export.last = job.saveTo
		}
	}
	done := func() {
		if err != nil {
			r.setErr(err.Error())
			return
		}
		if job.saveTo == "" {
			r.saveExportDialog(img)
			return
		}
		r.clearErr()
	}
	if r.post != nil {
		r.post(done)
		return
	}
	done()
}

func (r *Reader) currentSelection() string {
	if r.md == nil {
		return ""
	}
	return r.md.SelectedMarkdown()
}

func (r *Reader) saveExportDialog(img *image.RGBA) {
	name := "export.png"
	if p := r.path.Peek(); p != "" {
		name = strings.TrimSuffix(filepath.Base(p), filepath.Ext(p)) + ".png"
	}
	go func() {
		path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Parent:      r.win,
			Title:       "导出为图片",
			DefaultPath: name,
			Filters:     []mygo.FileFilter{{Name: "PNG 图片", Extensions: []string{"png"}}},
		})
		done := func() {
			if err != nil {
				r.setErr("无法保存图片：" + err.Error())
				return
			}
			if path == "" {
				return
			}
			if err := writeExportPNG(path, img); err != nil {
				r.setErr("无法保存图片：" + err.Error())
				return
			}
			r.clearErr()
		}
		if r.post != nil {
			r.post(done)
			return
		}
		done()
	}()
}

func writeExportPNG(path string, img image.Image) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil && filepath.Dir(path) != "." {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

func (r *Reader) renderExport(selection string) (*image.RGBA, error) {
	return r.renderExportJob(r.snapshotExport(selection))
}

func (r *Reader) renderExportJob(job exportJob) (img *image.RGBA, err error) {
	defer func() {
		if rec := recover(); rec != nil {
			img, err = nil, fmt.Errorf("文档尚未完成渲染，无法导出")
		}
	}()
	src := job.src
	if strings.TrimSpace(src) == "" {
		return nil, fmt.Errorf("没有打开的文档，无法导出")
	}
	width := job.width
	themeName := job.theme
	zoom := job.zoom
	line := job.line
	dir := job.dir
	dark := job.dark

	var pending atomic.Int32
	var doc *mdview.ViewElement
	text := ui.NewSignal(src)
	view := func() {
		spec := theme.Of(theme.Parse(themeName))
		pad := float32(exportPad)
		if width < 800 {
			pad = exportPadNarrow
		}
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(spec.Page), s.Align(s.Center)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(pad, pad, exportBottomPad, pad)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.MaxWidth(spec.FontSize*exportZoom(zoom)*theme.WideMeasure)).Children(func() {
					o := r.exportOptions(themeName, zoom, line, dir, &pending)
					doc = mdview.View(text, o)
				})
			})
		})
	}

	tt := ui.NewTesterWith(view, width, exportProbeH, ui.TesterOptions{Dark: dark})
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	if err := waitExport(tt, &pending, &doc); err != nil {
		return nil, err
	}
	need := exportContentHeight(doc, width)
	if need > exportMaxHeight {
		return nil, fmt.Errorf("文档过长，无法导出为单张图片（高度超过 %d 像素）", exportMaxHeight)
	}
	if need < 1 {
		need = 1
	}
	tt.Resize(width, need)
	if err := waitExport(tt, &pending, &doc); err != nil {
		return nil, err
	}
	need = exportContentHeight(doc, width)
	if need > exportMaxHeight {
		return nil, fmt.Errorf("文档过长，无法导出为单张图片（高度超过 %d 像素）", exportMaxHeight)
	}
	if int(need+0.5) > tt.Image().Bounds().Dy() {
		tt.Resize(width, need)
		if err := waitExport(tt, &pending, &doc); err != nil {
			return nil, err
		}
		need = exportContentHeight(doc, width)
		if need > exportMaxHeight {
			return nil, fmt.Errorf("文档过长，无法导出为单张图片（高度超过 %d 像素）", exportMaxHeight)
		}
	}
	img = tt.Image()
	return cropExport(img, need), nil
}

func exportZoom(z float32) float32 {
	if z <= 0 {
		return 1
	}
	return z
}

func (r *Reader) exportPageWidth() float32 {
	win := r.windowWidth()
	if win <= 0 {
		win = exportFallbackW
	}
	w := win
	if r.left.Peek() && win >= 720 {
		w -= 241
	}
	if r.right.Peek() && win >= 960 {
		w -= 261
	}
	if w < exportMinWidth {
		w = exportMinWidth
	}
	return w
}

func (r *Reader) exportOptions(themeName string, zoom, line float32, dir string, pending *atomic.Int32) *mdview.Options {
	spec := theme.Of(theme.Parse(themeName))
	md := *spec.Markdown
	md.FontSize = spec.FontSize * exportZoom(zoom)
	md.LineHeight = line
	o := r.makeOptions()
	o.Theme = &md
	o.OnLink = func(string) bool { return true }
	o.Menu = nil
	o.Anchor = nil
	o.OnLaidOut = nil
	o.LoadImage = func(raw string) (ui.ImageSource, error) {
		pending.Add(1)
		defer pending.Add(-1)
		return r.images.Load(raw, dir)
	}
	return o
}

func waitExport(tt *ui.Tester, pending *atomic.Int32, doc **mdview.ViewElement) error {
	deadline := time.Now().Add(exportWait)
	var lastH float32
	stable := 0
	for time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
		tt.Frame()
		h := float32(0)
		if doc != nil && *doc != nil {
			h = (*doc).Bounds().H
		}
		if pending.Load() == 0 && h > 0 && h == lastH {
			stable++
			if stable >= 4 {
				return nil
			}
		} else {
			stable = 0
		}
		lastH = h
	}
	if pending.Load() > 0 {
		return fmt.Errorf("图片尚未加载完成，无法导出")
	}
	return fmt.Errorf("文档尚未完成渲染，无法导出")
}

func exportContentHeight(doc *mdview.ViewElement, width float32) float32 {
	pad := float32(exportPad)
	if width < 800 {
		pad = exportPadNarrow
	}
	if doc == nil {
		return pad + exportBottomPad
	}
	b := doc.Bounds()
	h := b.Y + b.H + exportBottomPad
	if h < pad+exportBottomPad {
		h = pad + exportBottomPad
	}
	return h
}

func cropExport(img *image.RGBA, height float32) *image.RGBA {
	if img == nil {
		return image.NewRGBA(image.Rect(0, 0, 0, 0))
	}
	b := img.Bounds()
	h := int(height + 0.5)
	if h < 1 {
		h = 1
	}
	if h > b.Dy() {
		h = b.Dy()
	}
	if h == b.Dy() {
		out := image.NewRGBA(b)
		copy(out.Pix, img.Pix)
		return out
	}
	out := image.NewRGBA(image.Rect(0, 0, b.Dx(), h))
	for y := 0; y < h; y++ {
		copy(out.Pix[y*out.Stride:], img.Pix[y*img.Stride:y*img.Stride+b.Dx()*4])
	}
	return out
}
