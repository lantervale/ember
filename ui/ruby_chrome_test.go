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

// TestARubyStandsItsAnnotationsOverItsBasesAsChromes lays rubies out of
// spans whose display is ruby and ruby-text: each annotation over its
// base, the pair as wide as the wider, the line taller by what the
// annotation stands above it, at line heights that hold it and one that
// does not; a ruby of several pairs, an annotation narrower than its
// base, a base without annotation, annotations under their bases, and
// text round them. The body is padded, not margined, and no line stands
// after one whose leading would hold the annotation: Chrome lets an
// annotation reach into the margin above its line and into the leading
// of the line before (docs/05-ui/10-missing.md).
func TestARubyStandsItsAnnotationsOverItsBasesAsChromes(t *testing.T) {
	d := usual.Document(css.CSS(`
body {
  margin: 0;
  padding: 8px;
  font-size: 20px;
}

div {
  width: 400px;
}

.r {
  display: ruby;
}

.t {
  display: ruby-text;
  font-size: 50%;
}

.under {
  ruby-position: under;
}

.tall {
  line-height: 40px;
}

.short {
  line-height: 20px;
}
`))
	// pair is a ruby of one base and its annotation.
	pair := func(base, annotation string) *ui.Node {
		rt := html.Span(
			ui.Class("t"),
			ui.Text(annotation),
		)

		return html.Span(
			ui.Class("r"),
			ui.Text(base),
			rt,
		)
	}
	rt := func(text string) *ui.Node {
		return html.Span(
			ui.Class("t"),
			ui.Text(text),
		)
	}
	pairs := html.Span(
		ui.Class("r"),
		ui.Text("one"),
		rt("1"),
		ui.Text("two"),
		rt("2"),
		ui.Text("three"),
		rt("3"),
	)
	alone := html.Span(
		ui.Class("r"),
		ui.Text("alone"),
	)

	d.Body().Append(
		html.Div(
			ui.Text("before "),
			pair("base", "ann"),
			ui.Text(" after"),
		),
		html.Div(pair("wide base", "ann")),
		html.Div(
			ui.Class("short"),
			pair("base", "ann"),
			ui.Text(" taller"),
		),
		html.Div(pairs),
		html.Div(alone),
		html.Div(
			ui.Class("under"),
			pair("base", "under"),
			ui.Text(" after"),
		),
		html.Div(
			ui.Class("tall"),
			pair("base", "ann"),
			ui.Text(" held by the leading"),
		),
		html.Div(ui.Text("plain line")),
	)
	size := geom.V2(500, 400)
	rep := uichrome.MatchScaled(t, d, size, 1)

	t.Logf("%d boxes, max delta %.3f pt", rep.Boxes, rep.MaxDelta)
}
