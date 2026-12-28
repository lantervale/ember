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

func TestTheRectanglesOfTextAreItsCharactersOnEachLine(t *testing.T) {
	d := usual.Document(css.CSS(`body { margin: 8px; font-size: 20px; } div { width: 30px; }`))
	box := html.Div(ui.Text("ab cd"))
	d.Body().Append(box)
	text := box.Children()[0]
	d.Layout(geom.V2(200, 200))
	whole, ok := d.BoxOf(box)
	require.True(t, ok)

	a := d.TextRects(text, 0, 1)
	b := d.TextRects(text, 1, 2)
	require.Len(t, a, 1)
	require.Len(t, b, 1)
	assert.InDelta(t, whole.X, a[0].X, 1e-3, "the first character starts the line")
	assert.InDelta(t, a[0].X+a[0].W, b[0].X, 1e-3, "the next starts where it ends")
	assert.Positive(t, b[0].W)
	assert.InDelta(t, whole.Y, b[0].Y, 1e-3)

	both := d.TextRects(text, 1, 4)
	require.Len(t, both, 2, "a part on each line: \"ab cd\" wraps after its space")
	assert.Greater(t, both[1].Y, both[0].Y)
	assert.InDelta(t, whole.X, both[1].X, 1e-3, "the second line's part starts it")
	assert.InDelta(t, b[0].W, both[0].W, 1e-3, "the space the line wraps at takes no room")

	assert.Empty(t, d.TextRects(text, 2, 2), "no character")
	out := html.Div(ui.Text("out"))
	assert.Empty(t, d.TextRects(out.Children()[0], 0, 1), "a node not in the Document")
}

func TestASpaceBeforeABlockTakesNoRoomInTheRectanglesOfItsText(t *testing.T) {
	d := usual.Document(css.CSS(`div { font-size: 20px; }`))
	nested := html.Div(ui.Text("1 "), html.Span(html.Div(ui.Text("2"))), ui.Text("2"))
	sibling := html.Div(ui.Text("1 "), html.Div(ui.Text("2")), ui.Text("2"))
	alone := html.Div(ui.Text("1"))
	d.Body().Append(nested, sibling, alone)
	d.Layout(geom.V2(200, 200))

	want := d.TextRects(alone.Children()[0], 0, 1)
	require.Len(t, want, 1)
	for name, box := range map[string]*ui.Node{"nested": nested, "sibling": sibling} {
		got := d.TextRects(box.Children()[0], 0, 2)
		require.Len(t, got, 1, name)
		assert.InDelta(t, want[0].W, got[0].W, 1e-3, name)
	}
}

func TestTheLettersOfARightToLeftLineEndingWithAKeptSpaceHaveTheirRectangles(t *testing.T) {
	d := usual.Document(css.CSS(`
body { margin: 0; font-size: 20px; }
p { margin: 0; width: 80px; white-space: pre-wrap; }
`))
	span := html.Span(ui.Text("aaaa "))
	d.Body().Append(html.P(ui.Attr("dir", "rtl"), span, ui.Text("bbbbb")))
	d.Layout(geom.V2(200, 200))
	text := span.Children()[0]

	letters := d.TextRects(text, 0, 4)
	space := d.TextRects(text, 4, 5)

	require.Len(t, letters, 1)
	require.Len(t, space, 1)
	assert.InDelta(t, 80, letters[0].X+letters[0].W, 0.1, "the letters start at the line's right")
	assert.InDelta(t, letters[0].X, space[0].X+space[0].W, 0.1, "the space hangs at their left")
	assert.Less(t, space[0].W, letters[0].W)
}
