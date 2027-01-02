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
	was := pagesWeighing
	t.Cleanup(func() { pagesWeighing = was })
	font := computed.Font{Family: []string{"Go"}, Size: 14, Weight: 400}
	letters := func(d *Document, c color.Color) []uint8 {
		face := draw.Unwrap(d.face(font))
		require.NotNil(t, face)

		return draw.Style{Face: face, Size: 14, Color: c, Density: 2}.Font().Atlas.Pix
	}

	for _, system := range []string{"darwin", "windows", "linux"} {
		pagesWeighing = weighingOn(system)
		game := usualDocument()
		itself, err := draw.ParseFace("Go", game.fonts.Face(font).TTF)
		require.NoError(t, err)
		before := itself.Size(14).Atlas.Pix

		for _, c := range []color.Color{color.Black, color.Hex("#808080"), color.White} {
			assert.Equal(t, before, letters(game, c), "a game's %v on %s", c, system)
		}

		page := usualDocument(BrowserSheets())
		dark, light := letters(page, color.Black), letters(page, color.White)
		switch system {
		case "darwin":
			assert.Equal(t, before, dark)
			assert.NotEqual(t, before, light)
		case "windows":
			assert.Equal(t, itself.ExactSize(14).Atlas.Pix, dark, "dark text is not darkened")
			assert.NotEqual(t, dark, light)
		default:
			assert.Equal(t, before, dark, "a system not measured")
			assert.Equal(t, before, light, "a system not measured")
		}
	}
}
