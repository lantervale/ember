package redrawn_test

import (
	"image"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/redrawn"
)

const roomW, roomH = 700, 500

// inRoom is a picture of one grey whose pixels are in a Room, and how often it was drawn.
func inRoom(grey uint8) (*redrawn.Image, *int) {
	times := 0
	m := redrawn.Later(image.Pt(roomW, roomH), func() (*image.RGBA, error) {
		times++
		pixels := redrawn.Room(roomW, roomH)
		for i := range pixels.Pix {
			pixels.Pix[i] += grey // on what is there, which is to be nothing
		}

		return pixels, nil
	})
	m.InRoom = true

	return m, &times
}

func allOf(pixels *image.RGBA, grey uint8) bool {
	for _, p := range pixels.Pix {
		if p != grey {
			return false
		}
	}

	return len(pixels.Pix) == 4*roomW*roomH
}

func TestARoomThatWasSpentIsClearForTheNextPicture(t *testing.T) {
	for i := range 20 {
		grey := uint8(1 + i)
		m, times := inRoom(grey)

		m.Spend(func(pixels *image.RGBA) { assert.True(t, allOf(pixels, grey)) })

		assert.Equal(t, 1, *times)
		assert.Zero(t, m.Held())
	}
}

func TestPixelsThatSomeoneHoldsAreNotUsedAgain(t *testing.T) {
	m, _ := inRoom(7)
	prepared, _ := inRoom(8)
	prepared.Prepare()
	mine, before := m.RGBA(), prepared.RGBA()

	m.Spend(func(*image.RGBA) {})
	prepared.Spend(func(*image.RGBA) {})
	for range 5 {
		next, _ := inRoom(9)
		next.Spend(func(*image.RGBA) {})
	}

	assert.True(t, allOf(mine, 7), "drawn for me")
	assert.True(t, allOf(before, 8), "given to me before they were spent")
}

func TestAPictureIsPreparedOnce(t *testing.T) {
	m, times := inRoom(5)
	assert.False(t, m.Ready())

	m.Prepare()
	m.Prepare()

	assert.True(t, m.Ready())
	assert.Equal(t, 4*roomW*roomH, m.Held())
	m.Spend(func(pixels *image.RGBA) { assert.True(t, allOf(pixels, 5)) })
	m.Prepare()
	assert.Equal(t, 1, *times, "not again once it is on the GPU")
	assert.Zero(t, m.Held())
}
