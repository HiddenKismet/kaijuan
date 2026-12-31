package mdview

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"
)

// imageEntry is an image loading or loaded, and the views showing it,
// which follow it. set tells that SetImage gave it, which a load still
// running doesn't replace. loading tells that LoadImage is fetching it.
// dead tells that the last waiting view removed it from Options.images.
type imageEntry struct {
	mu      sync.Mutex
	src     ui.ImageSource
	done    bool
	set     bool
	loading bool
	dead    bool
	next    int
	views   map[int]func(ui.ImageSource)
}

// tell has the views showing e show src. Call it without e.mu held.
func (e *imageEntry) tell(src ui.ImageSource) {
	e.mu.Lock()
	views := make([]func(ui.ImageSource), 0, len(e.views))
	for _, v := range e.views {
		views = append(views, v)
	}
	e.mu.Unlock()
	for _, v := range views {
		v(src)
	}
}

// SetImage gives the views that share o the image at url, decoded by the
// app, as one it fetched with its own authorization or keeps in a cache
// of its own: a view made after shows it at once, even without
// LoadImage, and one showing it or waiting for it shows it next. A load
// LoadImage started for url doesn't replace it when it ends. A nil src
// forgets the image, so that views made after load it again with
// LoadImage. An empty url does nothing. Safe from any goroutine.
func (o *Options) SetImage(url string, src ui.ImageSource) {
	if url == "" {
		return
	}
	if src == nil {
		o.images.Delete(url)
		return
	}
	for {
		v, ok := o.images.Load(url)
		if !ok {
			v, ok = o.images.LoadOrStore(url, &imageEntry{src: src, done: true, set: true})
			if !ok {
				return
			}
		}
		e := v.(*imageEntry)
		e.mu.Lock()
		if e.dead {
			e.mu.Unlock()
			continue
		}
		e.src, e.done, e.set = src, true, true
		e.mu.Unlock()
		e.tell(src)
		return
	}
}

// imageRef is an image of a paragraph of images.
type imageRef struct {
	dest, alt, title, href string
	pending                bool
}

