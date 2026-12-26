package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

// borderShapeAt is border-shape halfway through an animation from one
// value to another.
func borderShapeAt(t *testing.T, from, to string) string {
	t.Helper()
	sheet := "@keyframes move { from { border-shape: " + from + " } to { border-shape: " + to + " } }\n" +
		"div { animation: move 100s linear -50s }"
	box := html.Div()
	d := usual.Document(css.CSS(sheet))
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	value, _ := css.ComputedValue(d, box, "border-shape")
	return value
}

func TestABorderShapeComputesWithoutItsDefaultBoxes(t *testing.T) {
	box := html.Div(css.Style("border-shape: circle(10px at 10px 20px) border-box circle(5px) padding-box"))
	d := usual.Document()
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	value, _ := css.ComputedValue(d, box, "border-shape")

	assert.Equal(t, "circle(10px at 10px 20px) circle(5px)", value)
}

func TestBorderShapesMoveShapeByShape(t *testing.T) {
	cases := []struct{ from, to, want, why string }{
		{"circle(10px at 10px 10px)", "circle(30px at 30px 30px)", "circle(20px at 20px 20px)", "one shape"},
		{"circle(20px at 10px 20px) circle(10px at 10px 20px)", "circle(40px at 30px 40px) circle(20px at 30px 40px)",
			"circle(30px at 20px 30px) circle(15px at 20px 30px)", "two shapes"},
		{"circle(20px at 10px 20px)", "circle(40px at 30px 40px) half-border-box circle(40px at 30px 40px) half-border-box",
			"circle(30px at 20px 30px) half-border-box circle(30px at 20px 30px) half-border-box",
			"the missing inner shape is the outer one"},
		{"circle() border-box circle() content-box", "circle() content-box circle() border-box",
			"circle() content-box circle() border-box", "other boxes flip halfway"},
	}
	for _, c := range cases {
		assert.Equal(t, c.want, borderShapeAt(t, c.from, c.to), c.why)
	}
}
