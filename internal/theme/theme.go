package theme

import (
	"sync"
	"unicode"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/imuxin/pele-go/token"
	"github.com/imuxin/pele-go/token/preset"

	"mdreader/internal/fonts"
	"mdreader/internal/mdview"
)

type Name string

const (
	Light Name = "light"
	Dark  Name = "dark"
)

type Spec struct {
	Name         Name
	Text         style.Color
	Heading      style.Color
	Muted        style.Color
	Link         style.Color
	Page         style.Color
	Sidebar      style.Color
	Hover        style.Color
	Selected     style.Color
	SelectedText style.Color
	CodeBg       style.Color
	CodeBorder   style.Color
	QuoteBg      style.Color
	QuoteText    style.Color
	Hairline     style.Color
	Alerts       [5]style.Color
	CodeFont     string
	Font         string
	CJKFont      string
	FontSize     float32
	UI           *ui.Theme
	Markdown     *mdview.Theme
	Diagram      *token.Theme
	Chrome       string
}

var (
	once  sync.Once
	light Spec
	dark  Spec
)

func Parse(name string) Name {
	if Name(name) == Dark {
		return Dark
	}
	return Light
}

func Of(name Name) Spec {
	once.Do(build)
	if name == Dark {
		return dark
	}
	return light
}

func build() {
	_ = fonts.Load()
	light = makeLight()
	dark = makeDark()
}

func uiFont() string  { return fonts.UIStack() }
func cjkFont() string { return fonts.CJK() }

func makeLight() Spec {
	page := style.Hex("#ffffff")
	text := style.Hex("#2c2c2e")
	heading := style.Hex("#1a1a1c")
	muted := style.Hex("#86868b")
	link := style.Hex("#3177dc")
	sidebar := style.Hex("#fafbfc")
	hover := style.RGBA(0, 0, 0, 0.05)
	selected := style.Hex("#eef3fe")
	selectedText := style.Hex("#2c58c9")
	codeBg := style.Hex("#f7f7f9")
	codeBorder := style.Hex("#e6e6ea")
	quoteBg := style.Hex("#f7f7f9")
	quoteText := style.Hex("#57575b")
	hairline := style.Hex("#eef0f3")
	alerts := [5]style.Color{
		style.Hex("#0969da"),
		style.Hex("#1a7f37"),
		style.Hex("#8250df"),
		style.Hex("#9a6700"),
		style.Hex("#cf222e"),
	}
	uiTh := ui.LightTheme()
	uiTh.Background = page
	uiTh.Surface = sidebar
	uiTh.SurfaceHover = hover.Over(sidebar)
	uiTh.SurfacePressed = style.RGBA(0, 0, 0, 0.08).Over(sidebar)
	uiTh.Border = hairline
	uiTh.Text = text
	uiTh.TextMuted = muted
	uiTh.Accent = link
	uiTh.AccentHover = style.Hex("#2c68c4")
	uiTh.AccentPressed = style.Hex("#2458a8")
	uiTh.Selection = style.Hex("#9cb9d6").Alpha(0.39)
	uiTh.FontSize = SizeUI
	uiTh.Font = uiFont()
	uiTh.Radius = 8
	md := mdview.DefaultTheme(uiTh)
	applyMarkdown(md, text, heading, muted, link, page, codeBg, codeBorder, quoteText, alerts)
	md.CodeBackground = style.Hex("#2c2c2e").Alpha(0.05)
	md.Mark = style.Hex("#ffcf00").Alpha(0.25)
	md.TableHeader = style.Hex("#f7f7f9")
	md.TableBorder = codeBorder
	md.Rule = codeBorder
	md.QuoteBackground = quoteBg
	return Spec{
		Name: Light, Text: text, Heading: heading, Muted: muted, Link: link,
		Page: page, Sidebar: sidebar, Hover: hover.Over(sidebar), Selected: selected, SelectedText: selectedText,
		CodeBg: codeBg, CodeBorder: codeBorder, QuoteBg: quoteBg, QuoteText: quoteText, Hairline: hairline,
		Alerts: alerts, CodeFont: fonts.Mono, Font: uiFont(), CJKFont: cjkFont(), FontSize: SizeBody,
		UI: uiTh, Markdown: md, Diagram: pageDiagram(preset.Light(), "#ffffff", "#2c2c2e", "#969697", "#e8e8ed", "#f7f7f9", "#3177dc"), Chrome: "#ffffff",
	}
}

