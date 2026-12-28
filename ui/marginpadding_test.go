package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

// A laid out box's percentage margins and paddings read in px, resolved
// against the inline size of its containing block (a grid item's: its grid
// area), as Chrome's getComputedStyle resolves them; an inline element's
// stay as computed, and a length stays itself.
func TestAPercentageMarginOrPaddingReadsAsLaidOut(t *testing.T) {
	const grid = "display: grid; grid-template-columns: 100px; width: 500px"
	cases := []struct{ name, parent, item, prop, want string }{
		{"grid item padding", grid, "padding-left: 50%", "padding-left", "50px"},
		{"grid item padding top", grid, "padding-top: 50%", "padding-top", "50px"},
		{"grid item margin", grid, "margin-right: 20%", "margin-right", "20px"},
		{"block margin", "width: 400px", "margin-left: 10%", "margin-left", "40px"},
		{"block padding calc", "width: 400px", "padding-bottom: calc(10% + 5px)", "padding-bottom", "45px"},
		{"block length", "width: 400px", "padding-left: 7px", "padding-left", "7px"},
		{"block auto margin", "width: 400px", "width: 100px; margin-left: auto", "margin-left", "300px"},
		{"centred block", "width: 400px", "width: 100px; margin: 0 auto", "margin-right", "150px"},
		{"inline padding", "width: 400px", "display: inline; padding-left: 10%", "padding-left", "10%"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			parent, item := html.Div(), html.Div()
			css.SetStyle(parent, c.parent)
			css.SetStyle(item, c.item)
			parent.Append(item)
			d := usual.Document()
			d.Body().Append(parent)
			d.Layout(geom.V2(800, 600))

			got, _ := css.ComputedValue(d, item, c.prop)

			assert.Equal(t, c.want, got)
		})
	}
}

// A display: none element has no box: its percentage padding reads as
// computed.
func TestAPercentagePaddingOfNoBoxStays(t *testing.T) {
	item := html.Div()
	css.SetStyle(item, "display: none; padding-left: 10%")
	d := usual.Document()
	d.Body().Append(item)
	d.Layout(geom.V2(800, 600))

	got, _ := css.ComputedValue(d, item, "padding-left")

	assert.Equal(t, "10%", got)
}
