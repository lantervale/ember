package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

// addedTracks is grid-template-columns of underlying with an animation
// from and to the same tracks added to it, halfway through.
func addedTracks(t *testing.T, underlying, added string) string {
	t.Helper()
	sheet := "@keyframes more { from { grid-template-columns: " + added + " } " +
		"to { grid-template-columns: " + added + " } }\n" +
		"div { grid-template-columns: " + underlying + "; animation: more 100s linear -50s; " +
		"animation-composition: add }"
	box := html.Div()
	d := usual.Document(css.CSS(sheet))
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	value, _ := css.ComputedValue(d, box, "grid-template-columns")
	return value
}

func TestTracksAddUpBreadthByBreadth(t *testing.T) {
	assert.Equal(t, "2fr 1fr", addedTracks(t, "1fr auto", "1fr 1fr"), "auto takes what is added")
	assert.Equal(t, "2fr auto", addedTracks(t, "1fr 1fr", "1fr auto"), "what is added takes auto's place")
	assert.Equal(t, "fit-content(10px) fit-content(40px)",
		addedTracks(t, "fit-content(5px) fit-content(20px)", "fit-content(5px) fit-content(20px)"), "limits add up")
	assert.Equal(t, "minmax(10px, 2fr)", addedTracks(t, "minmax(5px, 1fr)", "minmax(5px, 1fr)"))
}
