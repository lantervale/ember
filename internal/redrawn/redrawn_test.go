package redrawn_test

import (
	"errors"
	"image"
	"image/color"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/redrawn"
)

func filled(c color.RGBA) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, 4, 3))
	for y := range 3 {
		for x := range 4 {
			img.SetRGBA(x, y, c)
		}
	}

	return img
}

func TestAPictureIsDrawnAgainOnceItsPixelsAreLetGoOf(t *testing.T) {
	red := color.RGBA{R: 255, A: 255}
	times := 0
	m := redrawn.New(filled(red), func() (*image.RGBA, error) {
		times++

		return filled(red), nil
	})
	assert.Equal(t, 4*3*4, m.Held())
	assert.Equal(t, red, m.At(1, 1))
	assert.Zero(t, times, "its first pixels are there")

	m.Spend(func(*image.RGBA) {})

	assert.Zero(t, m.Held())
	assert.Equal(t, image.Rect(0, 0, 4, 3), m.Bounds())
	assert.Zero(t, times, "nobody asked")

	pixels := m.RGBA()
	assert.Equal(t, filled(red), pixels)
	assert.Same(t, pixels, m.RGBA(), "those that someone holds are not drawn twice")
	assert.Equal(t, 1, times)
	assert.Zero(t, m.Held(), "they are who asked's")
	runtime.KeepAlive(pixels)
}

func TestAPictureForLaterIsDrawnAsItIsAskedFor(t *testing.T) {
	red := color.RGBA{R: 255, A: 255}
	times := 0
	m := redrawn.Later(image.Pt(4, 3), func() (*image.RGBA, error) {
		times++

		return filled(red), nil
	})

	assert.Equal(t, image.Rect(0, 0, 4, 3), m.Bounds())
	assert.Zero(t, m.Held())
	assert.Zero(t, times)

	assert.Equal(t, filled(red), m.RGBA())
	assert.Equal(t, 1, times)
}

func TestAPictureThatCannotBeDrawnAgainIsClear(t *testing.T) {
	m := redrawn.New(filled(color.RGBA{R: 255, A: 255}), func() (*image.RGBA, error) { return nil, errors.New("gone") })

	m.Spend(func(*image.RGBA) {})

	assert.Equal(t, filled(color.RGBA{}), m.RGBA())
}

func TestOfIsAnyOtherPictureItself(t *testing.T) {
	plain := image.NewGray(image.Rect(0, 0, 1, 1))
	shapes := filled(color.RGBA{A: 255})

	assert.Same(t, plain, redrawn.Of(plain))
	assert.Same(t, shapes, redrawn.Of(redrawn.New(shapes, nil)))
	assert.Nil(t, redrawn.Of(nil))
}

func TestAPictureIsAskedForOnceHoweverLongItWaits(t *testing.T) {
	m := redrawn.Later(image.Pt(4, 3), func() (*image.RGBA, error) { return filled(color.RGBA{A: 255}), nil })

	assert.True(t, m.Ask())
	assert.False(t, m.Ask(), "it waits for its turn")
	m.Prepare()
	assert.False(t, m.Ask())

	assert.False(t, redrawn.New(filled(color.RGBA{A: 255}), nil).Ask(), "it is there")
}

func TestAPictureLeavesEachGPUOnceAndMayComeBack(t *testing.T) {
	m := redrawn.New(filled(color.RGBA{R: 255, A: 255}), nil)
	m.LeaveGPU()
	left := map[string]int{}
	m.OnGPU(func() { left["one"]++ })
	m.OnGPU(func() { left["another"]++ })

	m.LeaveGPU()
	m.LeaveGPU()
	assert.Equal(t, map[string]int{"one": 1, "another": 1}, left)

	m.OnGPU(func() { left["one"]++ })
	m.LeaveGPU()
	assert.Equal(t, map[string]int{"one": 2, "another": 1}, left)
}
