package ui_test

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

// tracksAt is grid-template-columns at progress at through an animation
// from one track list to another, 100s long.
func tracksAt(t *testing.T, from, to string, at float64) string {
	t.Helper()
	delay := strconv.FormatFloat(-at*100, 'f', -1, 64)
	sheet := "@keyframes move { from { grid-template-columns: " + from + " } " +
		"to { grid-template-columns: " + to + " } }\n" +
		"div { animation: move 100s linear " + delay + "s }"
	box := html.Div()
	d := usual.Document(css.CSS(sheet))
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	value, _ := css.ComputedValue(d, box, "grid-template-columns")
	return value
}

func TestGridTracksMoveTrackByTrack(t *testing.T) {
	cases := []struct {
		from, to string
		at       float64
		want     string
		why      string
	}{
		{"1fr 1fr 1fr", "2fr auto 2fr", 0.4, "1.4fr 1fr 1.4fr", "auto flips alone, before halfway"},
		{"1fr 1fr 1fr", "2fr auto 2fr", 0.6, "1.6fr auto 1.6fr", "auto flips alone, from halfway"},
		{"fit-content(10px) fit-content(20px)", "fit-content(20px) max-content", 0.4,
			"fit-content(14px) fit-content(20px)", "fit-content() by its limit"},
		{"minmax(10px, 1fr) minmax(20px, 2fr)", "minmax(20px, 2fr) minmax(30px, auto)", 0.4,
			"minmax(14px, 1.4fr) minmax(24px, 2fr)", "a minmax() breadth by breadth"},
		{"10px 10px 10px", "1fr fit-content(20px) minmax(20px, 2fr)", 0.4, "10px 10px 10px",
			"a size against a minmax(): the whole list flips"},
	}
	for _, c := range cases {
		got := tracksAt(t, c.from, c.to, c.at)

		assert.Equal(t, c.want, got, "%s to %s at %v: %s", c.from, c.to, c.at, c.why)
	}
}

func TestGridTracksAddUpTrackByTrack(t *testing.T) {
	sheet := "@keyframes more { from { grid-template-columns: 100px 1fr } " +
		"to { grid-template-columns: 100px 1fr } }\n" +
		"div { grid-template-columns: 50px 2fr; animation: more 100s linear -50s; animation-composition: add }"
	box := html.Div()
	d := usual.Document(css.CSS(sheet))
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	value, _ := css.ComputedValue(d, box, "grid-template-columns")

	assert.Equal(t, "150px 3fr", value)
}
