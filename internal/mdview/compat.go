package mdview

import (
	"unicode"

	"github.com/egoist/mygo/ui/markdown/parser"
)

// Local stand-ins for MyGo internals the original view imported.
// They keep this copy compilable outside the mygo module.

type l10nMsgs struct{}

func l10nIn(string) l10nMsgs { return l10nMsgs{} }

func (l10nMsgs) Copy() string           { return "复制" }
func (l10nMsgs) Copied() string         { return "已复制" }
func (l10nMsgs) CopyCode() string       { return "复制代码" }
func (l10nMsgs) CopyAsMarkdown() string { return "复制为 Markdown" }
func (l10nMsgs) FootnoteBack() string   { return "返回" }
func (l10nMsgs) Image() string          { return "图片" }
func (l10nMsgs) FrontMatter() string    { return "前言" }

func standsAlone(r rune) bool {
	if r < 0x2e80 {
		return false
	}
	switch r {
	case 0x30fc, 0xff70:
		return true
	}
	return (unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_') &&
		(unicode.Is(unicode.Han, r) || unicode.Is(unicode.Hiragana, r) || unicode.Is(unicode.Katakana, r))
}

func retainedRows(*parser.Document, int) int { return 0 }
