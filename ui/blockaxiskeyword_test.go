package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui"
)

// A min-height or max-height of min-content, max-content or fit-content is its initial value
// in the block axis, as CSS Sizing has it and Chrome lays it out: a picture flex item of
// min-height: min-content in a column flexbox of height 0 keeps its content-based minimum,
// 50px for a 300 by 150 picture stretched to 100px, as WPT's
// flex-minimum-height-flex-items-023 draws it.
func TestABlockAxisContentKeywordLimitIsItsInitialValue(t *testing.T) {
	picture := ui.Img(ui.Attr("src", pictureOf(t, 300, 150)), ui.Style("min-height: min-content; height: 100px"))
	flexbox := ui.Div(ui.Style("display: flex; flex-direction: column; width: 100px; height: 0px"), picture)
	d := ui.NewDocument(ui.BrowserSheets())
	d.Body().Append(flexbox)
	d.Layout(geom.V2(800, 600))

	box, ok := d.BoxesOf(picture)
	require.True(t, ok)
	assert.InDelta(t, 50, box.Border.H, 0.01)
}
