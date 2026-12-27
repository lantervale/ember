package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// casedText is a text node laid out in style, text-transform among it, and its Document.
func casedText(style, text string) (*ui.Document, *ui.Node) {
	d := usual.Document(css.CSS("body { margin: 0; font-size: 20px; user-select: text; }"))
	p := html.P(css.Style(style), ui.Text(text))
	d.Body().Append(p)
	d.Layout(geom.V2(400, 300))

	return d, p.Children()[0]
}

func TestAPlaceInTheTextWrittenIsFoundInTheTextShown(t *testing.T) {
	d, n := casedText("text-transform: uppercase", "aßb")

	for written, shown := range []int{0, 1, 3, 4} {
		assert.Equal(t, shown, d.ShownOffset(n, written), "written %d", written)
		assert.Equal(t, written, d.WrittenOffset(n, shown), "shown %d", shown)
	}
	assert.Equal(t, 1, d.WrittenOffset(n, 2), "between the two S, the place of the ß")
	assert.Equal(t, 4, d.ShownOffset(n, 9), "past the end")
	assert.Equal(t, 3, d.WrittenOffset(n, 9), "past the end")
}

func TestAPlaceIsTheSameWhereTheTextIsShownAsWritten(t *testing.T) {
	for _, style := range []string{"", "text-transform: lowercase", "text-transform: capitalize"} {
		d, n := casedText(style, "aßb")
		for at := range 4 {
			assert.Equal(t, at, d.ShownOffset(n, at), "%q at %d", style, at)
			assert.Equal(t, at, d.WrittenOffset(n, at), "%q at %d", style, at)
		}
	}
	d, _ := casedText("text-transform: uppercase", "a")
	apart := html.P(ui.Text("ßßß")).Children()[0]
	assert.Equal(t, 3, d.ShownOffset(apart, 3), "a node of another tree")
}

// The page of WPT's text-transform-upperlower-105: the whole of the one letter written is
// selected.
func TestASharpSSelectedInUpperCaseIsPaintedWhole(t *testing.T) {
	d, n := casedText("text-transform: uppercase", "ß")
	whole := d.TextRects(n, 0, 2)
	require.Len(t, whole, 1)

	d.Select(
		ui.Position{Node: n, Offset: d.ShownOffset(n, 0)},
		ui.Position{Node: n, Offset: d.ShownOffset(n, 1)},
	)

	assert.Equal(t, whole, d.SelectionRects(), "both S")
	assert.Equal(t, "SS", d.Selection().Text)
}
