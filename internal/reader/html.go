package reader

import (
	"strconv"
	"strings"
	"sync/atomic"
	"unicode"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"mdreader/internal/mdview"
	"mdreader/internal/theme"
)

type htmlEnv struct {
	spec    theme.Spec
	zoom    float32
	dir     string
	breaks  bool
	pending *atomic.Int32
	options func() *mdview.Options
}

func (r *Reader) renderHTML(raw string) {
	r.renderHTMLWith(raw, htmlEnv{
		spec:    r.spec(),
		zoom:    r.zoomOr1(),
		dir:     r.imageDir(),
		breaks:  r.look != nil && r.look.breaks.Peek(),
		options: r.htmlOptions,
	})
}

func (r *Reader) renderHTMLWith(raw string, env htmlEnv) {
	raw = keepAngleAutolinks(raw)
	nodes, err := html.ParseFragment(strings.NewReader(raw), &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div})
	if err != nil || len(nodes) == 0 {
		return
	}
	center := false
	for _, n := range nodes {
		if n.Type == html.ElementNode && strings.EqualFold(attrOf(n, "align"), "center") {
			center = true
		}
	}
	gap := env.spec.FontSize * exportZoom(env.zoom)
	show := func() { r.emitHTML(nodes, center, env) }
	if center {
		ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(gap), s.TextAlign(s.Center)).Children(show)
		return
	}
	ui.Column().Style(s.Width(s.Fill), s.Gap(gap)).Children(show)
}

