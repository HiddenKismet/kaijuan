package reader

import (
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"

	"mdreader/internal/doc"
	"mdreader/internal/mdview"
	"mdreader/internal/theme"
)

const (
	previewLimit = 64 << 10
	previewRunes = 800
)

type backlink struct {
	Path    string
	Name    string
	Snippet string
}

type linkState struct {
	mu     sync.Mutex
	gen    int
	stamp  string
	index  []string
	rev    *ui.Signal[int]
	backs  *ui.Signal[[]backlink]
	status *ui.Signal[string]
}

func (r *Reader) initLinks() {
	r.links = &linkState{
		rev:    ui.NewSignal(0),
		backs:  ui.NewSignalFunc([]backlink{}, nil),
		status: ui.NewSignal(""),
	}
}

func (r *Reader) linkRev() int {
	if r.links == nil || r.links.rev == nil {
		return 0
	}
	return r.links.rev.Get()
}

func (r *Reader) bindLinks(o *mdview.Options) {
	if o == nil {
		return
	}
	o.Preview = r.previewLink
	o.LinkColor = r.linkColor
	o.WikiLink = r.wikiLink
}

func (r *Reader) refreshLinks() {
	if r.links == nil {
		return
	}
	root, path, src := r.rootDir, r.path.Peek(), r.source.Peek()
	listed := listMarkdown(root)
	stamp := root + "\n" + path + "\n" + src + "\n" + folderStamp(listed)
	r.links.mu.Lock()
	if stamp == r.links.stamp {
		r.links.mu.Unlock()
		return
	}
	r.links.gen++
	gen := r.links.gen
	r.links.stamp = stamp
	r.links.mu.Unlock()

	run := func() {
		index := listed
		backs := collectBacklinks(root, path, index)
		apply := func() {
			if r.closed || r.links == nil {
				return
			}
			r.links.mu.Lock()
			if r.links.gen != gen {
				r.links.mu.Unlock()
				return
			}
			changed := !sameStrings(r.links.index, index)
			r.links.index = index
			r.links.mu.Unlock()
			r.links.backs.Set(backs)
			r.links.status.Set("")
			if changed {
				r.links.rev.Update(func(n int) int { return n + 1 })
			}
		}
		if r.post != nil {
			r.post(apply)
			return
		}
		apply()
	}
	if r.post != nil {
		r.links.status.Set("扫描中")
		go run()
		return
	}
	run()
}

func (r *Reader) wikiLink(raw string) (string, string, bool) {
	target, heading, alias, ok := parseWiki(raw)
	if !ok {
		return "", "", false
	}
	label := alias
	if label == "" {
		label = target
		if heading != "" {
			if label != "" {
				label += "#" + heading
			} else {
				label = heading
			}
		}
	}
	href := r.wikiHref(target, heading)
	base := ""
	if r.path != nil {
		base = r.path.Peek()
	}
	_ = doc.Resolve(base, href)
	return href, label, true
}

func (r *Reader) wikiHref(target, heading string) string {
	return wikiHref(r.rootDir, r.path.Peek(), r.wikiIndex(), target, heading)
}

func (r *Reader) wikiIndex() []string {
	if r.links == nil {
		return listMarkdown(r.rootDir)
	}
	r.links.mu.Lock()
	defer r.links.mu.Unlock()
	if len(r.links.index) > 0 {
		return append([]string{}, r.links.index...)
	}
	return listMarkdown(r.rootDir)
}

func parseWiki(raw string) (target, heading, alias string, ok bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" || strings.ContainsAny(raw, "\n\r") {
		return "", "", "", false
	}
	if i := strings.IndexByte(raw, '|'); i >= 0 {
		alias = strings.TrimSpace(raw[i+1:])
		raw = strings.TrimSpace(raw[:i])
	}
	if i := strings.IndexByte(raw, '#'); i >= 0 {
		heading = strings.TrimSpace(raw[i+1:])
		raw = strings.TrimSpace(raw[:i])
	}
	target = raw
	if target == "" && heading == "" {
		return "", "", "", false
	}
	return target, heading, alias, true
}

