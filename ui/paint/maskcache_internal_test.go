package paint

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/outline"
)

// square is the shape of a square whose side is of so many points.
func square(side float32) *clipShape {
	bounds := geom.Rect{W: side, H: side}

	return &clipShape{
		path:   outline.RoundedRect(bounds, [4]geom.Vec2{}),
		bounds: bounds,
	}
}

func TestTheMasksKeptAreCountedByTheirPixels(t *testing.T) {
	var c maskCache

	first := c.mask(square(10), 2)
	assert.Same(t, first, c.mask(square(10), 2))
	c.mask(square(30), 1)

	told := c.Stats()
	assert.Equal(t, 2, told.Entries)
	assert.Equal(t, 20*20+30*30, told.Bytes, "a byte a pixel")
	assert.Equal(t, uint64(1), told.Hits)
	assert.Equal(t, uint64(2), told.Misses)

	for i := range keepMasks {
		c.mask(square(float32(40+i)), 1)
	}
	told = c.Stats()
	bytes := 0
	for _, kept := range c.of {
		size := kept.tex.Image.Bounds()
		bytes += size.Dx() * size.Dy()
	}
	assert.LessOrEqual(t, told.Entries, keepMasks)
	assert.Positive(t, told.Drops)
	assert.Equal(t, bytes, told.Bytes, "those that left are not counted")

	c.Empty()
	assert.Zero(t, c.Stats().Entries)
	assert.Zero(t, c.Stats().Bytes)
	assert.NotSame(t, first, c.mask(square(10), 2), "it is made again")
}