func (r *Reader) emitHTML(nodes []*html.Node, center bool, env htmlEnv) {
	breaks := env.breaks
	var md strings.Builder
	flush := func() {
		src := strings.TrimSpace(md.String())
		md.Reset()
		if src == "" {
			return
		}
		if onlyBreaks(src) {
			ui.Box().Style(s.Height(env.spec.FontSize * exportZoom(env.zoom) * 0.4))
			return
		}
		o := env.options()
		el := mdview.View(src, o)
		el.Style(s.Width(s.Fill))
		if center {
			el.Style(s.TextAlign(s.Center))
		}
	}
	flushImages := func(imgs []htmlPic) {
		if len(imgs) == 0 {
			return
		}
		flush()
		ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
			for _, pic := range imgs {
				r.showHTMLImageWith(attrOf(pic.n, "src"), attrOf(pic.n, "alt"), attrOf(pic.n, "width"), true, pic.href, env)
			}
		})
	}
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n == nil {
			return
		}
		switch n.Type {
		case html.CommentNode:
			return
		case html.TextNode:
			md.WriteString(escapeMD(htmlSpace(n.Data, breaks)))
			return
		case html.ElementNode:
		default:
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				walk(c)
			}
			return
		}
		switch strings.ToLower(n.Data) {
		case "script", "style", "head", "template":
			return
		case "img":
			flush()
			r.showHTMLImageWith(attrOf(n, "src"), attrOf(n, "alt"), attrOf(n, "width"), false, "", env)
		case "br":
			md.WriteString("  \n")
		case "hr":
			flush()
			md.WriteString("---\n\n")
			flush()
		case "pre":
			flush()
			md.WriteString("```\n")
			md.WriteString(strings.TrimRight(htmlText(n), "\n"))
			md.WriteString("\n```\n\n")
			flush()
		case "blockquote":
			flush()
			inner := strings.TrimSpace(htmlMarkdown(n, breaks))
			for _, line := range strings.Split(inner, "\n") {
				md.WriteString("> ")
				md.WriteString(line)
				md.WriteByte('\n')
			}
			md.WriteByte('\n')
			flush()
		case "p", "div", "section", "article":
			flush()
			inner := childNodes(n)
			centered := center || strings.EqualFold(attrOf(n, "align"), "center")
			show := func() { r.emitHTML(inner, centered, env) }
			if centered {
				ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.TextAlign(s.Center), s.Gap(env.spec.FontSize*exportZoom(env.zoom))).Children(show)
			} else {
				show()
			}
		case "h1", "h2", "h3", "h4", "h5", "h6":
			flush()
			level := int(n.Data[1] - '0')
			md.WriteString(strings.Repeat("#", level))
			md.WriteByte(' ')
			md.WriteString(strings.TrimSpace(htmlInlineFlat(n, breaks)))
			md.WriteString("\n\n")
			flush()
		case "table":
			flush()
			src, spans, rowspans := htmlTable(n, breaks)
			src = strings.TrimSpace(src)
			if src == "" {
				return
			}
			o := r.htmlOptions()
			o.TableColspans = spans
			o.TableRowspans = rowspans
			el := mdview.View(src, o)
			el.Style(s.Width(s.Fill))
			if center {
				el.Style(s.TextAlign(s.Center))
			}
		case "ul", "ol":
			flush()
			md.WriteString(htmlList(n, n.Data == "ol", breaks))
			md.WriteString("\n")
			flush()
		case "figure":
			flush()
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				if c.Type != html.ElementNode {
					continue
				}
				switch strings.ToLower(c.Data) {
				case "img":
					r.showHTMLImageWith(attrOf(c, "src"), attrOf(c, "alt"), attrOf(c, "width"), false, "", env)
				case "figcaption":
					text := strings.TrimSpace(htmlInline(c, breaks))
					if text == "" {
						continue
					}
					flush()
					el := mdview.View(text, r.htmlOptions())
					el.Style(s.Width(s.Fill), s.TextAlign(s.Center))
				default:
					walk(c)
				}
			}
		case "dl":
			flush()
			md.WriteString(htmlDefinitionList(n, breaks))
			md.WriteString("\n")
			flush()
		default:
			if pics := inlinePics(n, ""); len(pics) > 0 && onlyImages(n) {
				flushImages(pics)
				return
			}
			md.WriteString(htmlInline(n, breaks))
		}
	}
	var pending []htmlPic
	flushPending := func() {
		if len(pending) > 0 {
			flushImages(pending)
			pending = nil
		}
	}
	for _, n := range nodes {
		if n.Type == html.ElementNode && strings.EqualFold(n.Data, "img") {
			flushPending()
			flush()
			r.showHTMLImageWith(attrOf(n, "src"), attrOf(n, "alt"), attrOf(n, "width"), false, "", env)
			continue
		}
		if n.Type == html.ElementNode && strings.EqualFold(n.Data, "a") && onlyImages(n) {
			pending = append(pending, inlinePics(n, attrOf(n, "href"))...)
			continue
		}
		if n.Type == html.TextNode && strings.TrimSpace(n.Data) == "" && len(pending) > 0 {
			continue
		}
		flushPending()
		walk(n)
	}
	flushPending()
	flush()
}

func (r *Reader) htmlOptions() *mdview.Options {
	o := r.makeOptions()
	o.Extensions &^= parser.ExtMath | parser.ExtDollarMath
	o.ShareSelection = true
	o.Anchor = nil
	o.OnLaidOut = nil
	o.HTML = func(html string) { r.renderHTML(html) }
	o.HonorOrderedNumbers = true
	return o
}

func (r *Reader) zoomSeen() float32 {
	if z := r.zoom.Get(); z > 0 {
		return z
	}
	return 1
}

func (r *Reader) zoomOr1() float32 {
	z := r.zoom.Peek()
	if z <= 0 {
		return 1
	}
	return z
}

