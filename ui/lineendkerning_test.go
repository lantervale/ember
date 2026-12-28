package ui_test

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/shape/kerntest"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// wordsOfLines is how wide each of words is, a line each in a column too narrow for two, in
// a font that kerns T with the space on either side of it, in a block of style.
func wordsOfLines(t *testing.T, style, words string) []float32 {
	t.Helper()
	ttf, err := kerntest.Latin(map[string]int16{"T ": -300, " T": -300})
	require.NoError(t, err)
	files := fstest.MapFS{"kerned.ttf": {Data: ttf}}
	doc := usual.Document(
		ui.FontFace("Kerned", files, "kerned.ttf"),
		css.CSS(`p { font: 24px Kerned; width: 20px; `+style+` }`),
	)
	p := html.P(ui.Text(words))
	doc.Body().Append(p)
	doc.Layout(geom.V2(400, 600))

	var widths []float32
	from := 0
	for i := range len(words) + 1 {
		if i < len(words) && words[i] != ' ' {
			continue
		}
		rects := doc.TextRects(p.Children()[0], from, i)
		require.Len(t, rects, 1)
		widths = append(widths, rects[0].W)
		from = i + 1
	}

	return widths
}

// Chrome shapes the last word of a line again without the space the line breaks at, where
// its alignment needs to know where the line ends. A line aligned at its start keeps the
// word's kerning with that space, but a word of one letter that its start shapes again.
func TestALineThatBreaksAtASpaceKernsItsEndByItsAlignment(t *testing.T) {
	t.Parallel()
	const words = "nT T nT"
	alone := wordsOfLines(t, "", "T")[0]
	pair := wordsOfLines(t, "", "nT")[0]
	kerned := pair - 300.0/2048*24/2 // the other half is the space's

	for style, want := range map[string][]float32{
		"":                                 {kerned, alone, pair},
		"text-align: left":                 {kerned, alone, pair},
		"text-align: center":               {pair, alone, pair},
		"text-align: right":                {pair, alone, pair},
		"text-align: end":                  {pair, alone, pair},
		"text-align: justify":              {pair, alone, pair},
		"text-align-last: center":          {pair, alone, pair},
		"text-align: left; direction: rtl": {kerned, alone, pair},
	} {
		assert.InDeltaSlice(t, want, wordsOfLines(t, style, words), 0.02, style)
	}
}

// Each end of a line is shaped again by itself: what its first word gains is not its last's.
func TestALinesLastWordIsNotGivenWhatItsFirstGains(t *testing.T) {
	t.Parallel()
	const twoWords = "width: 80px; text-align: center"
	alone := wordsOfLines(t, twoWords, "nT")[0]

	widths := wordsOfLines(t, twoWords, "nnnnn Tn nT nnnnn")

	assert.InDelta(t, alone, widths[2], 0.02)
}
