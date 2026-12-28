package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

func TestABoxShadowIsWrittenColourFirstWithItsFourLengths(t *testing.T) {
	box := html.Div(css.Style("box-shadow: 1px 2px rgb(10, 20, 30), inset 3px 4px 5px 6px blue"))
	d := usual.Document()
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	value, _ := css.ComputedValue(d, box, "box-shadow")

	assert.Equal(t, "#0a141e 1px 2px 0px 0px, #0000ff 3px 4px 5px 6px inset", value)
}

func TestABoxShadowIsTheTransitionsValueWhileItRuns(t *testing.T) {
	box := html.Div(css.Style("box-shadow: 0px 0px black"))
	d := usual.Document()
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	css.SetStyle(box, "box-shadow: 10px 20px 30px 40px black; transition: all 100s linear -30s")
	value, _ := css.ComputedValue(d, box, "box-shadow")

	assert.Equal(t, "#000000 3px 6px 9px 12px", value, "30% of the way from none of each length")
}

func TestABoxShadowAnimationAddsAShadowToTheUnderlyingOnes(t *testing.T) {
	sheet := "@keyframes lift { from { box-shadow: 10px 10px red } to { box-shadow: 20px 20px red } }\n" +
		"div { box-shadow: 1px 1px blue; animation: lift 100s linear -50s; animation-composition: add }"
	box := html.Div()
	d := usual.Document(css.CSS(sheet))
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	value, _ := css.ComputedValue(d, box, "box-shadow")

	assert.Equal(t, "#0000ff 1px 1px 0px 0px, #ff0000 15px 15px 0px 0px", value, "add appends the shadow lists")
}
