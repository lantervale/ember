//go:build chrome

package uichrome

import (
	"errors"
	"image"
	"image/color"
	"image/draw"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestThePagesRunAtTwoPixelsAPointUnlessToldOtherwise(t *testing.T) {
	env := pageEnv([]string{"HOME=/h"}, "/tmp/run")
	assert.Contains(t, env, "EMBER_HIDDEN=1")
	assert.Contains(t, env, "EMBER_SCALE=2", "the thresholds are 2x's, whatever the display")
	assert.Contains(t, env, "EMBER_CRASH_DIR=/tmp/run", "a page that fails logs in the test's folder")
	env = pageEnv([]string{"EMBER_SCALE=1", "EMBER_CRASH_DIR=/mine"}, "/tmp/run")
	assert.Contains(t, env, "EMBER_SCALE=1")
	assert.NotContains(t, env, "EMBER_SCALE=2", "a scale set is kept")
	assert.Contains(t, env, "EMBER_CRASH_DIR=/mine")
	assert.NotContains(t, env, "EMBER_CRASH_DIR=/tmp/run", "a crash folder set is kept")
}

func TestAPageAtAFractionalZoomHasANameOfItsOwn(t *testing.T) {
	assert.Equal(t, "zoom-snap", pageName("./internal/pages/zoom-snap", 3), "a whole zoom keeps the page's name")
	assert.Equal(t, "states", pageName("./internal/pages/states", 1))
	assert.Equal(t, "img-zoomed@1.5", pageName("./internal/pages/img-zoomed", 1.5))
	assert.Equal(t, "img-zoomed@2.5", pageName("./internal/pages/img-zoomed", 2.5),
		"one page at two zooms keeps two reports and two results")
}

func TestAnAnimatedPageIsShotAgainUntilChromesPictureIsEmbers(t *testing.T) {
	flat := func(c color.NRGBA) image.Image {
		img := image.NewNRGBA(image.Rect(0, 0, 4, 4))
		draw.Draw(img, img.Bounds(), image.NewUniform(c), image.Point{}, draw.Src)
		return img
	}
	first := flat(color.NRGBA{R: 255, A: 255})
	last := flat(color.NRGBA{G: 160, A: 255})
	shots := func(pictures ...image.Image) (func() (image.Image, error), *int) {
		took := 0
		return func() (image.Image, error) {
			b := pictures[min(took, len(pictures)-1)]
			took++
			return b, nil
		}, &took
	}

	shoot, took := shots(first, first, last, first)
	d, n, err := settled(last, 5, 0.004, shoot)
	require.NoError(t, err)
	assert.Zero(t, d.Mean, "the shot of the animation turned")
	assert.Equal(t, 3, n)
	assert.Equal(t, 3, *took, "no shot past the one within the threshold")

	shoot, took = shots(first)
	d, n, err = settled(last, 5, 0.004, shoot)
	require.NoError(t, err)
	assert.Greater(t, d.Mean, 0.004, "ember drawing another picture than Chrome's every shot fails")
	assert.Equal(t, 5, n)
	assert.Equal(t, 5, *took)

	shoot, took = shots(first, last)
	_, n, err = settled(last, 1, 0.004, shoot)
	require.NoError(t, err)
	assert.Equal(t, 1, n, "a still page is shot once")
	assert.Equal(t, 1, *took)

	failed := errors.New("no picture")
	_, _, err = settled(last, 5, 0.004, func() (image.Image, error) { return nil, failed })
	assert.ErrorIs(t, err, failed)
}