func wikiHref(root, from string, index []string, target, heading string) string {
	href := ""
	if target == "" {
		href = ""
	} else if networkWikiTarget(target) {
		href = target
		if !isMarkdown(target) {
			href = target + ".md"
		}
	} else if found := findWikiFile(root, from, index, target); found != "" {
		href = relHref(from, found)
	} else if strings.ContainsAny(target, `/\`) {
		href = unresolvedWikiPath(root, from, target)
	} else {
		name := target
		if name == "." || name == "" {
			name = "missing"
		}
		if !isMarkdown(name) {
			name += ".md"
		}
		href = filepath.ToSlash(name)
	}
	if heading != "" {
		frag := mdview.Slug(heading)
		if frag == "" {
			frag = heading
		}
		if href == "" {
			if target != "" && strings.ContainsAny(target, `/\`) {
				return ""
			}
			return "#" + frag
		}
		return href + "#" + frag
	}
	if href == "" {
		if target != "" && strings.ContainsAny(target, `/\`) {
			return ""
		}
		return target
	}
	return href
}

func networkWikiTarget(target string) bool {
	target = strings.TrimSpace(target)
	for _, cand := range []string{target, unescapeWikiTarget(target)} {
		s := strings.ReplaceAll(cand, "/", `\`)
		if strings.HasPrefix(s, `\\`) {
			return true
		}
	}
	return false
}

func unescapeWikiTarget(target string) string {
	d, err := url.PathUnescape(target)
	if err != nil {
		return target
	}
	return d
}

func unresolvedWikiPath(root, from, target string) string {
	if networkWikiTarget(target) {
		return ""
	}
	name := filepath.ToSlash(strings.TrimSpace(target))
	if name == "" || name == "." {
		return ""
	}
	if !isMarkdown(name) {
		name += ".md"
	}
	if root == "" && from != "" {
		root = filepath.Dir(from)
	}
	if root == "" {
		return name
	}
	abs := cleanPath(filepath.Join(root, filepath.FromSlash(name)))
	if insideRoot(root, abs) {
		return relHref(from, abs)
	}
	if from != "" {
		abs = cleanPath(filepath.Join(filepath.Dir(from), filepath.FromSlash(name)))
		if insideRoot(root, abs) {
			return relHref(from, abs)
		}
	}
	return ""
}

func findWikiFile(root, from string, index []string, target string) string {
	target = strings.TrimSpace(target)
	if target == "" || networkWikiTarget(target) {
		return ""
	}
	if root == "" && from != "" {
		root = filepath.Dir(from)
	}
	cands := wikiNames(target)
	if strings.ContainsAny(target, `/\`) {
		for _, base := range []string{root, filepath.Dir(from)} {
			if base == "" {
				continue
			}
			for _, name := range cands {
				p := cleanPath(filepath.Join(base, filepath.FromSlash(name)))
				if root != "" && !insideRoot(root, p) {
					continue
				}
				if fileExists(p) {
					return p
				}
			}
		}
		return ""
	}
	fromDir := ""
	if from != "" {
		fromDir = cleanPath(filepath.Dir(from))
	}
	var same, rest []string
	want := map[string]bool{}
	for _, name := range cands {
		want[strings.ToLower(filepath.Base(name))] = true
		if !isMarkdown(name) {
			want[strings.ToLower(name+".md")] = true
			want[strings.ToLower(name+".markdown")] = true
			want[strings.ToLower(name+".mdown")] = true
		}
	}
	for _, p := range index {
		base := strings.ToLower(filepath.Base(p))
		stem := strings.ToLower(strings.TrimSuffix(filepath.Base(p), filepath.Ext(p)))
		if !want[base] && stem != strings.ToLower(target) {
			continue
		}
		if root != "" && !insideRoot(root, p) {
			continue
		}
		if fromDir != "" && samePath(filepath.Dir(p), fromDir) {
			same = append(same, p)
			continue
		}
		rest = append(rest, p)
	}
	pick := same
	if len(pick) == 0 {
		pick = rest
	}
	if len(pick) == 0 {
		return ""
	}
	best := pick[0]
	for _, p := range pick[1:] {
		if wikiBetter(from, p, best) {
			best = p
		}
	}
	return best
}

func wikiBetter(from, a, b string) bool {
	ra, rb := relHref(from, a), relHref(from, b)
	if len(ra) != len(rb) {
		return len(ra) < len(rb)
	}
	return strings.ToLower(a) < strings.ToLower(b)
}

func wikiNames(target string) []string {
	target = filepath.ToSlash(target)
	if isMarkdown(target) {
		return []string{target}
	}
	return []string{target + ".md", target + ".markdown", target + ".mdown", target}
}

func relHref(from, path string) string {
	if from == "" {
		return filepath.ToSlash(path)
	}
	rel, err := filepath.Rel(filepath.Dir(from), path)
	if err != nil {
		return filepath.ToSlash(path)
	}
	return filepath.ToSlash(rel)
}

func (r *Reader) previewLink(dest string) func(tip ui.Element) {
	if label := mdview.FootnoteLabel(dest); label != "" {
		body := footnoteBody(r.source.Peek(), label)
		if body == "" {
			body = "没有这条脚注。"
		}
		return r.previewTip("脚注", body, r.path.Peek())
	}
	link := doc.Resolve(r.path.Peek(), dest)
	switch link.Kind {
	case doc.KindExternal:
		return nil
	case doc.KindRejected:
		return r.previewTip("无法预览", "这个链接被拒绝。", "")
	case doc.KindAnchor:
		src := previewSection(r.source.Peek(), link.Anchor)
		if src == "" {
			src = "当前文档是空的。"
		}
		return r.previewTip(filepath.Base(r.path.Peek()), src, r.path.Peek())
	case doc.KindLocalDoc:
		body, title, ok := r.readPreview(link)
		if !ok {
			return r.previewTip(title, body, "")
		}
		return r.previewTip(title, body, link.Path)
	default:
		return nil
	}
}

func (r *Reader) readPreview(link doc.Link) (body, title string, ok bool) {
	title = filepath.Base(link.Path)
	if title == "" {
		title = link.Dest
	}
	if _, err := os.Stat(link.Path); err != nil {
		return "找不到文件。", title, false
	}
	d, err := doc.Load(link.Path)
	if err != nil {
		return "无法读取文件。", title, false
	}
	src := d.Source
	if len(src) > previewLimit {
		cut := previewLimit
		for cut > 0 && !utf8.RuneStart(src[cut]) {
			cut--
		}
		src = src[:cut]
	}
	if link.Anchor != "" {
		src = previewSection(src, link.Anchor)
	} else {
		src = previewStart(src)
	}
	if strings.TrimSpace(src) == "" {
		src = "文档是空的。"
	}
	return src, title, true
}

func (r *Reader) previewTip(title, body, imageBase string) func(tip ui.Element) {
	return func(tip ui.Element) {
		spec := r.spec()
		tip.Style(s.Padding(12, 14), s.Radius(10), s.Background(spec.Page), s.BorderWidth(1), s.BorderColor(spec.Hairline),
			s.Width(320), s.MaxWidth(320), s.MaxHeight(240), s.Overflow(s.Clip), s.Gap(8))
		tip.Children(func() {
			ui.Text(title).Style(s.FontSize(theme.SizeUI), s.FontWeight(s.Bold), s.TextColor(spec.Text), s.LineHeight(1.35))
			mdview.View(body, r.previewOptions(imageBase))
		})
	}
}

func (r *Reader) previewOptions(imageBase string) *mdview.Options {
	spec := r.spec()
	md := *spec.Markdown
	md.FontSize = theme.SizeUI
	md.LineHeight = 1.45
	md.Measure = 0
	md.WideMeasure = 0
	dir := r.imageDir()
	if imageBase != "" {
		dir = filepath.Dir(imageBase)
	}
	o := &mdview.Options{
		Theme: &md,
		LoadImage: func(raw string) (ui.ImageSource, error) {
			if remoteImage(raw) {
				return nil, errPreviewRemote
			}
			return r.images.Load(raw, dir)
		},
		OnLink: func(string) bool { return true },
	}
	o.Extensions = parser.Default | parser.ExtDollarMath | parser.ExtFrontmatter
	return o
}

var errPreviewRemote = errString("预览不加载远程图片")

type errString string

func (e errString) Error() string { return string(e) }

func remoteImage(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return false
	}
	switch strings.ToLower(u.Scheme) {
	case "http", "https":
		return true
	}
	return false
}

func (r *Reader) linkColor(dest string) (mdview.Color, bool) {
	if dest == "" || mdview.FootnoteLabel(dest) != "" {
		return mdview.Color{}, false
	}
	link := doc.Resolve(r.path.Peek(), dest)
	switch link.Kind {
	case doc.KindLocalDoc:
		if _, err := os.Stat(link.Path); err != nil {
			return r.spec().Muted, true
		}
	case doc.KindRejected:
		if localLooking(dest) {
			return r.spec().Muted, true
		}
	}
	return mdview.Color{}, false
}

func localLooking(dest string) bool {
	dest = strings.TrimSpace(dest)
	if dest == "" || strings.HasPrefix(dest, "#") {
		return false
	}
	if strings.Contains(dest, "://") || strings.HasPrefix(strings.ToLower(dest), "mailto:") {
		return false
	}
	return true
}

func (r *Reader) backlinksPane() {
	ui.Column().Style(s.Gap(8), s.Width(s.Fill)).Children(func() {
		ui.Text("反向链接").Style(s.FontSize(theme.SizeCaption), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.35))
		ui.Show(func() bool {
			return r.links != nil && r.links.status.Get() == "扫描中" && len(r.links.backs.Get()) == 0
		}, func() {
			ui.Text("正在查找引用…").Style(s.FontSize(theme.SizeCaption), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.35))
		})
		ui.Show(func() bool {
			if r.path.Get() == "" {
				return true
			}
			if r.links == nil {
				return true
			}
			return r.links.status.Get() != "扫描中" && len(r.links.backs.Get()) == 0
		}, func() {
			ui.Text("没有反向链接").Style(s.FontSize(theme.SizeCaption), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.35))
		})
		ui.For(func() []backlink {
			if r.links == nil {
				return nil
			}
			return r.links.backs.Get()
		}, func(b backlink) string { return b.Path }, func(b backlink) {
			item := b
			ui.Box().
				Style(s.Width(s.Fill), s.Padding(5, 8), s.Radius(6), s.Cursor(s.CursorPointer),
					s.Hover(s.Background(s.Palette.SurfaceHover)), hoverMotion()).
				OnClick(func() { r.Open(item.Path, false) }).
				Label(item.Name).
				Children(func() {
					ui.Column().Style(s.Gap(2), s.Width(s.Fill)).Children(func() {
						ui.Text(item.Name).Style(s.FontSize(theme.SizeUI), s.SingleLine(true), s.LineHeight(1.35))
						if item.Snippet != "" {
							ui.Text(item.Snippet).Style(s.FontSize(theme.SizeCaption), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.LineHeight(1.35))
						}
					})
				})
		})
	})
}

func previewStart(src string) string {
	src = stripFrontmatter(src)
	return clipRunes(strings.TrimSpace(src), 400)
}

func previewSection(src, anchor string) string {
	src = stripFrontmatter(src)
	if anchor == "" {
		return previewStart(src)
	}
	d := parser.New(parser.Default | parser.ExtFrontmatter)
	d.Set(src)
	start := mdview.HeadingBlock(d, anchor)
	if start < 0 {
		return previewStart(src)
	}
	level := d.Block(start).Level
	end := len(src)
	for i := start + 1; i < d.Len(); i++ {
		b := d.Block(i)
		if b.Kind == parser.Heading && b.Level <= level && b.Parent == 0 {
			end = b.Start
			break
		}
	}
	if start >= 0 && d.Block(start).Start < len(src) {
		return clipRunes(strings.TrimSpace(src[d.Block(start).Start:end]), previewRunes)
	}
	return previewStart(src)
}

func footnoteBody(src, label string) string {
	d := parser.New(parser.Default)
	d.Set(src)
	i, ok := d.Footnote(label)
	if !ok {
		return ""
	}
	b := d.Block(i)
	if b.Start >= b.End || b.End > len(src) {
		return ""
	}
	body := src[b.Start:b.End]
	if _, rest, found := strings.Cut(body, ":"); found {
		body = rest
	}
	return clipRunes(strings.TrimSpace(body), previewRunes)
}

func stripFrontmatter(src string) string {
	if !strings.HasPrefix(src, "---\n") && !strings.HasPrefix(src, "---\r\n") {
		return src
	}
	rest := src[3:]
	if strings.HasPrefix(rest, "\r\n") {
		rest = rest[2:]
	} else if strings.HasPrefix(rest, "\n") {
		rest = rest[1:]
	}
	if i := strings.Index(rest, "\n---"); i >= 0 {
		rest = rest[i+4:]
		rest = strings.TrimPrefix(rest, "\r")
		rest = strings.TrimPrefix(rest, "\n")
		return rest
	}
	return src
}

func clipRunes(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	i := 0
	for n > 0 && i < len(s) {
		_, w := utf8.DecodeRuneInString(s[i:])
		i += w
		n--
	}
	return strings.TrimSpace(s[:i]) + "…"
}

func folderStamp(paths []string) string {
	var b strings.Builder
	for _, p := range paths {
		b.WriteString(p)
		if info, err := os.Stat(p); err == nil {
			b.WriteByte('\t')
			b.WriteString(info.ModTime().UTC().Format(time.RFC3339Nano))
			b.WriteByte('\t')
			b.WriteString(strconv.FormatInt(info.Size(), 10))
		}
		b.WriteByte('\n')
	}
	return b.String()
}

func listMarkdown(root string) []string {
	root = cleanPath(root)
	if root == "" {
		return nil
	}
	var out []string
	var walk func(dir string)
	walk = func(dir string) {
		ents, err := os.ReadDir(dir)
		if err != nil {
			return
		}
		for _, e := range ents {
			name := e.Name()
			if strings.HasPrefix(name, ".") {
				continue
			}
			full := cleanPath(filepath.Join(dir, name))
			if e.IsDir() {
				if insideRoot(root, full) {
					walk(full)
				}
				continue
			}
			if isMarkdown(name) {
				out = append(out, full)
			}
		}
	}
	walk(root)
	return out
}

func collectBacklinks(root, current string, index []string) []backlink {
	if current == "" {
		return nil
	}
	var out []backlink
	for _, path := range index {
		if samePath(path, current) {
			continue
		}
		d, err := doc.Load(path)
		if err != nil {
			continue
		}
		if !fileLinksTo(path, d.Source, current, root, index) {
			continue
		}
		out = append(out, backlink{
			Path:    path,
			Name:    filepath.Base(path),
			Snippet: linkSnippet(d.Source, current, path, root, index),
		})
	}
	return out
}

func fileLinksTo(from, src, current, root string, index []string) bool {
	for _, href := range hrefsIn(src, from, root, index) {
		link := doc.Resolve(from, href)
		if link.Kind == doc.KindLocalDoc && samePath(link.Path, current) {
			return true
		}
	}
	return false
}

func hrefsIn(src, from, root string, index []string) []string {
	d := parser.New(parser.Default)
	d.Set(src)
	var out []string
	for i := 1; i < d.Len(); i++ {
		in := d.Inlines(i)
		for k := 0; k < len(in); k++ {
			n := in[k]
			switch n.Kind {
			case parser.Link:
				if n.Dest != "" {
					out = append(out, n.Dest)
				}
			case parser.Text:
				out = append(out, wikiHrefs(n.Text, from, root, index)...)
			case parser.HTML:
				if href := htmlHref(n.Text); href != "" {
					out = append(out, href)
				}
			}
		}
		if d.Block(i).Kind == parser.HTMLBlock {
			out = append(out, htmlHrefs(d.Lines(i))...)
		}
	}
	return out
}

func wikiHrefs(text, from, root string, index []string) []string {
	var out []string
	for i := 0; i < len(text); {
		j := strings.Index(text[i:], "[[")
		if j < 0 {
			return out
		}
		j += i
		k := strings.Index(text[j+2:], "]]")
		if k < 0 {
			return out
		}
		raw := text[j+2 : j+2+k]
		if target, heading, _, ok := parseWiki(raw); ok {
			out = append(out, wikiHref(root, from, index, target, heading))
		}
		i = j + 4 + k
	}
	return out
}

func htmlHref(tag string) string {
	low := strings.ToLower(tag)
	if !strings.Contains(low, "<a") {
		return ""
	}
	for _, key := range []string{`href="`, `href='`} {
		i := strings.Index(strings.ToLower(tag), key)
		if i < 0 {
			continue
		}
		rest := tag[i+len(key):]
		q := key[len(key)-1]
		j := strings.IndexByte(rest, q)
		if j < 0 {
			return ""
		}
		return rest[:j]
	}
	return ""
}

func htmlHrefs(src string) []string {
	var out []string
	rest := src
	for {
		i := strings.Index(strings.ToLower(rest), "<a")
		if i < 0 {
			return out
		}
		rest = rest[i:]
		end := strings.IndexByte(rest, '>')
		if end < 0 {
			return out
		}
		if href := htmlHref(rest[:end+1]); href != "" {
			out = append(out, href)
		}
		rest = rest[end+1:]
	}
}

func linkSnippet(src, current, from, root string, index []string) string {
	for _, line := range strings.Split(src, "\n") {
		trim := strings.TrimSpace(line)
		if trim == "" {
			continue
		}
		for _, href := range hrefsIn(line+"\n", from, root, index) {
			link := doc.Resolve(from, href)
			if link.Kind == doc.KindLocalDoc && samePath(link.Path, current) {
				return clipRunes(trim, 80)
			}
		}
	}
	return ""
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func sameStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
