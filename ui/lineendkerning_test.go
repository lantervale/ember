package ui_test

import (
	"strings"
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

// kernedFont is a font that kerns T with the space on either side of it, and with another T.
func kernedFont(t *testing.T) ui.DocumentOption {
	t.Helper()
	ttf, err := kerntest.Latin(map[string]int16{"T ": -300, " T": -300, "TT": -200})
	require.NoError(t, err)

	return ui.FontFace("Kerned", fstest.MapFS{"kerned.ttf": {Data: ttf}}, "kerned.ttf")
}

// wordsOfLines is how wide each of words is, a line each in a column too narrow for two, in
// a font that kerns T with the space on either side of it, in a block of style.
func wordsOfLines(t *testing.T, style, words string) []float32 {
	t.Helper()
	doc := usual.Document(
		kernedFont(t),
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

// Chrome shapes a line's start again up to the first place where no pair is kerned: a word in
// which every pair is, is shaped again whole, without the space after it.
func TestAWordKernedThroughoutLosesTheSpaceWhereItsLineStarts(t *testing.T) {
	t.Parallel()
	const left = "text-align: left"
	whole := wordsOfLines(t, left, "TTT")[0]
	parted := wordsOfLines(t, left, "TnT")[0]
	halfAKern := float32(300.0 / 2048 * 24 / 2)

	assert.InDelta(t, whole, wordsOfLines(t, left, "nn TTT nn")[1], 0.02)
	assert.InDelta(t, parted-halfAKern, wordsOfLines(t, left, "nn TnT nn")[1], 0.02)
}

// Where the text ends after the space, Chrome keeps the end of such a word as it was, even
// where the line's alignment asks for it: but not where the text has a space before it too.
func TestAWordKernedThroughoutKeepsTheSpaceThatEndsItsText(t *testing.T) {
	t.Parallel()
	const left = "text-align: left"
	halfAKern := float32(300.0 / 2048 * 24 / 2)

	assert.InDelta(t, wordsOfLines(t, left, "TT")[0]-halfAKern, endOfText(t, "TT "), 0.02)
	assert.InDelta(t, wordsOfLines(t, left, "nT")[0], endOfText(t, "nT "), 0.02)
	assert.InDelta(t, wordsOfLines(t, left, "TT")[0]-halfAKern, endOfText(t, " TT "), 0.02,
		"without the space after it, and with the one before")
}

// endOfText is how wide the word of text is, which stands in an element between two others,
// where the line breaks at the space after it.
func endOfText(t *testing.T, text string) float32 {
	t.Helper()
	doc := usual.Document(
		kernedFont(t),
		css.CSS(`p { font: 24px Kerned; width: 80px; text-align: right; } i { font-style: normal; }`),
	)
	middle := html.I(ui.Text(text))
	doc.Body().Append(html.P(ui.Text("n"), middle, ui.Text("nnnnn")))
	doc.Layout(geom.V2(400, 600))
	from := len(text) - len(strings.TrimLeft(text, " "))
	rects := doc.TextRects(middle.Children()[0], from, len(text)-1)
	require.Len(t, rects, 1)

	return rects[0].W
}
