package paint

import (
	"image"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
)

func TestTilesAreThoseWithSomethingShown(t *testing.T) {
	size, tile := image.Pt(1000, 900), image.Pt(512, 256)

	assert.Equal(t, []image.Rectangle{
		image.Rect(0, 256, 512, 512), image.Rect(512, 256, 1000, 512),
		image.Rect(0, 512, 512, 768), image.Rect(512, 512, 1000, 768),
	}, tilesOf(size, image.Rect(-50, 300, 600, 513), tile), "cut to the picture, from its own corner")
	assert.Empty(t, tilesOf(size, image.Rect(1000, 0, 1200, 900), tile), "beside it")
	assert.Len(t, tilesOf(image.Pt(1<<20, 1<<20), image.Rect(0, 0, 1<<20, 1<<20), tile), maxShapeTiles+1,
		"no more are counted than it takes to know there are too many")
}

func TestATileIsAsWideAsTheWindowAndAQuarterAsHighInSteps(t *testing.T) {
	assert.Equal(t, image.Pt(2304, 384), tileFor(geom.Rect{W: 1024, H: 595}, 2))
	assert.Equal(t, image.Pt(2304, 384), tileFor(geom.Rect{W: 1060, H: 610}, 2), "a window resized a little")
}

func TestABackgroundOfShapesLargerThanTheWindowIsPaintedInTilesInView(t *testing.T) {
	window := Viewport(geom.Rect{W: 200, H: 100})
	for name, c := range map[string]struct {
		width, height float32
		tiled         bool
		want          int
	}{
		"as large as the window": {width: 200, height: 100, tiled: true},
		"higher":                 {width: 200, height: 1000, tiled: true, want: 1},
		"higher, without tiles":  {width: 200, height: 1000},
	} {
		t.Run(name, func(t *testing.T) {
			i := &icon{tiled: c.tiled}
			rec := shapesOf(i, withIcon(c.width, c.height, func(_ *computed.Computed, l *computed.BackgroundLayer) {
				l.Repeat = computed.NoRepeat
			}), window)
			require.NotNil(t, rec)

			assert.Len(t, i.tiles, c.want)
			if c.want > 0 {
				assert.Empty(t, i.drawn, "never whole")
			} else {
				assert.Len(t, i.drawn, 1)
			}
		})
	}
}

func TestTheRowsBesideThoseInViewAreTheOnesOverAndUnder(t *testing.T) {
	size, step := image.Pt(1000, 900), image.Pt(512, 256)
	row := func(y0, y1 int) []image.Rectangle {
		return []image.Rectangle{image.Rect(0, y0, 512, y1), image.Rect(512, y0, 1000, y1)}
	}

	assert.Equal(t, slices.Concat(row(0, 256), row(512, 768)), besides(size, row(256, 512), step))
	assert.Equal(t, row(256, 512), besides(size, row(0, 256), step), "nothing over the first")
	assert.Equal(t, row(512, 768), besides(size, row(768, 900), step), "nothing under the last")
	assert.Empty(t, besides(size, nil, step))
}
