package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/draw"
)

// TestAGamesLettersAreDrawnAsBeforeAndAWebPagesByTheirTone compares the letters of light text in a Document of a
// game and in one that reads its sheets as a browser with those of the font by itself.
func TestAGamesLettersAreDrawnAsBeforeAndAWebPagesByTheirTone(t *testing.T) {
	was := weighsByTone
	t.Cleanup(func() { weighsByTone = was })
	font := computed.Font{Family: []string{"Go"}, Size: 14, Weight: 400}
	letters := func(d *Document, c color.Color) []uint8 {
		face := draw.Unwrap(d.face(font))
		require.NotNil(t, face)

		return draw.Style{Face: face, Size: 14, Color: c, Density: 2}.Font().Atlas.Pix
	}

	for _, system := range []bool{true, false} {
		weighsByTone = system
		game := usualDocument()
		itself, err := draw.ParseFace("Go", game.fonts.Face(font).TTF)
		require.NoError(t, err)
		before := itself.Size(14).Atlas.Pix

		for _, c := range []color.Color{color.Black, color.Hex("#808080"), color.White} {
			assert.Equal(t, before, letters(game, c), "a game's %v", c)
		}

		page := usualDocument(BrowserSheets())
		assert.Equal(t, before, letters(page, color.Black), "a page's dark text")
		if system {
			assert.NotEqual(t, before, letters(page, color.White), "a page's light text")
		} else {
			assert.Equal(t, before, letters(page, color.White), "a system not measured")
		}
	}
}