func (r *Reader) showHTMLImageWith(src, alt, width string, inline bool, href string, env htmlEnv) {
	if src == "" {
		if alt != "" {
			ui.Text(alt)
		}
		return
	}
	c := ui.Current()
	shown := ui.NewSignal[ui.ImageSource](nil)
	failed := ui.NewSignal(false)
	dir := env.dir
	if env.pending != nil {
		env.pending.Add(1)
	}
	go func() {
		defer func() {
			if env.pending != nil {
				env.pending.Add(-1)
			}
		}()
		got, err := r.images.Load(src, dir)
		c.Post(func() {
			if err != nil || got == nil {
				failed.Set(true)
				return
			}
			shown.Set(got)
		})
	}()
	shownSrc := func() ui.ImageSource { return shown.Get() }
	col := ui.Column().Style(s.Align(s.Center))
	if !inline {
		col.Style(s.Width(s.Fill), s.Align(s.Center))
	}
	if href != "" {
		col.Style(s.Cursor(s.CursorPointer)).OnClick(func() { r.openHTMLHref(href) }).OnPointer(r.htmlPointer(href))
	} else {
		col.Style(s.Cursor(s.CursorPointer)).OnClick(func() { r.openViewerImage(src, alt) })
	}
	col.Children(func() {
		ui.Show(func() bool { return shown.Get() != nil }, func() {
			img := ui.Image(shownSrc).Fit(ui.Contain)
			st := s.Of(s.MaxWidth(s.Percent(100)), s.Radius(6), s.AlignSelf(s.Center))
			if w, err := strconv.ParseFloat(strings.TrimSuffix(width, "px"), 32); err == nil && w > 0 {
				st = s.Of(st, s.Width(float32(w)))
			} else {
				st = s.Of(st, s.Dynamic(func() s.Attr {
					if iw, ih := htmlImageSize(shownSrc()); iw > 0 && ih > 0 {
						return s.Of(s.Height(s.Auto), s.AspectRatio(iw/ih))
					}
					return s.Of()
				}))
			}
			img.Style(st)
			if alt != "" {
				img.Label(alt)
			}
		}, func() {
			label := alt
			if label == "" {
				label = "图片"
			}
			ui.Text(func() string {
				if failed.Get() {
					return label
				}
				return label
			}).Style(s.TextColor(s.Palette.TextMuted))
		})
	})
}

func htmlImageSize(src ui.ImageSource) (w, h float32) {
	switch v := src.(type) {
	case *ui.Bitmap:
		iw, ih := v.Size()
		return float32(iw), float32(ih)
	case *ui.SVG:
		return v.Size()
	}
	return 0, 0
}

func htmlInline(n *html.Node, breaks bool) string {
	return htmlInlineMode(n, false, breaks)
}

func htmlInlineFlat(n *html.Node, breaks bool) string {
	return htmlInlineMode(n, true, breaks)
}

func htmlInlineMode(n *html.Node, flat, breaks bool) string {
	if n.Type == html.TextNode {
		return escapeMD(htmlSpace(n.Data, breaks))
	}
	if n.Type != html.ElementNode {
		var b strings.Builder
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			b.WriteString(htmlInlineMode(c, flat, breaks))
		}
		return b.String()
	}
	switch strings.ToLower(n.Data) {
	case "script", "style", "head", "template":
		return ""
	case "br":
		if flat {
			return " "
		}
		return "  \n"
	}
	inner := ""
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		inner += htmlInlineMode(c, flat, breaks)
	}
	switch strings.ToLower(n.Data) {
	case "b", "strong":
		return wrapMark("**", inner)
	case "i", "em":
		return wrapMark("*", inner)
	case "code", "kbd", "samp":
		return "`" + strings.ReplaceAll(htmlText(n), "`", "'") + "`"
	case "a":
		href := attrOf(n, "href")
		label := strings.TrimSpace(inner)
		if href == "" {
			return inner
		}
		if label == "" {
			label = href
		}
		return "[" + label + "](" + href + ")"
	case "img":
		alt := attrOf(n, "alt")
		src := attrOf(n, "src")
		if src == "" {
			return alt
		}
		return "![" + alt + "](" + src + ")"
	case "mark":
		return "==" + inner + "=="
	default:
		return inner
	}
}

