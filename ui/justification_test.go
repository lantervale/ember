package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

func computedJustification(t *testing.T, sheet, property string) string {
	t.Helper()
	box := html.Div()
	d := usual.Document(css.CSS(sheet))
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	value, _ := css.ComputedValue(d, box, property)

	return value
}

func TestTextAlignLastAndTextJustifyComputeToTheirKeywords(t *testing.T) {
	for _, c := range []struct{ sheet, property, want string }{
		{"div { text-align-last: Match-Parent }", "text-align-last", "match-parent"},
		{"div { text-align-last: none }", "text-align-last", "auto"},
		{"body { text-align-last: end }", "text-align-last", "end"},
		{"div { text-justify: distribute }", "text-justify", "inter-character"},
		{"div { text-justify: inter-word }", "text-justify", "inter-word"},
		{"div { text-justify: normal }", "text-justify", "auto"},
	} {
		got := computedJustification(t, c.sheet, c.property)

		assert.Equal(t, c.want, got, c.sheet)
	}
}

func TestTextAlignLastFlipsHalfwayWhileItMoves(t *testing.T) {
	sheet := "@keyframes last { from { text-align-last: start } to { text-align-last: center } }\n" +
		"div { animation: last 100s linear -60s }"

	got := computedJustification(t, sheet, "text-align-last")

	assert.Equal(t, "center", got)
}
