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

const cutLine = `
body {
	margin: 0;
	font-size: 20px;
	user-select: text;
}
p {
	margin: 0;
	width: 110px;
	overflow: hidden;
	text-overflow: ellipsis;
	white-space: pre;
}`

// cutParagraph is a Document laid out with a paragraph of text too long for it, in
// direction dir and of the style extra.
func cutParagraph(dir, extra, text string) (*ui.Document, *ui.Node) {
	d := usual.Document(css.CSS(cutLine))
	p := html.P(
		ui.Attr("dir", dir),
		css.Style(extra),
		ui.Text(text),
	)
	d.Body().Append(p)
	d.Layout(geom.V2(400, 300))

	return d, p.Children()[0]
}

func selectWhole(d *ui.Document, n *ui.Node) {
	end := len([]rune(n.Text()))
	d.Select(ui.Position{Node: n}, ui.Position{Node: n, Offset: end})
}

func TestTheEllipsisOfACutLineIsNotSelected(t *testing.T) {
	d, n := cutParagraph("ltr", "", "ABCDEFGHIJKLMNOP")
	kept := d.TextRects(n, 0, 6)
	require.Len(t, kept, 1, "ABCDEF is shown")
	require.Empty(t, d.TextRects(n, 6, 16), "the rest is cut")

	selectWhole(d, n)
	assert.Equal(t, kept, d.SelectionRects(), "the letters shown, neither the ellipsis nor past it")
	assert.Equal(t, "ABCDEFGHIJKLMNOP", d.Selection().Text, "what is cut is copied, the ellipsis is not")

	d.Select(ui.Position{Node: n, Offset: 2}, ui.Position{Node: n, Offset: 9})
	assert.Equal(t, d.TextRects(n, 2, 6), d.SelectionRects(), "from a letter shown to one cut")

	d.Select(ui.Position{Node: n, Offset: 7}, ui.Position{Node: n, Offset: 9})
	assert.Empty(t, d.SelectionRects(), "letters cut away alone")
}

func TestTheEllipsisAtTheStartOfALineIsNotSelected(t *testing.T) {
	d, n := cutParagraph("rtl", "", "ABCDEF 123456 789")
	shown := d.TextRects(n, 0, 17)
	require.NotEmpty(t, shown)
	ellipsis := shown[0].X
	require.Positive(t, ellipsis, "the ellipsis stands before the letters")

	selectWhole(d, n)
	for _, rect := range d.SelectionRects() {
		assert.GreaterOrEqual(t, rect.X, ellipsis)
	}
	assert.Empty(t, d.TextRects(n, 0, 6), "ABCDEF is cut")
	assert.NotEmpty(t, d.TextRects(n, 12, 13), "the 6 is shown, and found at its place")
}

func TestTheEllipsisOfAClampedBlockIsNotSelected(t *testing.T) {
	const clamp = "display: -webkit-box; white-space: normal; -webkit-line-clamp: 2; -webkit-box-orient: vertical"
	d, n := cutParagraph("ltr", clamp, "aaaa bbbb cccc dddd eeee ffff")

	d.Select(ui.Position{Node: n, Offset: 10}, ui.Position{Node: n, Offset: 19})
	require.Len(t, d.SelectionRects(), 1)
	assert.Equal(t, d.TextRects(n, 10, 18), d.SelectionRects(), "cccc ddd, without the ellipsis")
}

func TestTextCutAwayWholeIsCopied(t *testing.T) {
	d := usual.Document(css.CSS(cutLine))
	p := html.P(
		ui.Text("AB"),
		html.B(ui.Text("CDEFGH")),
		ui.Text(" "),
		html.I(ui.Text("IJKLMNOP")),
		ui.Text(" QRS"),
	)
	d.Body().Append(p)
	d.Layout(geom.V2(400, 300))
	first := p.Children()[0]
	last := p.Children()[4]

	d.Select(ui.Position{Node: first}, ui.Position{Node: last, Offset: 4})
	assert.Equal(t, "ABCDEFGH IJKLMNOP QRS", d.Selection().Text, "as Chrome 158 copies it")
}