func htmlMarkdown(n *html.Node, breaks bool) string {
	if n.Type == html.TextNode {
		return escapeMD(htmlSpace(n.Data, breaks))
	}
	var b strings.Builder
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode {
			switch strings.ToLower(c.Data) {
			case "p", "div":
				b.WriteString(strings.TrimSpace(htmlInline(c, breaks)))
				b.WriteString("\n\n")
				continue
			case "ul", "ol":
				b.WriteString(htmlList(c, strings.EqualFold(c.Data, "ol"), breaks))
				b.WriteByte('\n')
				continue
			case "table":
				src, _, _ := htmlTable(c, breaks)
				src = strings.TrimSpace(src)
				if src != "" {
					b.WriteString(src)
					b.WriteString("\n\n")
				}
				continue
			case "h1", "h2", "h3", "h4", "h5", "h6":
				level := int(c.Data[1] - '0')
				b.WriteString(strings.Repeat("#", level))
				b.WriteByte(' ')
				b.WriteString(strings.TrimSpace(htmlInlineFlat(c, breaks)))
				b.WriteString("\n\n")
				continue
			case "blockquote":
				inner := strings.TrimSpace(htmlMarkdown(c, breaks))
				if inner != "" {
					for _, line := range strings.Split(inner, "\n") {
						b.WriteString("> ")
						b.WriteString(line)
						b.WriteByte('\n')
					}
					b.WriteByte('\n')
				}
				continue
			case "pre":
				b.WriteString("```\n")
				b.WriteString(strings.TrimRight(htmlText(c), "\n"))
				b.WriteString("\n```\n\n")
				continue
			}
		}
		b.WriteString(htmlInline(c, breaks))
	}
	return b.String()
}

func htmlText(n *html.Node) string {
	if n.Type == html.TextNode {
		return n.Data
	}
	var b strings.Builder
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		b.WriteString(htmlText(c))
	}
	return b.String()
}

func htmlBlockPlain(raw string) string {
	nodes, err := html.ParseFragment(strings.NewReader(raw), &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div})
	if err != nil || len(nodes) == 0 {
		return strings.TrimSpace(raw)
	}
	var parts []string
	for _, n := range nodes {
		text := strings.TrimSpace(collapseHTMLSpace(htmlText(n)))
		if text != "" {
			parts = append(parts, text)
		}
	}
	return strings.Join(parts, "\n")
}

