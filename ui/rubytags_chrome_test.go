//go:build chrome

package ui_test

import (
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestRubyElementsLookAsChromes lays ruby, rt and rp out in their
// default style: each rt over its base at half the font size, an rp
// hidden, and two pairs in one ruby, text round them. The width of an rb
// and of an rtc are ui's own (docs/05-ui/10-missing.md).
func TestRubyElementsLookAsChromes(t *testing.T) {
	d := usual.Document(css.CSS(`
body {
  margin: 0;
  padding: 8px;
  font-size: 20px;
}

div {
  width: 400px;
}
`))
	// paren is an rp round an annotation.
	paren := func(text string) *ui.Node {
		return html.Rp(ui.Text(text))
	}
	rt := func(text string) *ui.Node {
		return html.Rt(ui.Text(text))
	}
	pairs := html.Ruby(
		ui.Text("one"),
		paren("("),
		rt("first"),
		paren(")"),
		ui.Text("two"),
		paren("("),
		rt("2nd"),
		paren(")"),
	)
	wide := html.Ruby(
		ui.Text("base"),
		rt("annotation"),
	)
	narrow := html.Ruby(
		ui.Text("under"),
		rt("over"),
	)

	d.Body().Append(
		html.Div(
			ui.Text("a "),
			pairs,
			ui.Text(" b"),
		),
		html.Div(wide),
		html.Div(
			narrow,
			ui.Text(" text"),
		),
	)
	size := geom.V2(500, 300)
	rep := uichrome.MatchScaled(t, d, size, 1)

	t.Logf("%d boxes, max delta %.3f pt", rep.Boxes, rep.MaxDelta)
}
