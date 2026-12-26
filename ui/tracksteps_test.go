package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

// transitionedTracks is grid-template-columns 40s into a 100s
// transition from one track list to another.
func transitionedTracks(t *testing.T, from, to string) string {
	t.Helper()
	box := html.Div(css.Style("grid-template-columns: " + from))
	d := usual.Document()
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	css.SetStyle(box, "grid-template-columns: "+to+"; transition: all 100s linear -40s")
	value, _ := css.ComputedValue(d, box, "grid-template-columns")
	return value
}

func TestASizeAgainstAMinmaxStepsTheWholeTrackList(t *testing.T) {
	got := transitionedTracks(t, "10px 10px 10px", "1fr 20px minmax(20px, 2fr)")

	assert.Equal(t, "10px 10px 10px", got, "the transition runs, the list stepping halfway")
}

func TestATrackListWithAnAutoRepeatDoesNotTransition(t *testing.T) {
	got := transitionedTracks(t, "10px repeat(auto-fill, 25px)", "20px repeat(auto-fill, 35px)")

	assert.Equal(t, "20px repeat(auto-fill, 35px)", got, "no transition runs")
}
