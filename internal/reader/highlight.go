package reader

import "github.com/egoist/mygo/ui/markdown/parser"

func parseDoc(src string) *parser.Document {
	d := parser.New(parser.Default | parser.ExtDollarMath | parser.ExtFrontmatter)
	d.Set(src)
	return d
}