func makeDark() Spec {
	page := style.Hex("#1c1c1e")
	text := style.Hex("#d8d8dc")
	heading := style.Hex("#f2f2f4")
	muted := style.Hex("#8e8e93")
	link := style.Hex("#6ba5fb")
	sidebar := style.Hex("#161618")
	hover := style.RGBA(255, 255, 255, 0.06)
	selected := style.Hex("#6cb6ff").Alpha(0.16).Over(sidebar)
	selectedText := style.Hex("#8ab9f5")
	codeBg := style.Hex("#26262a")
	codeBorder := style.Hex("#38383c")
	quoteBg := style.Hex("#232326")
	quoteText := style.Hex("#a8a8ae")
	hairline := style.Hex("#30363d")
	alerts := [5]style.Color{
		style.Hex("#58a6ff"),
		style.Hex("#56d364"),
		style.Hex("#bc8cff"),
		style.Hex("#d29922"),
		style.Hex("#ff7b72"),
	}
	uiTh := ui.DarkTheme()
	uiTh.Background = page
	uiTh.Surface = sidebar
	uiTh.SurfaceHover = hover.Over(sidebar)
	uiTh.SurfacePressed = style.RGBA(255, 255, 255, 0.1).Over(sidebar)
	uiTh.Border = hairline
	uiTh.Text = text
	uiTh.TextMuted = muted
	uiTh.Accent = link
	uiTh.Selection = style.Hex("#9cb9d6").Alpha(0.39)
	uiTh.FontSize = SizeUI
	uiTh.Font = uiFont()
	uiTh.Radius = 8
	md := mdview.DefaultTheme(uiTh)
	applyMarkdown(md, text, heading, muted, link, page, codeBg, codeBorder, quoteText, alerts)
	md.CodeBackground = style.Hex("#d8d8dc").Alpha(0.08)
	md.Mark = style.Hex("#e4af00").Alpha(0.32)
	md.TableHeader = style.Hex("#232326")
	md.TableBorder = codeBorder
	md.Rule = codeBorder
	md.QuoteBackground = quoteBg
	return Spec{
		Name: Dark, Text: text, Heading: heading, Muted: muted, Link: link,
		Page: page, Sidebar: sidebar, Hover: hover.Over(sidebar), Selected: selected, SelectedText: selectedText,
		CodeBg: codeBg, CodeBorder: codeBorder, QuoteBg: quoteBg, QuoteText: quoteText, Hairline: hairline,
		Alerts: alerts, CodeFont: fonts.Mono, Font: uiFont(), CJKFont: cjkFont(), FontSize: SizeBody,
		UI: uiTh, Markdown: md, Diagram: pageDiagram(preset.Dark(), "#1c1c1e", "#d8d8dc", "#8e8e93", "#3a3a3e", "#26262a", "#6ba5fb"), Chrome: "#1c1c1e",
	}
}

func applyMarkdown(md *mdview.Theme, text, heading, muted, link, page, codeBg, codeBorder, quoteText style.Color, alerts [5]style.Color) {
	md.FontSize = SizeBody
	md.Font = uiFont()
	md.CJKFont = cjkFont()
	md.CodeFont = fonts.Mono
	md.LineHeight = 1.6
	md.Text = text
	md.Muted = muted
	md.Link = link
	md.Strong = heading
	md.StrongWeight = style.Bold
	md.Code = text
	md.CodeSize = 0.875
	md.InlineCodeSize = 0.875
	md.InlineCodePadding = 0.25
	md.CodeBlockBackground = codeBg
	md.CodeBlockBorder = codeBorder
	md.CodeBlockRadius = 10
	md.CodeBlockPadding = 0.75
	md.QuoteText = quoteText
	md.QuoteBar = page
	md.QuoteBarWidth = 0.01
	md.Alerts = alerts
	md.Checkbox = link
	md.BlockSpacing = 1
	md.ItemSpacing = 0.25
	md.Measure = Measure
	md.WideMeasure = WideMeasure
	md.Autospace = Autospace
	md.LinkWeight = 0
	sizes := [6]float32{2.05, 1.42, 1.15, 1, 1, 1}
	// Most CJK faces have a bold and nothing between it and regular, where a
	// lighter weight falls back to regular beside bold Latin.
	weights := [6]style.Weight{700, 700, 700, 700, 700, 700}
	lines := [6]float32{1.25, 1.3, 1.4, 1.5, 1.5, 1.5}
	tops := [6]float32{2.2, 2.2, 1.7, 1.4, 1.4, 1.4}
	bots := [6]float32{0.6, 0.7, 0.5, 0.4, 0.4, 0.4}
	for i := range md.Headings {
		md.Headings[i].Size = sizes[i]
		md.Headings[i].Weight = weights[i]
		md.Headings[i].Color = heading
		md.Headings[i].Rule = false
		md.Headings[i].Top = tops[i]
		md.Headings[i].Bottom = bots[i]
		md.Headings[i].LineHeight = lines[i]
	}
	md.Headings[5].Color = muted
}

func pageDiagram(base *token.Theme, page, text, muted, border, surface, accent string) *token.Theme {
	th := base.Clone()
	if c, err := token.Hex(page); err == nil {
		th.Colors.Background = c
	}
	if c, err := token.Hex(text); err == nil {
		th.Colors.Foreground = c
	}
	if c, err := token.Hex(muted); err == nil {
		th.Colors.Muted = c
		th.Colors.Line = c
	}
	if c, err := token.Hex(border); err == nil {
		th.Colors.Border = c
	}
	if c, err := token.Hex(surface); err == nil {
		th.Colors.Surface = c
		th.Colors.SurfaceAlt = c
	}
	if c, err := token.Hex(accent); err == nil {
		th.Colors.Accent = c
	}
	return th
}

func Next(name Name) Name {
	if name == Dark {
		return Light
	}
	return Dark
}

func HasCJK(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Han, r) {
			return true
		}
	}
	return false
}

func LineHeightFor(src string) float32 {
	if HasCJK(src) {
		return 1.7
	}
	return 1.6
}
