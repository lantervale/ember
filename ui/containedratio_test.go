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

// A column flex item sized by its aspect ratio and contained in size
// keeps the height its ratio gives it, its content overflowing, and its
// children's cqh read that height, as Chrome lays out WPT's
// flex-basis-with-container-type.
func TestASizeContainedRatioDoesNotGrowToItsContent(t *testing.T) {
	inner := html.Div(css.Style("width: 100%; height: 100cqh"))
	tall := html.Div(css.Style("height: 600px"))
	queried := html.Div(css.Style("aspect-ratio: 1; container-type: size"), inner)
	contained := html.Div(css.Style("aspect-ratio: 1; contain: size"), tall)
	d := usual.Document(ui.BrowserSheets())
	d.Body().Append(
		html.Div(css.Style("display: flex; flex-direction: column; width: 100px"), queried),
		html.Div(css.Style("display: flex; flex-direction: column; width: 100px"), contained),
	)
	d.Layout(geom.V2(800, 600))

	for _, n := range []*ui.Node{queried, inner, contained} {
		b, ok := d.BoxesOf(n)
		require.True(t, ok)
		assert.InDelta(t, 100, b.Border.H, 0.01)
	}
}