func htmlTable(n *html.Node, breaks bool) (string, [][]int, [][]int) {
	type htmlCell struct {
		text             string
		colspan, rowspan int
	}
	var rows [][]htmlCell
	var walk func(*html.Node)
	walk = func(cur *html.Node) {
		if cur.Type == html.ElementNode && cur.Data == "tr" {
			var cells []htmlCell
			for c := cur.FirstChild; c != nil; c = c.NextSibling {
				if c.Type == html.ElementNode && (c.Data == "td" || c.Data == "th") {
					colspan, rowspan := 1, 1
					if n, err := strconv.Atoi(strings.TrimSpace(attrOf(c, "colspan"))); err == nil && n > 1 {
						colspan = n
					}
					if n, err := strconv.Atoi(strings.TrimSpace(attrOf(c, "rowspan"))); err == nil && n > 1 {
						rowspan = n
					}
					cells = append(cells, htmlCell{
						text:    strings.TrimSpace(strings.ReplaceAll(htmlInlineFlat(c, breaks), "|", "\\|")),
						colspan: colspan,
						rowspan: rowspan,
					})
				}
			}
			if len(cells) > 0 {
				rows = append(rows, cells)
			}
			return
		}
		for c := cur.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	if len(rows) == 0 {
		return htmlText(n), nil, nil
	}
	type slot struct {
		text             string
		colspan, rowspan int
	}
	grid := make([][]slot, len(rows))
	cols := 0
	for r, row := range rows {
		col := 0
		for _, cell := range row {
			for col < len(grid[r]) && grid[r][col].colspan != 0 {
				col++
			}
			need := col + cell.colspan
			if need > cols {
				cols = need
			}
			for rr := r; rr < len(grid) && rr < r+cell.rowspan; rr++ {
				for len(grid[rr]) < need {
					grid[rr] = append(grid[rr], slot{})
				}
				for c := col; c < need; c++ {
					grid[rr][c].colspan = -1
				}
			}
			grid[r][col] = slot{text: cell.text, colspan: cell.colspan, rowspan: cell.rowspan}
			col += cell.colspan
		}
	}
	spans := make([][]int, len(grid))
	rowspans := make([][]int, len(grid))
	var b strings.Builder
	writeRow := func(i int) {
		for len(grid[i]) < cols {
			grid[i] = append(grid[i], slot{})
		}
		spans[i] = make([]int, cols)
		rowspans[i] = make([]int, cols)
		b.WriteByte('|')
		for c := 0; c < cols; c++ {
			cell := grid[i][c]
			switch {
			case cell.colspan > 0:
				spans[i][c] = cell.colspan
				rowspans[i][c] = cell.rowspan
				b.WriteByte(' ')
				b.WriteString(cell.text)
				b.WriteString(" |")
			case cell.colspan < 0:
				b.WriteString("  |")
			default:
				spans[i][c] = 1
				rowspans[i][c] = 1
				b.WriteString("  |")
			}
		}
		b.WriteByte('\n')
	}
	writeRow(0)
	b.WriteByte('|')
	for i := 0; i < cols; i++ {
		b.WriteString(" --- |")
	}
	b.WriteByte('\n')
	for i := 1; i < len(grid); i++ {
		writeRow(i)
	}
	return b.String(), spans, rowspans
}

func htmlList(n *html.Node, ordered, breaks bool) string {
	return htmlListAt(n, ordered, 0, breaks)
}

func htmlListAt(n *html.Node, ordered bool, depth int, breaks bool) string {
	var b strings.Builder
	i := 1
	step := 1
	if ordered {
		reversed := false
		for _, a := range n.Attr {
			if strings.EqualFold(a.Key, "reversed") {
				reversed = true
				break
			}
		}
		if reversed {
			step = -1
		}
		if start, err := strconv.Atoi(strings.TrimSpace(attrOf(n, "start"))); err == nil && start >= 1 {
			i = start
		} else if reversed {
			i = 0
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				if c.Type == html.ElementNode && strings.EqualFold(c.Data, "li") {
					i++
				}
			}
			if i < 1 {
				i = 1
			}
		}
	}
	pad := strings.Repeat("  ", depth)
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type != html.ElementNode || !strings.EqualFold(c.Data, "li") {
			continue
		}
		b.WriteString(pad)
		if ordered {
			if value, err := strconv.Atoi(strings.TrimSpace(attrOf(c, "value"))); err == nil && value >= 1 {
				i = value
			}
			b.WriteString(strconv.Itoa(i))
			b.WriteString(". ")
		} else {
			b.WriteString("- ")
		}
		b.WriteString(htmlListItem(c, depth, breaks))
		b.WriteByte('\n')
		i += step
	}
	return b.String()
}

