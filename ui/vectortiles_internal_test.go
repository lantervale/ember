package ui

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// sizesOfTiles are the sizes that v has tiles of, with how many it has of each.
func sizesOfTiles(v *vector) map[[2]int]int {
	sizes := map[[2]int]int{}
	for at := range v.tiles {
		sizes[[2]int{at.w, at.h}]++
	}

	return sizes
}

func TestAPictureLargerThanTheWindowHasTilesNobodyDrawsBeforeTheyAreSeen(t *testing.T) {
	icon := shapesFile("w=10 h=10 r=1 parts")
	d := shapesDoc("", map[string][]byte{"icon.shapes": icon})
	img := Img(Attr("src", "icon.shapes"), styleText("width: 400px; height: 3000px"))
	d.Body().Append(img)
	frames := shown(d)
	v := d.vectors["icon.shapes"]

	assert.NotEmpty(t, v.tiles)
	assert.Empty(t, v.rasters)
	assert.Empty(t, readShapes(icon).sizes(), "no window of a test shows on a GPU")
	assert.Zero(t, statsNamed(d.Caches(), "pictures").Bytes)

	img.SetAttr("style", "width: 40px; height: 40px")
	frames(4)
	assert.Empty(t, v.tiles, "small, it is one picture again")
	assert.Equal(t, [][2]int{{40, 40}}, readShapes(icon).sizes())
}

func TestAPictureInTilesStretchesThemWhileItsSizeChangesEveryFrame(t *testing.T) {
	icon := shapesFile("w=10 h=10 r=1 r=1 parts")
	d := shapesDoc("", map[string][]byte{"icon.shapes": icon})
	img := Img(Attr("src", "icon.shapes"), styleText("width: 400px; height: 3000px"))
	d.Body().Append(img)
	frames := shown(d)
	v := d.vectors["icon.shapes"]
	first := sizesOfTiles(v)
	require.Contains(t, first, [2]int{400, 3000})

	for h := 3100; h < 3500; h += 100 {
		img.SetAttr("style", fmt.Sprintf("width: 400px; height: %dpx", h))
		frames(1)
		assert.Equal(t, first, sizesOfTiles(v))
	}
	frames(2)
	assert.NotContains(t, sizesOfTiles(v), [2]int{400, 3000})
	assert.Contains(t, sizesOfTiles(v), [2]int{400, 3400}, "once it holds for a frame")
}

func TestTheTilesOfAFetchedPictureAreDrawnOffTheFrame(t *testing.T) {
	icon := shapesFile("w=400 h=3000 parts gated")
	a := &asked{pictures: map[string][]byte{"https://art.test/map": icon}}
	d := usualDocument(FetchImages(a.fetch))
	d.Body().Append(Img(Attr("src", "https://art.test/map")))
	frames := shown(d)
	require.Eventually(t, func() bool {
		frames(1)
		v := d.vectors["https://art.test/map"]

		return v != nil && len(v.drawing) > 0
	}, 5*time.Second, time.Millisecond)
	v := d.vectors["https://art.test/map"]
	frames(3)
	assert.Empty(t, v.tiles, "the frames that ask for them don't wait for them")

	close(readShapes(icon).gate)
	d.fetching.Wait()
	frames(1)
	drawn := len(readShapes(icon).sizes())
	assert.Len(t, v.tiles, drawn)
	assert.Positive(t, drawn)
	frames(3)
	d.fetching.Wait()
	assert.Len(t, readShapes(icon).sizes(), drawn, "once")
}
