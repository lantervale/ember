// Pseudo-elements against Chrome's: ::before and ::after as inline text,
// blocks, badges and an absolutely positioned ribbon, attr() and a
// picture as content, counters numbering headings and a nested list,
// quotes by depth, ::marker colours and content over the list styles,
// and the two uses of CSS Zen Garden 221: a numeral above each design's
// name and a photograph beside the requirements.
package main

import (
	_ "embed"
	"fmt"
	"testing/fstest"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/internal/pages"
)

//go:embed beach.png
var beach []byte

const sheet = `
html { background-color: #fff; }
body { margin: 0; padding: 10px; font-size: 12px; line-height: 16px; color: #2b2722; counter-reset: chapter; }
p, h4, ul, ol { margin: 0 0 6px; }
.row { display: flex; gap: 10px; margin-bottom: 8px; }
.row > div { flex: 1; padding: 6px; background-color: #f4f1ec; position: relative; }
.note::before { content: "Note: "; font-weight: 700; color: #b0493c; }
.note::after { content: " (" attr(data-by) ")"; font-style: italic; color: #3c6fb0; }
.block::before { content: "before"; display: block; padding: 2px 6px; margin-bottom: 4px; background-color: #3c6fb0;
	color: #fff; border-radius: 4px; }
.block::after { content: ""; display: block; height: 4px; margin-top: 4px;
	background-image: linear-gradient(to right, #b0493c, #e6dcc8); }
.badge::after { content: "new"; display: inline-block; margin-left: 6px; padding: 0 5px; border: 1px solid #3c8a4f;
	border-radius: 8px; color: #3c8a4f; font-size: 10px; transform: rotate(-8deg); }
.ribbon::before { content: ""; position: absolute; top: 0; right: 0; width: 28px; height: 28px;
	background-color: #7a4fb0; opacity: 0.6; }
.pic::before { content: url(beach.png); margin-right: 6px; }
h4 { counter-increment: chapter; counter-reset: section; font-size: 13px; }
h4::before { content: counter(chapter, upper-roman) ". "; color: #b0493c; }
h5 { counter-increment: section; margin: 0 0 4px; font-size: 12px; font-weight: 400; }
h5::before { content: counter(chapter) "." counter(section, decimal-leading-zero) " "; color: #8a8378; }
.toc, .toc ol { counter-reset: item; list-style: none; padding-left: 14px; }
.toc li { counter-increment: item; }
.toc li::before { content: counters(item, ".") " "; color: #3c6fb0; }
.fr { quotes: "«" "»" "‹" "›"; }
q { color: #3c8a4f; }
.marks { padding-left: 30px; }
.marks li::marker { color: #b0493c; font-weight: 700; }
.marks .star::marker { content: "+ "; color: #7a4fb0; }
.roman { list-style-type: upper-roman; }
.alpha { list-style-type: lower-alpha; }
.zero { list-style-type: decimal-leading-zero; }
.designs { margin: 0 0 8px; padding: 0; overflow: hidden; }
.designs li { display: inline-block; list-style: none; color: #fff; width: 25%; float: left; padding: 1em 1em 1em 1em;
	box-sizing: border-box; }
.designs li:nth-child(1) { background: #0d2c40; }
.designs li:nth-child(2) { background: #f15a30; }
.designs li:nth-child(3) { background: #31c5da; }
.designs li:nth-child(4) { background: #f15a30; }
.designs li:nth-child(1)::before { content: "1"; font-size: 400%; line-height: 1; }
.designs li:nth-child(2)::before { content: "2"; font-size: 400%; line-height: 1; }
.designs li:nth-child(3)::before { content: "3"; font-size: 400%; line-height: 1; }
.designs li:nth-child(4)::before { content: "4"; font-size: 400%; line-height: 1; }
.designs a { display: block; color: #fff; text-decoration: none; }
.main { position: relative; height: 96px; background-color: #ece7df; }
.requirements { position: absolute; right: 0; width: 60%; padding: 1em 0 0 0; box-sizing: border-box; }
.requirements p { margin: 0 1em 1em 1em; }
.requirements::before { content: ""; position: absolute; top: 0; left: -60%;
	background: url(beach.png) no-repeat left center; background-size: cover; width: 60%; height: 8em;
	padding: 1em; box-sizing: border-box; }
`

func main() {
	d := usual.Document(css.Stylesheet(fstest.MapFS{"page.css": {Data: []byte(sheet)}, "beach.png": {Data: beach}},
		"page.css"))
	designs := html.Ul(ui.Class("designs"))
	for i, name := range []string{"Mid Century", "Garments", "Steel", "Apothecary"} {
		designs.Append(html.Li(html.A(ui.Attr("href", "#"), ui.Text(name)), ui.Text(fmt.Sprint("by designer ", i+1))))
	}
	d.Body().Append(
		html.Div(ui.Class("row"),
			html.Div(html.P(ui.Class("note"), ui.Attr("data-by", "the editor"), ui.Text("generated around text")),
				html.P(ui.Class("badge"), ui.Text("An inline-block"))),
			html.Div(ui.Class("block", "ribbon"), ui.Text("Blocks before and after, a ribbon over the corner")),
			html.Div(html.P(ui.Class("pic"), ui.Text("a picture")),
				html.P(ui.Text("She said "), html.Q(ui.Text("one "), html.Q(ui.Text("two"))), ui.Text(".")),
				html.P(ui.Class("fr"), html.Q(ui.Text("un "), html.Q(ui.Text("deux"))))),
		),
		html.Div(ui.Class("row"),
			html.Div(html.H4(ui.Text("Light")), html.H5(ui.Text("Torches")), html.H5(ui.Text("Lanterns")),
				html.H4(ui.Text("Dark")), html.H5(ui.Text("Crypts"))),
			html.Div(html.Ol(ui.Class("toc"), html.Li(ui.Text("Walls")),
				html.Li(
					ui.Text("Floors"),
					html.Ol(html.Li(ui.Text("Stone")), html.Li(ui.Text("Moss"), html.Ol(html.Li(ui.Text("Wet"))))),
				),
				html.Li(ui.Text("Doors")))),
			html.Div(html.Ol(ui.Class("marks", "roman"), ui.Attr("start", "3"), html.Li(ui.Text("three")),
				html.Li(ui.Class("star"), ui.Text("starred")), html.Li(ui.Attr("value", "9"), ui.Text("nine"))),
				html.Ol(ui.Class("marks", "alpha"), ui.Attr("reversed", ""), html.Li(ui.Text("b")), html.Li(ui.Text("a"))),
				html.Ol(ui.Class("marks", "zero"), html.Li(ui.Text("one")), html.Li(ui.Text("two")))),
		),
		designs,
		html.Div(ui.Class("main"), html.Div(ui.Class("requirements"),
			html.P(ui.Text("Where possible, we would like to see mostly CSS 1 & 2 usage.")),
			html.P(ui.Text("We ask that you submit original artwork.")))),
	)
	pages.Run(d, 640, 440)
}
