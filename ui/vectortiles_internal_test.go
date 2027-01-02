package ui

import (
	"fmt"
	"maps"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
)

// sizesOfTiles are the sizes that v has tiles of, with how many it has of each.
func sizesOfTiles(v *vector) map[[2]int]int {
	sizes := map[[2]int]int{}
	for at := range v.tiles {
		sizes[[2]int{at.w, at.h}]++
	}

	return sizes
}

func TestAPictureLargerThanTheWindowHasOnlyTheNextRowDrawnBeforeItIsSeen(t *testing.T) {
	icon := shapesFile("w=10 h=10 r=1 parts")
	d := shapesDoc("", map[string][]byte{"icon.shapes": icon})
	img := Img(Attr("src", "icon.shapes"), styleText("width: 400px; height: 3000px"))
	d.Body().Append(img)
	frames := shown(d)
	d.fetching.Wait()
	v := d.vectors["icon.shapes"]
	next := [2]int{400, 130}

	assert.Greater(t, len(v.tiles), 1)
	assert.Empty(t, v.rasters)
	assert.Equal(t, [][2]int{next}, readShapes(icon).sizes(), "no window of a test shows on a GPU, which draws the rest")
	assert.Equal(t, 4*next[0]*next[1], statsNamed(d.Caches(), "pictures").Bytes)

	img.SetAttr("style", "width: 40px; height: 40px")
	frames(4)
	assert.Empty(t, v.tiles, "small, it is one picture again")
	assert.Equal(t, [][2]int{next, {40, 40}}, readShapes(icon).sizes())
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

// TestAFetchedPictureScrolledByAJumpHasNoHole goes down a tall picture by a screen and more a step: each
// tile in view has its texture in the frame that shows it. Its size changes after that.
func TestAFetchedPictureScrolledByAJumpHasNoHole(t *testing.T) {
	icon := shapesFile("w=380 h=6000 parts")
	a := &asked{pictures: map[string][]byte{"https://art.test/map": icon}}
	d := usualDocument(FetchImages(a.fetch), ScrollingViewport(), sheetText(`img { display: block; }`))
	img := Img(Attr("src", "https://art.test/map"))
	d.Body().Append(img)
	frames := shown(d)
	require.Eventually(t, func() bool {
		d.fetching.Wait()
		frames(1)
		v := d.vectors["https://art.test/map"]

		return v != nil && len(v.tiles) > 0
	}, 5*time.Second, time.Millisecond)
	v := d.vectors["https://art.test/map"]
	page := d.Body().Parent()

	for _, y := range []float32{120, 700, 1900, 5600, 0} {
		d.SetScroll(page, geom.V2(0, y))
		frames(1)

		assert.Empty(t, v.drawing, "at %v nothing is on its way", y)
		assert.True(t, slices.ContainsFunc(slices.Collect(maps.Keys(v.tiles)), func(at drawnAt) bool {
			return at.part.Min.Y <= int(y)+20 && at.part.Max.Y > int(y)+20
		}), "at %v there is a tile", y)
	}

	img.SetAttr("style", "width: 380px; height: 7000px")
	frames(4)
	assert.Empty(t, v.drawing)
	assert.Contains(t, sizesOfTiles(v), [2]int{380, 7000})
}

// TestTheTilesBesideTheViewAreDrawnBeforeAScrollShowsThem has a picture ten windows high, in a frame, as a page
// of light's is, which is painted no further than its window until scrolls say it is at rest, and a screen
// further then.
func TestTheTilesBesideTheViewAreDrawnBeforeAScrollShowsThem(t *testing.T) {
	icon := shapesFile("w=10 h=10 parts r=1")
	page := shapesDoc(
		"body { margin: 0 } img { display: block }",
		map[string][]byte{"icon.shapes": icon},
		ScrollingViewport(),
	)
	page.Body().Append(Img(Attr("src", "icon.shapes"), styleText("width: 380px; height: 3000px")))
	round := usualDocument(sheetText("body { margin: 0 } iframe { border: 0; width: 400px; height: 300px }"))
	round.Body().Append(Iframe(page))
	frames := shown(round)
	page.fetching.Wait()
	v := page.vectors["icon.shapes"]

	// no test has a GPU, which draws those in view: what was drawn is what was drawn ahead
	first := len(readShapes(icon).sizes())
	assert.Equal(t, 1, first, "the row under the view")

	for left := leastRest - 1; left >= 0; left-- {
		page.SetScroll(page.HTML(), geom.V2(0, float32(1000-left)))
		frames(1)
	}
	assert.True(t, page.replay.chunk.built)
	frames(2)
	page.fetching.Wait()
	assert.Equal(t, first+2, len(readShapes(icon).sizes()), "one over it and one under")
	drawn := len(readShapes(icon).sizes())
	frames(3)
	page.fetching.Wait()
	assert.Len(t, readShapes(icon).sizes(), drawn, "once")
	for tile := range v.tiles {
		assert.Greater(t, tile.part.Max.Y, 1000-300, "those far off are let go of")
		assert.Less(t, tile.part.Min.Y, 1000+2*300)
	}

	painted := page.painted
	page.SetScroll(page.HTML(), geom.V2(0, 1128))
	frames(3)
	page.fetching.Wait()
	assert.Equal(t, painted, page.painted, "the page is moved as drawn")
	assert.Len(t, readShapes(icon).sizes(), drawn+2, "the next one under, and the one that left over the view")
}
