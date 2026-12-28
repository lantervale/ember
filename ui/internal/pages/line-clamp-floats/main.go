// The floats that hang below the last line of a line-clamp, as Chrome behind its CSSLineClamp
// flag: each is cut at the end of the clamp's content box, and open on its other sides.
// What is no float of the clamp's own flow is drawn whole.
package main

import (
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
body { margin: 0; font-size: 12px; line-height: 20px; color: #2b2722; }
.at { position: absolute; }
.clamp { line-clamp: 2; width: 80px; background-color: #ddd6cc; }
.auto { line-clamp: auto; max-height: 40px; }
.padded { padding-bottom: 12px; border-bottom: 6px solid #3c5a8a; }
.tall { height: 60px; }
.on-the-right { writing-mode: vertical-rl; width: auto; height: 60px; }
.on-the-left { writing-mode: vertical-lr; width: auto; height: 60px; }
.turned { transform: rotate(20deg); }
.f { float: left; width: 20px; height: 90px; background-color: #b0493c; }
.wide { width: 80px; height: 20px; }
.above { margin-top: -10px; }
.moved { position: relative; top: -10px; height: 60px; }
.faint { opacity: 0.5; }
.shaded { height: 36px; box-shadow: 0 0 0 6px #3c5a8a; }
.root { display: flow-root; height: 10px; }
.block { width: 20px; height: 90px; margin-bottom: -80px; background-color: #3c8a4f; }
.placed { position: absolute; width: 8px; height: 80px; background-color: #3c5a8a; }
.lower { position: relative; top: 10px; background-color: #e8c46a; }
`

func main() {
	d := usual.Document(css.Stylesheet(fstest.MapFS{"page.css": {Data: []byte(sheet)}}, "page.css"))
	float := func(classes ...string) *ui.Node {
		return html.Div(ui.Class(append([]string{"f"}, classes...)...))
	}
	clamp := func(class string, first *ui.Node) *ui.Node {
		return html.Div(ui.Class("clamp", class), first, ui.Text("lantern stairs keeper"))
	}
	holding := func(class string, first *ui.Node) *ui.Node {
		return html.Div(ui.Class("clamp"), html.Div(ui.Class(class), first, ui.Text("lantern stairs keeper")))
	}
	relativeFloat := float("moved")
	relativeFloat.Append(html.Div(ui.Class("placed")))
	plainFloat := float()
	plainFloat.Append(html.Div(ui.Class("placed")))

	for i, shown := range []*ui.Node{
		clamp("", float()),
		html.Div(ui.Class("clamp"), float(), ui.Text("lantern stairs")),
		clamp("auto", float()),
		clamp("padded", float()),
		clamp("tall", float()),
		clamp("", float("above")),
		clamp("", relativeFloat),
		clamp("", plainFloat),
		clamp("", float("faint")),
		clamp("", float("shaded")),
		clamp("turned", float()),
		clamp("", html.Div(ui.Class("root"), float())),
		clamp("", html.Div(ui.Class("block"))),
		holding("", float()),
		holding("lower", float()),
		holding("faint", float()),
		clamp("on-the-right", float("wide")),
		clamp("on-the-left", float("wide")),
	} {
		d.Body().Append(html.Div(ui.Class("at"), placeOf(i), shown))
	}
	pages.Run(d, 720, 400)
}

// placeOf is where the case at i stands, seven to a row.
func placeOf(i int) ui.Arg {
	column, row := float64(i%7), float64(i/7)

	return ui.Styled(
		style.Left(style.Px(20+column*100)),
		style.Top(style.Px(20+row*130)),
	)
}
