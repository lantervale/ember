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

// A float in the second line beside a drop cap goes under the cap on the cap's side, and
// stays in its line on the other.
func TestAFloatOnADropCapsSideGoesUnderIt(t *testing.T) {
	t.Parallel()

	under := floatBesideCap("left")
	assert.InDelta(t, 0, under.X, 0.01)
	assert.Greater(t, under.Y, float32(50))

	beside := floatBesideCap("right")
	assert.InDelta(t, 200-24, beside.X, 0.01)
	assert.InDelta(t, 20, beside.Y, 0.01)
}

// It goes under the cap, not under a taller float that stands before the paragraph.
func TestAFloatBesideADropCapGoesUnderNoOtherFloat(t *testing.T) {
	t.Parallel()
	doc := usual.Document(css.CSS(`
		body { margin: 0; }
		p { margin: 0; width: 300px; font: 16px/20px Go; }
		p::first-letter { initial-letter: 3; }
		b { float: left; width: 24px; height: 12px; }
		i { float: left; width: 40px; height: 150px; }
	`))
	float := html.B()
	doc.Body().Append(
		html.I(),
		html.P(
			ui.Text("Xe ab"),
			html.Br(),
			ui.Text("ab "),
			float,
			ui.Text("ab ab ab"),
		),
	)
	doc.Layout(geom.V2(400, 400))

	at := doc.BorderBox(float)
	assert.InDelta(t, 40, at.X, 0.01)
	assert.InDelta(t, 56, at.Y, 1)
}

// floatBesideCap is where a float to side goes in a paragraph 200px wide, from the second of
// the three lines beside its drop cap.
func floatBesideCap(side string) geom.Rect {
	doc := usual.Document(css.CSS(`
		body { margin: 0; }
		p { margin: 0; width: 200px; font: 16px/20px Go; }
		p::first-letter { initial-letter: 3; }
		b { float: ` + side + `; width: 24px; height: 12px; }
	`))
	float := html.B()
	doc.Body().Append(html.P(
		ui.Text("Xe ab ab ab ab ab"),
		html.Br(),
		ui.Text("ab "),
		float,
		ui.Text("ab ab ab ab ab ab ab ab ab ab ab ab ab ab"),
	))
	doc.Layout(geom.V2(400, 400))

	return doc.BorderBox(float)
}
