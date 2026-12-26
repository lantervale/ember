package layout_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/internal/fonts"
)

// tyingPage is a paragraph of five words in a face that shapes a space with its words, the
// paragraph as wide as style says.
func tyingPage(t *testing.T, style string) *ui.Document {
	t.Helper()
	ttf, err := os.ReadFile(filepath.Join("..", "..", "internal", "shape", "testdata", "go-features.ttf"))
	require.NoError(t, err)
	d := usual.Document()
	require.NoError(t, fonts.Of(d).Add("Featured", 400, false, ttf))
	p := html.P(css.Style("font-family: Featured; font-size: 20px; "+style), ui.Text("one two three four five"))
	d.Body().Append(p)
	d.Layout(geom.V2(600, 400))

	return d
}

func TestWordsAmidTheirNeighboursAreShapedOnceAndTheirLineStartsWhereALineStarts(t *testing.T) {
	wide := tyingPage(t, "")
	narrow := tyingPage(t, "width: 20px")

	onOneLine := fonts.Of(wide).MeasuresKept()
	wordPerLine := fonts.Of(narrow).MeasuresKept()

	// each of five words and four gaps once amid its neighbours, the space, and one measure
	// of the line's own; three a piece before (its own, amid, and starting a line)
	assert.LessOrEqual(t, onOneLine, 11, "each word and gap shaped once amid its neighbours")
	assert.Equal(t, onOneLine+4, wordPerLine,
		"and each of the four words a line starts at, shaped without the text before it")
}
