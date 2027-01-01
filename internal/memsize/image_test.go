package memsize_test

import (
	"image"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/memsize"
)

func TestAPictureIsCountedByItsPixels(t *testing.T) {
	size := image.Rect(0, 0, 40, 30)

	assert.Zero(t, memsize.Image(nil))
	assert.Equal(t, 40*30*4, memsize.Image(image.NewRGBA(size)))
	assert.Equal(t, 40*30*4, memsize.Image(image.NewNRGBA(size)))
	assert.Equal(t, 40*30, memsize.Image(image.NewGray(size)))
	assert.Equal(t, 40*30, memsize.Image(image.NewPaletted(size, nil)))
	assert.Equal(t, 40*30*3/2, memsize.Image(image.NewYCbCr(size, image.YCbCrSubsampleRatio420)))
	assert.Equal(t, 40*30*4, memsize.Image(image.Rect(0, 0, 40, 30)), "of another kind")
}
