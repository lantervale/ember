package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

// computedTracks is the longhand name of a box that is no grid, of font
// size 40px, given value.
func computedTracks(t *testing.T, name, value string) string {
	t.Helper()
	box := html.Div(css.Style("font-size: 40px; " + name + ": " + value))
	d := usual.Document()
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	got, _ := css.ComputedValue(d, box, name)
	return got
}

func TestTrackListsComputeFromTheStyle(t *testing.T) {
	cases := []struct{ name, value, want string }{
		{"grid-template-columns", "[a] 1em repeat(1, 2em [b] 3em) 4em [d]", "[a] 40px repeat(1, 80px [b] 120px) 160px [d]"},
		{"grid-template-rows", "1px repeat(1, 2px) 3px", "1px repeat(1, 2px) 3px"},
		{"grid-auto-columns", "calc(10px - 0.5em)", "0px"},
		{"grid-auto-rows", "minmax(calc(10px - 0.5em), max-content)", "minmax(0px, max-content)"},
		{"grid-auto-columns", "fit-content(calc(10px - 0.5em))", "fit-content(0px)"},
	}
	for _, c := range cases {
		assert.Equal(t, c.want, computedTracks(t, c.name, c.value), "%s: %s", c.name, c.value)
	}
}