func htmlListItem(li *html.Node, depth int, breaks bool) string {
	type bit struct {
		nested bool
		block  bool
		text   string
	}
	var bits []bit
	var inline strings.Builder
	flush := func() {
		text := strings.TrimSpace(inline.String())
		inline.Reset()
		if text != "" {
			bits = append(bits, bit{text: text})
		}
	}
	for c := li.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode && (strings.EqualFold(c.Data, "ul") || strings.EqualFold(c.Data, "ol")) {
			flush()
			bits = append(bits, bit{nested: true, text: strings.TrimRight(htmlListAt(c, strings.EqualFold(c.Data, "ol"), depth+1, breaks), "\n")})
			continue
		}
		if c.Type == html.ElementNode && strings.EqualFold(c.Data, "table") {
			flush()
			src, _, _ := htmlTable(c, breaks)
			src = strings.TrimSpace(src)
			if src == "" {
				continue
			}
			pad := strings.Repeat("  ", depth+1)
			lines := strings.Split(src, "\n")
			for i := range lines {
				lines[i] = pad + lines[i]
			}
			bits = append(bits, bit{block: true, text: strings.Join(lines, "\n")})
			continue
		}
		if c.Type == html.ElementNode && (strings.EqualFold(c.Data, "p") || strings.EqualFold(c.Data, "div")) {
			flush()
			text := strings.TrimSpace(htmlInline(c, breaks))
			if text != "" {
				bits = append(bits, bit{text: text})
			}
			continue
		}
		inline.WriteString(htmlInline(c, breaks))
	}
	flush()
	if len(bits) == 0 {
		return ""
	}
	indent := strings.Repeat("  ", depth+1)
	var b strings.Builder
	for i, item := range bits {
		if i == 0 {
			if item.nested || item.block {
				b.WriteByte('\n')
			}
			b.WriteString(item.text)
			continue
		}
		if item.nested || item.block {
			b.WriteByte('\n')
		} else {
			b.WriteString("\n\n")
			b.WriteString(indent)
		}
		b.WriteString(item.text)
	}
	return b.String()
}

func htmlDefinitionList(n *html.Node, breaks bool) string {
	var b strings.Builder
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type != html.ElementNode {
			continue
		}
		switch strings.ToLower(c.Data) {
		case "dt", "dd":
			var parts []string
			var inline strings.Builder
			flush := func() {
				text := strings.TrimSpace(inline.String())
				inline.Reset()
				if text != "" {
					parts = append(parts, text)
				}
			}
			for child := c.FirstChild; child != nil; child = child.NextSibling {
				if child.Type == html.ElementNode && (strings.EqualFold(child.Data, "ul") || strings.EqualFold(child.Data, "ol")) {
					flush()
					parts = append(parts, strings.TrimRight(htmlList(child, strings.EqualFold(child.Data, "ol"), breaks), "\n"))
					continue
				}
				if child.Type == html.ElementNode && strings.EqualFold(child.Data, "table") {
					flush()
					src, _, _ := htmlTable(child, breaks)
					src = strings.TrimSpace(src)
					if src != "" {
						parts = append(parts, src)
					}
					continue
				}
				if child.Type == html.ElementNode && (strings.EqualFold(child.Data, "p") || strings.EqualFold(child.Data, "div")) {
					flush()
					text := strings.TrimSpace(htmlInline(child, breaks))
					if text != "" {
						parts = append(parts, text)
					}
					continue
				}
				inline.WriteString(htmlInline(child, breaks))
			}
			flush()
			for _, text := range parts {
				b.WriteString(text)
				b.WriteString("\n\n")
			}
		}
	}
	return b.String()
}

func childNodes(n *html.Node) []*html.Node {
	var out []*html.Node
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		out = append(out, c)
	}
	return out
}

func attrOf(n *html.Node, name string) string {
	for _, a := range n.Attr {
		if strings.EqualFold(a.Key, name) {
			return a.Val
		}
	}
	return ""
}

func htmlSpace(s string, breaks bool) string {
	if breaks {
		return keepHTMLLineBreaks(s)
	}
	return collapseHTMLSpace(s)
}

func keepHTMLLineBreaks(s string) string {
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		lines[i] = collapseHTMLSpace(line)
	}
	return strings.Join(lines, "\n")
}

func collapseHTMLSpace(s string) string {
	var b strings.Builder
	space := false
	for _, r := range s {
		if unicode.IsSpace(r) {
			if !space {
				b.WriteByte(' ')
				space = true
			}
			continue
		}
		space = false
		b.WriteRune(r)
	}
	return b.String()
}

