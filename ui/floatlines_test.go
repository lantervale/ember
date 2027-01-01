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

// A box as wide as its content counts a float with the line it stands on, and not with those
// before and after a forced break.
func TestABoxAsWideAsItsContentCountsAFloatOnItsLine(t *testing.T) {
	t.Parallel()
	float := func(width string) *ui.Node { return html.I(css.Style("width: " + width)) }
	word := func(width string) *ui.Node { return html.B(css.Style("width: " + width)) }

	assert.InDelta(t, 100, wantedWidth(float("40px"), word("60px")), 0.01)
	assert.InDelta(t, 60, wantedWidth(float("40px"), word("10px"), html.Br(), word("60px")), 0.01)
	assert.InDelta(t, 90, wantedWidth(word("50px"), html.Br(), word("20px"), float("40px"), float("30px")), 0.01)
	assert.InDelta(t, 55, wantedWidth(float("40px"), html.Br(), float("55px")), 0.01)
}

// On one line a float that clears the side of the float before it starts a new row, and one
// that clears the other side does not.
func TestABoxAsWideAsItsContentCountsTheWidestRowOfItsFloats(t *testing.T) {
	t.Parallel()
	float := func(style string) *ui.Node { return html.I(css.Style(style)) }
	word := func(width string) *ui.Node { return html.B(css.Style("width: " + width)) }

	assert.InDelta(t, 80, wantedWidth(float("width: 70px"), float("width: 40px; clear: left"), word("10px")), 0.01)
	assert.InDelta(t, 120, wantedWidth(float("width: 70px"), float("width: 40px; clear: right"), word("10px")), 0.01)
}

// wantedWidth is how wide a box of that content wants to be, its floats and words boxes.
func wantedWidth(content ...ui.Arg) float32 {
	doc := usual.Document(css.CSS(`
		div { width: max-content; }
		b { display: inline-block; height: 12px; }
		i { float: left; height: 12px; }
	`))
	box := html.Div(content...)
	doc.Body().Append(box)
	doc.Layout(geom.V2(800, 400))

	return doc.BorderBox(box).W
}
