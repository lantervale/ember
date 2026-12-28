package ui_test

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	embercss "github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/shape/kerntest"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

const kernedCSS = `
span {
	display: inline-block;
	font: 24px Kerned;
}

.backwards {
	direction: rtl;
	unicode-bidi: bidi-override;
}
`

// kernedWidth is how wide a box of content is in a font whose kern table
// holds pairs.
func kernedWidth(t *testing.T, pairs map[string]int16, content ...ui.Arg) float32 {
	t.Helper()

	ttf, err := kerntest.Latin(pairs)
	require.NoError(t, err)
	files := fstest.MapFS{"kerned.ttf": {Data: ttf}}

	doc := usual.Document(ui.FontFace("Kerned", files, "kerned.ttf"))
	embercss.AddSheet(doc, kernedCSS)
	word := html.Span(content...)
	doc.Body().Append(word)

	return wordWidth(doc, word)
}

func TestTextShownBackwardsIsAsWideAsThePairsSeen(t *testing.T) {
	t.Parallel()
	pairs := map[string]int16{"Te": -300}

	seen := kernedWidth(t, pairs, ui.Text("Te"))
	backwards := kernedWidth(t, pairs, ui.Class("backwards"), ui.Text("eT"))
	unkerned := kernedWidth(t, pairs, ui.Text("eT"))

	assert.Less(t, seen, unkerned)
	assert.InDelta(t, seen, backwards, 0)
}

func TestASpaceCollapsedAtABlocksEndKernsNothing(t *testing.T) {
	t.Parallel()
	pairs := map[string]int16{"T ": -300}

	alone := kernedWidth(t, pairs, ui.Text("T"))
	spaced := kernedWidth(t, pairs, ui.Text("T "))
	broken := kernedWidth(t, pairs, ui.Text("T "), html.Br(), ui.Text("T"))

	assert.InDelta(t, alone, spaced, 0)
	assert.InDelta(t, alone, broken, 0, "nor before a forced line break")
}
