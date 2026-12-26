package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// Items of a grid's writing mode aligned on their baselines across a column synthesize
// them from their edge on the line-under side of lines running across the grid's, as
// Chrome does in WPT's baseline-alignment-affects-intrinsic-size: their left in a
// horizontal grid, their bottom in a vertical one.
func TestGridItemsSynthesizeColumnBaselinesOnTheLineUnderSide(t *testing.T) {
	cases := []struct {
		mode      string
		short     string
		long      string
		wantShort geom.Vec2
		wantGrid  geom.Vec2
	}{
		{
			mode:      "horizontal-tb",
			short:     "width: 20px; height: 10px",
			long:      "width: 40px; height: 10px",
			wantShort: geom.V2(0, 0),
			wantGrid:  geom.V2(40, 20),
		},
		{
			mode:      "vertical-lr",
			short:     "width: 10px; height: 20px",
			long:      "width: 10px; height: 40px",
			wantShort: geom.V2(0, 20),
			wantGrid:  geom.V2(20, 40),
		},
		{
			mode:      "vertical-rl",
			short:     "width: 10px; height: 20px",
			long:      "width: 10px; height: 40px",
			wantShort: geom.V2(10, 20),
			wantGrid:  geom.V2(20, 40),
		},
	}
	for _, c := range cases {
		t.Run(c.mode, func(t *testing.T) {
			short := html.Div(css.Style(c.short))
			long := html.Div(css.Style(c.long))
			grid := html.Div(
				css.Style("display: grid; float: left; justify-items: baseline; writing-mode: "+c.mode),
				short,
				long,
			)
			d := usual.Document(ui.BrowserSheets())
			d.Body().Append(grid)
			d.Layout(geom.V2(800, 600))

			g, ok := d.BoxesOf(grid)
			require.True(t, ok)
			s, ok := d.BoxesOf(short)
			require.True(t, ok)
			assert.InDelta(t, c.wantGrid.X, g.Border.W, 0.01)
			assert.InDelta(t, c.wantGrid.Y, g.Border.H, 0.01)
			assert.InDelta(t, c.wantShort.X, s.Border.X-g.Border.X, 0.01)
			assert.InDelta(t, c.wantShort.Y, s.Border.Y-g.Border.Y, 0.01)
		})
	}
}
