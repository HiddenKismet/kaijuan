# Patches against MyGo v1.0.0-beta.19 `ui/markdown`

This package is a copy of MyGo's Markdown view, used under the MIT license in `LICENSE.mygo`. The public parser is still `github.com/egoist/mygo/ui/markdown/parser`.

## Build stand-ins

- Package name is `mdview`.
- `internal/l10n`, `internal/styleattr`, `internal/text`, and `ui/markdown/internal/tablehook` cannot be imported from this module. `compat.go` supplies the few strings, `standsAlone`, and `retainedRows` the view used. `sameAttr` compares attributes by identity.

## Look and reader hooks

- Block quotes have no left bar. They use a muted card, a quote glyph, and indented text.
- Alerts have no left bar. They use a tinted background, uniform corners, a full hairline, and a colored icon and title.
- Standalone images are centered.
- Tables stretch to the view width and keep rounded outer corners.
- Code blocks have a pale fill, a hairline on all four sides, and uniform corners. They have no permanent header. The copy button appears on hover. Inline code keeps its fill.
- Display math and the fallback math column fill the view and center their content.
- `==highlight==` in ordinary text is marked without rewriting the source.
- Completed tasks are struck through and muted.
- `<details>` blocks that the parser split across blank lines are grouped in the view, with a plain disclosure row.
- `Options.OnLaidOut` reports each block element so the outline can track headings.
- Heading records include the block index so duplicate titles stay distinct.
- Inline HTML `<a href>` becomes a link, and a paragraph of HTML images is shown as images.
- `<br>` stays a break for the view. Details scans are linear and cached.
- Body measure is 40em, wide blocks 52em. CJK documents use line height 1.7, Latin 1.6.
- Headings keep more space above than below. Consecutive headings use the previous heading's bottom gap. The first block has no extra top space.
- Decorative heading rules are off. Footnotes have no divider.
- Latin runs use Inter with tracking. Han runs use the CJK sans at tracking 0. Quotes and ellipsis in Han text use the CJK font.
- Autospace of 0.2em sits between Han and Latin or Latin math, via margins. Copy and find still see the original text.
- Paragraphs use pretty wrapping. Headings use balanced wrapping. Both stay left aligned.
- Tables subtract the 2px border before stretching columns.
- Nested quotes use a smaller glyph and a lighter card. Quotes have no outer border. The quote icon sits on the first line.
- `==marks==` need non-space just inside both delimiters.
- An `<a href>` opens only when a closing tag follows and the tag is not self-closing.
- `<details>` counts only HTML blocks, not tags inside code.
- Find uses TextHighlight for match order and scrolling, including code, tables and footnotes.
- The 40em measure wraps top-level blocks only, stretches children, and centers the column. Tables and images grow toward 52em only when their content is wider than 40em.
- CJK quotes, dashes and ellipsis are their own runs. Inline code keeps the code font. An apostrophe between Latin letters stays in Inter.
- Pretty wrapping applies to paragraphs without Han.
- Later h1 headings take at least h2's space above.
- HTML blocks fill the measure. Standalone HTML images center like Markdown images.
- A paragraph of HTML badge images stays on one row and keeps each image's link.
- `** x **` with spaces just inside the markers still shows as strong.
- An HTML table can pass a column span for each cell, and a covered cell is left unpainted.
- An HTML table with a rowspan paints those cells on a grid so the covered rows stay in their columns.
- `Options.OnLinkNewTab` takes a Ctrl/Cmd-click or a middle click on a link, including a linked image.
- `[[wikilinks]]` in ordinary text become links when `Options.WikiLink` is set, without rewriting the source. Code stays text, including inline HTML `code`, `kbd`, and `samp`.
- Footnote references pass `footnote:<label>` to `Options.Preview` so a reader can show the note body.
- `ViewElement.SelectedMarkdown` returns the Markdown of the current selection for export.
- Nested `<details>` views copy `WrapCode` and `PreserveLineBreaks` from the parent view.
- `Options.OnImage` receives a click on a standalone image that is not a link. Details bodies pass the same hook through.
