package colourfont_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"golang.org/x/image/font/gofont/goregular"

	"github.com/lantervale/ember/internal/colourfont"
	"github.com/lantervale/ember/internal/colourfont/colourtest"
)

// TestApplesEmojiTakeThePixelsChromeGivesThem holds the emoji 👨‍👩‍👧, whose picture fills its em, to where Chrome 158
// and 159 draw it on macOS 26 for each size asked, in pixels of the screen.
func TestApplesEmojiTakeThePixelsChromeGivesThem(t *testing.T) {
	for _, want := range []struct{ asked, size, drop float32 }{
		{1, 1, 0},
		{5, 6, 1},
		{8, 10, 2},
		{9, 11, 2},
		{10, 13, 2},
		{11, 14, 3},
		{13, 16, 3},
		{13.333, 17, 3},
		{14, 18, 3},
		{15, 19, 4},
		{15.5, 19, 4},
		{16, 20, 4},
		{17, 21, 4},
		{18, 21, 4},
		{19, 22, 4},
		{20, 22, 3},
		{22, 23, 3},
		{23.5, 24, 3},
		{24, 24, 3},
		{26, 26, 3},
		{28, 28, 3},
		{30, 30, 4},
		{36, 36, 4},
		{38, 38, 5},
		{44, 44, 5},
		{46, 46, 6},
		{48, 48, 6},
		{96, 96, 12},
	} {
		assert.InDelta(t, want.size, colourfont.ApplesWholePixels(want.asked), 0, "the size at %v", want.asked)
		assert.InDelta(t, want.drop, colourfont.ApplesDrop(want.asked), 0, "the drop at %v", want.asked)
	}
}

func TestTheRoomOfApplesEmojiIsByThePixelsOfTheScreen(t *testing.T) {
	assert.InDelta(t, 20, colourfont.ApplesEm(16, 1), 0)
	assert.InDelta(t, 20, colourfont.ApplesEm(16, 0), 0, "a screen not known has one pixel a point")
	assert.InDelta(t, 16, colourfont.ApplesEm(16, 2), 0)
	assert.InDelta(t, 11, colourfont.ApplesEm(10, 2), 0)
	assert.InDelta(t, 13.5, colourfont.ApplesEm(13.333, 2), 0, "whole pixels, not whole points")
}

func TestApplesFontOfEmojiIsKnownByItsName(t *testing.T) {
	assert.True(t, colourfont.Apples(colourtest.Build(colourtest.Options{Family: "AppleColorEmoji"})))
	assert.False(t, colourfont.Apples(colourtest.Build(colourtest.Options{Family: "Struck"})))
	assert.False(t, colourfont.Apples(goregular.TTF))
}
