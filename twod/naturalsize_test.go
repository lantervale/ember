package twod_test

import (
	"image"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/twod"
)

// A texture can hold fewer pixels than the picture it stands for: its
// size stays the picture's own, its pixels what it holds.
func TestATexturesNaturalSizeIsApartFromItsPixels(t *testing.T) {
	tex := twod.NewTexture(image.NewRGBA(image.Rect(0, 0, 40, 30)), twod.Natural(400, 300))
	assert.Equal(t, geom.V2(400, 300), tex.Size())
	assert.Equal(t, geom.V2(400, 300), tex.Natural())
	assert.Equal(t, geom.V2(40, 30), tex.Pixels())

	plain := twod.NewTexture(image.NewRGBA(image.Rect(0, 0, 8, 4)))
	assert.Equal(t, geom.V2(8, 4), plain.Size(), "without one, its pixels")
	assert.Equal(t, geom.V2(8, 4), plain.Natural())
	assert.Equal(t, geom.V2(8, 4), plain.Pixels())

	pending := twod.NewTexture(nil, twod.Natural(16, 9))
	assert.Equal(t, geom.V2(16, 9), pending.Size(), "sized before it has pixels")
	assert.Equal(t, geom.Vec2{}, pending.Pixels())
}
