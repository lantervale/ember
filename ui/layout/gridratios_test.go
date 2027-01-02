package layout_test

import (
	"bytes"
	"image"
	"image/png"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestItemsWithARatioAreSized holds the size of an item with an aspect-ratio, and the height of its grid, to
// what Chrome gives them: TestItemsWithARatioAreSizedAsInChrome asks it.
func TestItemsWithARatioAreSized(t *testing.T) {
	tests := map[string]struct {
		item   string
		size   geom.Vec2
		height float32
	}{
		"its content passes the ratio's height": {
			item:   "aspect-ratio: 2",
			size:   geom.V2(100, 80),
			height: 80,
		},
		"the ratio is higher than its content": {
			item:   "aspect-ratio: 1",
			size:   geom.V2(100, 100),
			height: 100,
		},
		"a min-height holds it to the ratio": {
			item:   "aspect-ratio: 2; min-height: 0",
			size:   geom.V2(100, 50),
			height: 50,
		},
		"a scroller is held to the ratio": {
			item:   "aspect-ratio: 2; overflow: hidden",
			size:   geom.V2(100, 50),
			height: 50,
		},
		"a min-height does not widen a width that is set": {
			item:   "width: 70px; min-height: 40px; aspect-ratio: 2",
			size:   geom.V2(70, 40),
			height: 40,
		},
		"the padding lies outside the ratio of a content box": {
			item:   "box-sizing: content-box; aspect-ratio: 1; padding: 0 10px; min-height: 0",
			size:   geom.V2(100, 80),
			height: 80,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			d := usual.Document()
			held := html.Div(css.Style("width: 20px; height: 80px"))
			item := html.Div(css.Style(tt.item), held)
			grid := html.Div(css.Style("display: grid; grid-template-columns: 100px"), item)
			d.Body().Append(grid)

			d.Layout(geom.V2(800, 600))

			const near = 0.02
			assert.InDelta(t, tt.size.X, d.BorderBox(item).W, near, "the item's width")
			assert.InDelta(t, tt.size.Y, d.BorderBox(item).H, near, "the item's height")
			assert.InDelta(t, tt.height, d.BorderBox(grid).H, near, "the grid's height")
		})
	}
}

// TestABlockMayPassItsRatio holds a block of an aspect-ratio to its content's height where that is higher.
func TestABlockMayPassItsRatio(t *testing.T) {
	for style, height := range map[string]float32{
		"max-width: 50px; aspect-ratio: 1":                80,
		"max-width: 50px; aspect-ratio: 1; min-height: 0": 50,
		"float: left; max-width: 50px; aspect-ratio: 1":   80,
	} {
		t.Run(style, func(t *testing.T) {
			d := usual.Document()
			held := html.Div(css.Style("width: 20px; height: 80px"))
			box := html.Div(css.Style(style), held)
			d.Body().Append(box)

			d.Layout(geom.V2(800, 600))

			assert.InDelta(t, height, d.BorderBox(box).H, 0.02)
		})
	}
}

// TestAMaxWidthHoldsTheRatiosHeight holds to the ratio, by their max-width, a picture in a grid and an item of
// a flex column.
func TestAMaxWidthHoldsTheRatiosHeight(t *testing.T) {
	t.Run("a picture in a grid", func(t *testing.T) {
		var wide bytes.Buffer
		require.NoError(t, png.Encode(&wide, image.NewGray(image.Rect(0, 0, 100, 40))))
		fsys := fstest.MapFS{"wide.png": {Data: wide.Bytes()}}
		d := usual.Document(ui.Images(fsys))
		picture := html.Img(
			ui.Attr("src", "wide.png"),
			css.Style("width: 100%; max-width: 90px; aspect-ratio: 1"),
		)
		grid := html.Div(css.Style("display: grid; width: 400px"), picture)
		d.Body().Append(grid)

		d.Layout(geom.V2(800, 600))

		assert.InDelta(t, 90, d.BorderBox(picture).W, 0.02)
		assert.InDelta(t, 90, d.BorderBox(picture).H, 0.02)
		assert.InDelta(t, 90, d.BorderBox(grid).H, 0.02, "its row")
	})

	t.Run("an item of a flex column", func(t *testing.T) {
		d := usual.Document()
		held := html.Div(css.Style("width: 20px; height: 80px"))
		item := html.Div(css.Style("max-width: 90px; aspect-ratio: 2"), held)
		d.Body().Append(html.Div(css.Style("display: flex; flex-direction: column; width: 400px"), item))

		d.Layout(geom.V2(800, 600))

		assert.InDelta(t, 90, d.BorderBox(item).W, 0.02)
		assert.InDelta(t, 45, d.BorderBox(item).H, 0.02)
	})
}
