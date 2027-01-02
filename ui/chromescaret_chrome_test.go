//go:build chrome

package ui_test

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/uichrome"
)

func picturedByChrome(t *testing.T, page []byte, size geom.Vec2) image.Image {
	t.Helper()
	out := filepath.Join(t.TempDir(), "page.png")
	require.NoError(t, uichrome.Screenshot(page, size, out))
	f, err := os.Open(out)
	require.NoError(t, err)
	defer f.Close()

	img, err := png.Decode(f)
	require.NoError(t, err)

	return img
}

// chromesCaret is where row y of Chrome's picture has the caret. It blinks, and a picture taken
// while it is out is taken again.
func chromesCaret(y int, picture func() image.Image) [][2]int {
	const pictures = 4
	for range pictures {
		caret := spans(picture(), y, caretInk)
		if len(caret) > 0 {
			return caret
		}
	}

	return nil
}

func TestACaretThatBlinksIsPicturedAgainUntilItShows(t *testing.T) {
	blank := image.NewRGBA(image.Rect(0, 0, 10, 4))
	shown := image.NewRGBA(blank.Rect)
	shown.Set(3, 2, color.RGBA{R: 255, A: 255})

	taken := 0
	shownThird := func() image.Image {
		taken++
		if taken < 3 {
			return blank
		}

		return shown
	}
	never := func() image.Image { return blank }

	assert.Len(t, chromesCaret(2, shownThird), 1)
	assert.Equal(t, 3, taken)
	assert.Empty(t, chromesCaret(2, never), "one Chrome draws nowhere")
}
