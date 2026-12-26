// Vertical alignment against Chrome's: each value on a span, an
// inline-block and a picture, boxes on the top and the bottom of their
// line, nested alignments, decorations and backgrounds moving with their
// boxes, and the cells of a table.
package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing/fstest"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/internal/pages"
)

const sheet = `
html { background-color: #fff; }
body { padding: 8px; color: #2b2722; font-size: 16px; }
p { margin: 0 0 6px; background-color: #f1ece2; }
p span { background-color: #c9dcf5; font-size: 11px; }
b { display: inline-block; width: 12px; height: 26px; background-color: #c8473d; }
i { display: inline-block; width: 12px; height: 8px; background-color: #3a6fd8; }
.sub { vertical-align: sub; } .super { vertical-align: super; }
.text-top { vertical-align: text-top; } .text-bottom { vertical-align: text-bottom; }
.middle { vertical-align: middle; } .top { vertical-align: top; } .bottom { vertical-align: bottom; }
.up { vertical-align: 7px; } .down { vertical-align: -40%; }
.tall { line-height: 44px; }
.under { text-decoration: underline #3a6fd8; }
.boxed { border: 1px solid #2b2722; padding: 1px 3px; }
td { width: 60px; height: 44px; padding: 2px; border: 1px solid #2b2722; }
`

func line(class string) *ui.Node {
	return html.P(
		ui.Text("Hxg "+class+" "),
		html.Span(ui.Class(class), ui.Text("span")),
		ui.Text(" "),
		html.B(ui.Class(class)),
		ui.Text(" "),
		html.I(ui.Class(class)),
		ui.Text(" "),
		html.Img(ui.Attr("src", "tile.png"), ui.Class(class)),
		ui.Text(" end"),
	)
}

// tile is a green picture, 14 by 22.
func tile() []byte {
	m := image.NewNRGBA(image.Rect(0, 0, 14, 22))
	for y := range 22 {
		for x := range 14 {
			m.Set(x, y, color.NRGBA{R: 0x4a, G: 0x8f, B: 0x5c, A: 0xff})
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, m); err != nil {
		panic(err)
	}
	return b.Bytes()
}

func main() {
	d := usual.Document(css.Stylesheet(fstest.MapFS{"vertical-align.css": {Data: []byte(sheet)},
		"tile.png": {Data: tile()}}, "vertical-align.css"))
	for _, class := range []string{"baseline", "sub", "super", "text-top", "text-bottom", "middle", "top", "bottom",
		"up", "down"} {
		d.Body().Append(line(class))
	}
	d.Body().Append(
		html.P(ui.Class("tall"), ui.Text("A tall line: "), html.Span(ui.Class("top"), ui.Text("top")), ui.Text(" "),
			html.Span(ui.Class("middle"), ui.Text("middle")), ui.Text(" "), html.Span(ui.Class("bottom"), ui.Text("bottom")),
			ui.Text(" "), html.I(ui.Class("top")), html.I(ui.Class("middle")), html.I(ui.Class("bottom"))),
		html.P(ui.Text("Nested: "), html.Span(ui.Class("super", "under"), ui.Text("raised and underlined "),
			html.B(ui.Class("middle")), html.Span(ui.Class("sub", "boxed"), ui.Text("then lowered"))), ui.Text(" back.")),
		html.P(ui.Text("Top "), html.B(ui.Class("top"), css.Style("height: 40px")), ui.Text(" and bottom "),
			html.B(ui.Class("bottom"), css.Style("height: 30px")), ui.Text(" boxes, "),
			html.Span(ui.Class("top"), ui.Text("a top span holding "), html.I(css.Style("height: 20px"))), ui.Text(".")),
		html.Table(html.Tr(html.Td(ui.Text("plain")), html.Td(ui.Class("top"), ui.Text("top")),
			html.Td(ui.Class("middle"), ui.Text("middle")), html.Td(ui.Class("bottom"), ui.Text("bottom")),
			html.Td(ui.Attr("valign", "bottom"), html.B()))),
	)
	pages.Run(d, 420, 620)
}
