package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/sfnt"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/internal/wm"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
)

// formatFont is Go Regular with a glyph for U+FEFF, its m, as Menlo has one of a letter's
// width.
func formatFont(t *testing.T) []byte {
	t.Helper()
	f, err := sfnt.Parse(goregular.TTF)
	require.NoError(t, err)

	var buf sfnt.Buffer
	glyphs := map[rune]uint16{}
	for r := rune(0x20); r < 0x7f; r++ {
		g, lookupErr := f.GlyphIndex(&buf, r)
		require.NoError(t, lookupErr)
		glyphs[r] = uint16(g)
	}
	glyphs[0xfeff] = glyphs['m']

	return withCmap(t, goregular.TTF, cmap4(glyphs))
}

func TestAFormatCharacterTheFontDrawsTakesNoRoomAndDrawsNothing(t *testing.T) {
	font := formatFont(t)
	fetch := ui.FetchFonts(func(_, _ string, _ ui.RequestModifiers) ([]byte, func() ([]byte, error)) { return font, nil })
	lettersOf := func(text string) (float32, []geom.Vec2) {
		word := html.Span(ui.Text(text))
		doc := usual.Document(fetch, css.CSS(`@font-face { font-family: Format; src: url(format.ttf); }
body { font: 20px Format; letter-spacing: 4px; }`))
		doc.Body().Append(word)
		win := platform.NewWindow(platform.Size(400, 100))
		win.Add(doc)
		w := ember.New().AddEntities(win)
		w.RunFrames(3)

		var letters []geom.Vec2
		for _, v := range draw.FrontFor(w, wm.Primary(w)).Flat().Vertices {
			if draw.Kind(v.Shape.X) == draw.KindText {
				letters = append(letters, v.Pos)
			}
		}

		return doc.BorderBox(word).W, letters
	}

	plainWidth, plain := lettersOf("char")
	width, letters := lettersOf("\ufeffch\ufeffar\ufeff")

	require.NotEmpty(t, plain)
	assert.InDelta(t, plainWidth, width, 1e-3)
	assert.Equal(t, plain, letters)
}
