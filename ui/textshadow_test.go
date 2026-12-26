package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

func computedTextShadow(t *testing.T, sheet string) string {
	t.Helper()
	box := html.Div()
	d := usual.Document(css.CSS(sheet))
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	value, _ := css.ComputedValue(d, box, "text-shadow")

	return value
}

func TestTextShadowComputesColourFirstInPixels(t *testing.T) {
	sheet := "div { color: blue; text-shadow: 1px 2px red, currentcolor 0.5em 0 }"

	assert.Equal(t, "#ff0000 1px 2px 0px, #0000ff 8px 0px 0px", computedTextShadow(t, sheet))
	assert.Equal(t, "none", computedTextShadow(t, "div {}"))
}

func TestTextShadowMovesItsColourAndLengths(t *testing.T) {
	sheet := "@keyframes s { from { text-shadow: orange 10px 30px 10px } to { text-shadow: green 20px 20px 20px } }\n" +
		"div { animation: s 100s linear -30s }"

	assert.Equal(t, "#b39a00 13px 27px 13px", computedTextShadow(t, sheet))
}
