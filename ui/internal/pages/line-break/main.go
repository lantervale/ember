// line-break against Chrome's, in a stand-in for a face of Chinese and
// Japanese (a copy of internal/shape/testdata's go-kana.ttf): small kana,
// prolonged sound marks, iteration marks, the wave dash, the CJK hyphen,
// ellipses, centred punctuation, postfixes and prefixes at the start and
// end of lines under each value, in Japanese and in English, and anywhere
// breaking between any two letters, across elements, decorated.
package main

import (
	_ "embed"
	"testing/fstest"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/internal/pages"
)

//go:embed go-kana.ttf
var kana []byte

const sheet = `
@font-face { font-family: Kana; src: url(kana.ttf); }
html { background-color: #fff; }
body { padding: 8px; font-family: Kana; font-size: 16px; color: #2b2722; }
.row { display: flex; gap: 10px; margin-bottom: 8px; }
p { margin: 0; width: 96px; background: #f1ece4; }
.wide { width: 150px; }
.red { color: #c8473d; }
.box { border: 1px solid #3a6fd8; padding: 0 2px; }
.under { text-decoration: underline #3a6fd8; }
`

func main() {
	d := usual.Document(ui.Language("ja"), css.Stylesheet(fstest.MapFS{
		"page.css": {Data: []byte(sheet)},
		"kana.ttf": {Data: kana},
	}, "page.css"))
	const text = "漢字漢字漢ぁ字ーカァ々字ゝ漢字漢〜字‐漢字……漢字！字・漢字1％字A＄1漢字漢字。"
	row := func(lang string) *ui.Node {
		r := html.Div(ui.Class("row"), ui.Attr("lang", lang))
		for _, v := range []string{"auto", "loose", "normal", "strict"} {
			r.Append(html.P(css.Style("line-break: "+v), ui.Text(text)))
		}
		return r
	}
	d.Body().Append(
		row("ja"),
		row("en"),
		html.Div(ui.Class("row"),
			html.P(ui.Class("wide"), css.Style("line-break: anywhere"), ui.Text("Breaks anywhere, (even) here: 3.14!")),
			html.P(ui.Class("wide"), ui.Text("plain"), html.Span(ui.Class("red"), css.Style("line-break: anywhere"),
				ui.Text("anywhereanywhere")), ui.Text("after")),
			html.P(ui.Class("wide", "under"), css.Style("line-break: anywhere"), ui.Text("abc"),
				html.Span(ui.Class("box"), ui.Text("defghij")), ui.Text("klmnop漢字")),
		),
		html.Div(ui.Class("row"),
			html.P(css.Style("line-break: strict"), ui.Text("漢字漢字漢"), html.Span(ui.Class("red"),
				css.Style("line-break: loose"), ui.Text("ぁ字々漢字"))),
			html.P(css.Style("line-break: loose"), ui.Text("漢字漢字漢"), html.Span(ui.Class("red"),
				css.Style("line-break: strict"), ui.Text("ぁ字々漢字"))),
			html.P(css.Style("line-break: strict; word-break: break-all"), ui.Text("漢字漢字漢ぁ字ABCDEFGHー")),
			html.Div(css.Style("display: inline-block; width: min-content; line-break: anywhere; background: #f1ece4"),
				ui.Text("min content")),
		),
	)
	pages.Run(d, 480, 420)
}