// FileImages returns a LoadImage for the files of directory dir, which
// paths without a scheme are relative to: PNG, JPEG, GIF and SVG. Other
// addresses do not load.
func FileImages(dir string) func(url string) (ui.ImageSource, error) {
	return func(url string) (ui.ImageSource, error) {
		if strings.Contains(url, "://") || strings.HasPrefix(url, "data:") {
			return nil, os.ErrNotExist
		}
		path := strings.TrimPrefix(url, "file:")
		if !filepath.IsAbs(path) {
			path = filepath.Join(dir, filepath.FromSlash(path))
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		if strings.EqualFold(filepath.Ext(path), ".svg") {
			return ui.ParseSVG(data)
		}
		return ui.DecodeBitmap(data)
	}
}

// imageOf returns the image that inline k of in is.
func imageOf(in []parser.Inline, k int) imageRef {
	n := &in[k]
	return imageRef{dest: n.Dest, alt: parser.PlainText(in[k+1 : n.Next]), title: n.Title, pending: n.Pending}
}

func imageRefs(in []parser.Inline, from, to int, href string) []imageRef {
	var refs []imageRef
	for k := from; k < to; k = in[k].Next {
		if in[k].Kind == parser.Image {
			ref := imageOf(in, k)
			ref.href = href
			refs = append(refs, ref)
			continue
		}
		if in[k].Kind == parser.Link {
			refs = append(refs, imageRefs(in, k+1, in[k].Next, in[k].Dest)...)
			continue
		}
		if in[k].Kind == parser.Emphasis || in[k].Kind == parser.Strong || in[k].Kind == parser.Strikethrough {
			refs = append(refs, imageRefs(in, k+1, in[k].Next, href)...)
			continue
		}
		if in[k].Kind == parser.HTML {
			name, closing, _ := htmlTagName(in[k].Text)
			if name == "a" {
				if closing {
					href = ""
				} else {
					href = htmlAttr(in[k].Text, "href")
				}
				continue
			}
			if src, alt, ok := htmlImage(in[k].Text); ok {
				refs = append(refs, imageRef{dest: src, alt: alt, href: href})
			}
		}
	}
	return refs
}

// syncImages makes the images of a paragraph of images alone follow it.
func (st *viewState) syncImages(r *blockRow, j int) {
	in := st.doc.Inlines(j)
	refs := imageRefs(in, 0, len(in), "")
	if r.imgs == nil {
		r.imgs = ui.NewSignalFunc(refs, slices.Equal)
		return
	}
	r.imgs.Set(refs)
}

// image returns a signal of the image at url, nil until it loaded,
// loading it the first time.
func (st *viewState) image(c *ui.Context, url string) ui.Reader[ui.ImageSource] {
	o := st.o
	if url == "" {
		return ui.NewSignal[ui.ImageSource](nil)
	}
	var e *imageEntry
	var loaded bool
	for {
		v, ok := o.images.Load(url)
		if ok {
			loaded = true
		} else {
			v, loaded = o.images.LoadOrStore(url, &imageEntry{loading: o.LoadImage != nil})
		}
		e = v.(*imageEntry)
		e.mu.Lock()
		if !e.dead {
			break
		}
		e.mu.Unlock()
	}
	defer e.mu.Unlock()
	out := ui.NewSignal(e.src)
	alive := true
	if e.views == nil {
		e.views = map[int]func(ui.ImageSource){}
	}
	id := e.next
	e.next++
	e.views[id] = func(src ui.ImageSource) {
		c.Post(func() {
			if alive {
				out.Set(src)
			}
		})
	}
	ui.OnCleanup(func() {
		alive = false
		e.mu.Lock()
		delete(e.views, id)
		if len(e.views) == 0 && !e.done && !e.set && !e.loading {
			e.dead = true
			o.images.CompareAndDelete(url, e)
		}
		e.mu.Unlock()
	})
	if !loaded && !e.set && o.LoadImage != nil {
		load := o.LoadImage
		go func() {
			src, _ := load(url)
			e.mu.Lock()
			if e.set {
				// SetImage gave it meanwhile.
				e.mu.Unlock()
				return
			}
			e.src, e.done = src, true
			e.mu.Unlock()
			e.tell(src)
		}()
	}
	return out
}

// images makes a paragraph of images alone: each as large as it is, at
// most as wide as the view, its description showing until it loads.
func (st *viewState) images(c *ui.Context, r *blockRow) {
	th := &st.th
	label := l10nIn(c.Locale()).Image()
	show := func() {
		ui.For(r.imgs, func(ref imageRef) imageRef { return ref }, func(ref imageRef) {
			var src ui.Reader[ui.ImageSource]
			if !ref.pending {
				src = st.image(c, ref.dest)
			}
			box := ui.Box()
			if ref.href != "" {
				href := ref.href
				box.Style(style.Cursor(style.CursorPointer)).OnClick(func() { st.followDest(href) }).OnPointer(func(ev ui.PointerEvent) {
					if ev.Kind == ui.PointerRelease && ev.Button == 2 {
						st.followDestNewTab(href)
					}
				}).Label(ref.alt)
			} else if st.o.OnImage != nil && ref.dest != "" && !ref.pending {
				dest, alt := ref.dest, ref.alt
				box.Style(style.Cursor(style.CursorPointer)).OnClick(func() { st.o.OnImage(dest, alt) }).Label(ref.alt)
			}
			box.Children(func() {
				ui.Show(func() bool { return src != nil && src.Get() != nil }, func() {
					// It follows the image SetImage gives in its place.
					shown := func() ui.ImageSource {
						if v := src.Get(); v != nil {
							return v
						}
						return src.Peek()
					}
					img := ui.Image(shown).Fit(ui.Contain)
					img.Style(style.MaxWidth(style.Percent(100)), style.Radius(th.em(0.3)), style.Dynamic(func() style.Attr {
						if w, h := imageSize(shown()); w > 0 && h > 0 {
							// Narrowed to the view, it keeps its shape: its
							// height follows its width, as CSS's height: auto.
							return style.Of(style.Height(style.Auto), style.AspectRatio(w/h))
						}
						return style.Of()
					})).Label(ref.alt)
					if ref.title != "" {
						img.Tooltip(ref.title)
					}
				}, func() {
					text := ref.alt
					if text == "" {
						text = label
					}
					ui.Row().Style(style.Padding(th.em(0.5), th.em(0.75)), style.Radius(th.em(0.3)), style.Background(th.CodeBackground)).
						Role(ui.RoleImage).Label(ref.alt).Children(func() {
						st.noteImage(ui.Text(text).Style(style.TextColor(th.Muted), style.FontSize(th.em(0.875))), r, ref)
					})
				})
			})
		})
	}
	ui.Row().Style(style.Width(style.Fill), style.Gap(8), style.Align(style.Center), style.Justify(style.Center), style.Wrap(true)).Children(show)
}

// imageSize returns the size of an image's picture, 0 when not known.
func imageSize(src ui.ImageSource) (w, h float32) {
	switch s := src.(type) {
	case *ui.Bitmap:
		iw, ih := s.Size()
		return float32(iw), float32(ih)
	case *ui.SVG:
		return s.Size()
	}
	return 0, 0
}
