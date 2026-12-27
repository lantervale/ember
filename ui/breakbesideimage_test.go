package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

const boxesInLine = `
.line {
  width: 50px;
  font-size: 10px;
  line-height: 10px;
}
.nowrap {
  white-space: nowrap;
}
.box {
  display: inline-block;
  width: 40px;
  height: 10px;
  vertical-align: bottom;
}
.wide {
  width: 80px;
}
.normal {
  white-space: normal;
}`

// heightInLine is the height of content in a block of lines of 10px, with room for one
// box of 40px on each.
func heightInLine(content ...ui.Arg) float32 {
	line := html.Div(append(content, ui.Class("line"))...)
	d := usual.Document(css.CSS(boxesInLine))
	d.Body().Append(line)
	d.Layout(geom.V2(400, 300))
	at, _ := d.BoxOf(line)

	return at.H
}

// The heights are Chrome 158's, but for the forced break and the zero-width space, which
// were not measured there.
func TestALineBreaksBetweenTwoElementsWhereTheOneThatHoldsBothOrEachWraps(t *testing.T) {
	t.Parallel()

	image := func() *ui.Node { return html.Span(ui.Class("box")) }
	nowrap, normal := ui.Class("nowrap"), ui.Class("normal")

	for name, c := range map[string]struct {
		content []ui.Arg
		height  float32
	}{
		"the block wraps, whatever the two say": {
			content: []ui.Arg{html.Span(nowrap, image()), html.Span(nowrap, ui.Text("word"))},
			height:  20,
		},
		"a word that does not wrap, before an image": {
			content: []ui.Arg{html.Span(nowrap, ui.Text("longword")), image()},
			height:  20,
		},
		"the element that holds both images does not wrap": {
			content: []ui.Arg{html.Span(nowrap, image(), image())},
			height:  10,
		},
		"only the second is in an element that wraps": {
			content: []ui.Arg{html.Span(nowrap, image(), html.Span(normal, ui.Text("word")))},
			height:  10,
		},
		"each is in one that wraps, in one that does not": {
			content: []ui.Arg{html.Span(nowrap, html.Span(normal, image()), html.Span(normal, ui.Text("word")))},
			height:  20,
		},
		"an image wider than the line, before a forced break": {
			content: []ui.Arg{html.Span(ui.Class("box", "wide")), html.Br(), html.Span(ui.Class("box", "wide"))},
			height:  20,
		},
		"a zero-width space that wraps, in an element that does not": {
			content: []ui.Arg{html.Span(
				nowrap,
				ui.Text("breakable"),
				html.Span(normal, ui.Text("\u200b")),
				ui.Text("breakable"),
			)},
			height: 20,
		},
	} {
		assert.InDelta(t, c.height, heightInLine(c.content...), 0.01, name)
	}
}
