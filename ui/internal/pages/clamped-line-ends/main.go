// The ellipsis of a -webkit-line-clamp after whatever ends its last line shown, as Chrome's:
// a word, a line break, a box, the padding of an inline element, in the block's own style.
package main

import (
	"strings"
	"testing/fstest"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/internal/pages"
	"github.com/lantervale/ember/ui/style"
)

const sheet = `
html { background-color: #fff; }
body { margin: 0; font-size: 14px; line-height: 20px; color: #2b2722; }
.at { position: absolute; width: 90px; }
.clamp { display: -webkit-box; -webkit-box-orient: vertical; -webkit-line-clamp: 2; }
.clamp { overflow: hidden; background-color: #ddd6cc; }
.narrow { width: 4px; }
.cut { white-space: nowrap; overflow: hidden; text-overflow: ellipsis; background-color: #d5dde8; }
.pre { white-space: pre; }
.rtl { direction: rtl; }
.middle { text-align: center; }
.end { text-align: right; }
.even { text-align: justify; }
.first::first-line { color: #3c8a4f; }
b { color: #b0493c; font-size: 18px; }
.padded { padding: 0 6px; background-color: #e8c46a; }
.box { display: inline-block; width: 20px; height: 10px; background-color: #3c5a8a; }
.wide { width: 84px; }
`

func main() {
	d := usual.Document(css.Stylesheet(fstest.MapFS{"page.css": {Data: []byte(sheet)}}, "page.css"))
	small := func() *ui.Node { return html.Span(ui.Class("box")) }
	wide := func() *ui.Node { return html.Span(ui.Class("box", "wide")) }
	clamp := func(class string, content ...ui.Arg) *ui.Node {
		return html.Div(append([]ui.Arg{ui.Class(append([]string{"clamp"}, strings.Fields(class)...)...)}, content...)...)
	}
	cut := func(class string, content ...ui.Arg) *ui.Node {
		return html.Div(append([]ui.Arg{ui.Class("cut", class)}, content...)...)
	}
	const after = "stairs"

	for i, shown := range []*ui.Node{
		clamp("", ui.Text("one"), html.Br(), ui.Text("two"), html.Br(), ui.Text(after)),
		clamp("pre", ui.Text("one\ntwo\nthree")),
		clamp("", ui.Text("one"), html.Br(), html.B(ui.Text("two")), html.Br(), ui.Text(after)),
		clamp("", ui.Text("one"), html.Br(), html.B(ui.Text("two"), html.Br()), ui.Text(after)),
		clamp("", ui.Text("one"), html.Br(), html.Br(), ui.Text(after)),
		clamp("", ui.Text("one"), html.Br(), ui.Text("a "), small(), html.Br(), ui.Text(after)),
		clamp("", ui.Text("one"), html.Br(), small(), html.Br(), ui.Text(after)),

		clamp("", ui.Text("one"), html.Br(), html.B(ui.Class("padded"), ui.Text("two")), html.Br(), ui.Text(after)),
		clamp("", ui.Text("one"), html.Br(), ui.Text("lanternlight"), html.Br(), ui.Text(after)),
		clamp("", ui.Text("the old key "), html.B(ui.Text("waits here")), ui.Text(" for the hero")),
		clamp("rtl", ui.Text("one"), html.Br(), ui.Text("two"), html.Br(), ui.Text(after)),
		clamp("rtl", ui.Text("one"), html.Br(), html.B(ui.Text("two")), html.Br(), ui.Text(after)),
		clamp("middle", ui.Text("one"), html.Br(), ui.Text("two"), html.Br(), ui.Text(after)),
		clamp("", html.Div(ui.Text("one")), html.Div(ui.Text("two"), html.Br()), html.Div(ui.Text(after))),

		clamp("end", ui.Text("one"), html.Br(), ui.Text("two"), html.Br(), ui.Text(after)),
		clamp("even", ui.Text("the old key waits here for a hero")),
		clamp("middle", ui.Text("the old key waits here for a hero")),
		clamp("rtl middle", ui.Text("one"), html.Br(), ui.Text("two"), html.Br(), ui.Text(after)),
		clamp("rtl", ui.Text("one"), html.Br(), ui.Text("a "), small(), html.Br(), ui.Text(after)),
		clamp("", ui.Text("one"), html.Br(), ui.Text("two "), small(), small(), small(), html.Br(), ui.Text(after)),
		clamp("", ui.Text("one"), html.Br(), wide(), html.Br(), ui.Text(after)),

		cut("", ui.Text("the lantern swings")),
		cut("", ui.Text("the "), html.B(ui.Text("lantern swings"))),
		cut("", html.B(ui.Text("the lantern swings"))),
		cut("rtl", html.B(ui.Text("the lantern swings"))),
		cut("", ui.Text("the "), small(), small(), small(), ui.Text(after)),
		cut("narrow", ui.Text("the lantern swings")),
		cut("first", ui.Text("the "), html.B(ui.Text("lantern swings"))),
	} {
		d.Body().Append(html.Div(ui.Class("at"), placeOf(i), shown))
	}
	pages.Run(d, 740, 240)
}

// placeOf is where the case at i stands, seven to a row.
func placeOf(i int) ui.Arg {
	column, row := float64(i%7), float64(i/7)

	return ui.Styled(
		style.Left(style.Px(10+column*104)),
		style.Top(style.Px(10+row*56)),
	)
}