func keepAngleAutolinks(raw string) string {
	var b strings.Builder
	for i := 0; i < len(raw); {
		if raw[i] == '<' {
			if end := strings.IndexByte(raw[i+1:], '>'); end > 0 {
				inner := raw[i+1 : i+1+end]
				if angleAutolink(inner) {
					b.WriteString(inner)
					i += end + 2
					continue
				}
			}
		}
		b.WriteByte(raw[i])
		i++
	}
	return b.String()
}

func angleAutolink(inner string) bool {
	if inner == "" || strings.ContainsAny(inner, "<> \t\r\n\"'") {
		return false
	}
	if scheme, rest, ok := strings.Cut(inner, ":"); ok && rest != "" && uriScheme(scheme) {
		return true
	}
	at := strings.IndexByte(inner, '@')
	return at > 0 && at < len(inner)-1 && !strings.Contains(inner, "/") && strings.Contains(inner[at+1:], ".")
}

func uriScheme(s string) bool {
	if len(s) < 2 || len(s) > 32 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z':
		case i > 0 && (c >= '0' && c <= '9' || c == '+' || c == '-' || c == '.'):
		default:
			return false
		}
	}
	return true
}

func escapeMD(s string) string {
	var b strings.Builder
	prev := rune(0)
	for _, r := range s {
		switch r {
		case '\\', '`', '*', '_', '{', '}', '[', ']', '(', ')', '#', '+', '-', '!', '|', '<', '>':
			b.WriteByte('\\')
		case '.':
			if prev >= '0' && prev <= '9' {
				b.WriteByte('\\')
			}
		}
		b.WriteRune(r)
		prev = r
	}
	return b.String()
}

func onlyBreaks(src string) bool {
	s := strings.TrimSpace(src)
	s = strings.ReplaceAll(s, "<br>", "")
	s = strings.ReplaceAll(s, "<br/>", "")
	s = strings.ReplaceAll(s, "<br />", "")
	s = strings.ReplaceAll(s, "  \n", "")
	return strings.TrimSpace(s) == ""
}

type htmlPic struct {
	n    *html.Node
	href string
}

func inlinePics(n *html.Node, href string) []htmlPic {
	var out []htmlPic
	var walk func(*html.Node, string)
	walk = func(cur *html.Node, link string) {
		if cur.Type == html.ElementNode && strings.EqualFold(cur.Data, "a") {
			if h := attrOf(cur, "href"); h != "" {
				link = h
			}
		}
		if cur.Type == html.ElementNode && strings.EqualFold(cur.Data, "img") {
			out = append(out, htmlPic{n: cur, href: link})
			return
		}
		for c := cur.FirstChild; c != nil; c = c.NextSibling {
			walk(c, link)
		}
	}
	walk(n, href)
	return out
}

func wrapMark(mark, inner string) string {
	core := strings.TrimSpace(inner)
	if core == "" {
		return inner
	}
	lead := inner[:len(inner)-len(strings.TrimLeftFunc(inner, unicode.IsSpace))]
	trail := inner[len(strings.TrimRightFunc(inner, unicode.IsSpace)):]
	return lead + mark + core + mark + trail
}

func (r *Reader) openHTMLHref(href string) {
	if r.tabsHTML(href) {
		return
	}
	if href == "" {
		return
	}
	if r.Follow(href) {
		return
	}
	if ui.SafeToOpen(href) {
		ui.Current().OpenURL(href)
	}
}

func onlyImages(n *html.Node) bool {
	if n.Type == html.TextNode {
		return strings.TrimSpace(n.Data) == ""
	}
	if n.Type == html.ElementNode && strings.EqualFold(n.Data, "img") {
		return true
	}
	if n.Type == html.ElementNode {
		switch strings.ToLower(n.Data) {
		case "a", "span", "p", "div":
		default:
			if n.Data != "img" {
				// keep walking
			}
		}
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if !onlyImages(c) {
			return false
		}
	}
	return n.Type != html.TextNode || strings.TrimSpace(n.Data) == ""
}
