package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

// insetsOf lays out a 200×100 container holding n and reads n's four
// sides.
func insetsOf(t *testing.T, container string, style string) [4]string {
	t.Helper()
	box := html.Div(css.Style(style))
	holderStyle := "box-sizing: content-box; width: 200px; height: 100px; padding: 5px; border: 2px solid; " + container
	holder := html.Div(css.Style(holderStyle), box)
	d := usual.Document()
	d.Body().Append(holder)
	d.Layout(geom.V2(800, 600))

	var sides [4]string
	for i, name := range []string{"top", "right", "bottom", "left"} {
		sides[i], _ = css.ComputedValue(d, box, name)
	}
	return sides
}

func TestARelativeBoxsAutoSideIsTheOppositeNegated(t *testing.T) {
	sides := insetsOf(t, "", "position: relative; bottom: 3px; right: 10%")

	assert.Equal(t, [4]string{"-3px", "20px", "3px", "-20px"}, sides)
}

func TestARelativeBoxWithNoInsetsIsAtZero(t *testing.T) {
	sides := insetsOf(t, "", "position: relative")

	assert.Equal(t, [4]string{"0px", "0px", "0px", "0px"}, sides)
}

func TestAnAbsoluteBoxsSidesAreWhereLayoutPlacedIt(t *testing.T) {
	sides := insetsOf(t, "position: relative", "position: absolute; top: 10%; left: 4px; width: 50px; height: 20px")

	assert.Equal(t, [4]string{"11px", "156px", "79px", "4px"}, sides, "in a padding box of 210×110")
}

func TestAnAbsoluteBoxGivenBothSidesReadsThemResolved(t *testing.T) {
	sides := insetsOf(t, "position: relative", "position: absolute; inset: 100%; width: 0; height: 0")

	assert.Equal(t, [4]string{"110px", "210px", "110px", "210px"}, sides)
}

func TestAStickyBoxKeepsItsAutoSides(t *testing.T) {
	sides := insetsOf(t, "", "position: sticky; top: 10%")

	assert.Equal(t, [4]string{"10px", "auto", "auto", "auto"}, sides)
}

func TestAStaticBoxReadsItsSidesAsComputed(t *testing.T) {
	sides := insetsOf(t, "", "top: 10%")

	assert.Equal(t, [4]string{"10%", "auto", "auto", "auto"}, sides)
}

func TestAnInsetFromLayoutIsWrittenWithoutFloatNoise(t *testing.T) {
	sides := insetsOf(t, "position: relative", "position: absolute; top: 0; left: 0; right: 20.7px; bottom: 20.7px; "+
		"width: auto; height: auto")

	assert.Equal(t, "20.7px", sides[1])
	assert.Equal(t, "20.7px", sides[2])
}
