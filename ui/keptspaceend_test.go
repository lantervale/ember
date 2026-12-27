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

// spanLaid is a span of text in a block 140 wide at 0, laid out, before a word that does
// not fit after it.
type spanLaid struct {
	document *ui.Document
	span     *ui.Node
}

func spanOn(style, text string) spanLaid {
	d := usual.Document(css.CSS(`
body { margin: 0 }
div { width: 140px; font-size: 20px; white-space: pre-wrap }
`))
	span := html.Span(ui.Text(text))
	d.Body().Append(html.Div(css.Style(style), span, ui.Text("XXXXXXXXX")))
	d.Layout(geom.V2(400, 300))

	return spanLaid{document: d, span: span}
}

// lettersOn is where the first letters of a span stand, from the left to the right.
func lettersOn(t *testing.T, laid spanLaid, letters int) (float32, float32) {
	t.Helper()

	rects := laid.document.TextRects(laid.span.Children()[0], 0, letters)
	require.NotEmpty(t, rects)
	from, to := rects[0].X, rects[0].X
	for _, r := range rects {
		from = min(from, r.X)
		to = max(to, r.X+r.W)
	}

	return from, to
}

func TestTheKeptSpaceEndingALineBeforeASpansEndHangs(t *testing.T) {
	for _, c := range []struct {
		name  string
		style string
		text  string
		from  float32
		to    float32
	}{
		{
			name:  "justified",
			style: "text-align: justify",
			text:  "XX XX ",
			from:  0,
			to:    140,
		},
		{
			name:  "justified, two spaces",
			style: "text-align: justify",
			text:  "XX XX  ",
			from:  0,
			to:    140,
		},
		{
			name:  "justified, right to left",
			style: "text-align: justify; direction: rtl",
			text:  "XX XX ",
			from:  0,
			to:    140,
		},
		{
			name:  "at the right",
			style: "text-align: right",
			text:  "XX XX ",
			from:  -1,
			to:    140,
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			span := spanOn(c.style, c.text)
			from, to := lettersOn(t, span, 5)
			if c.from >= 0 {
				assert.InDelta(t, c.from, from, 0.1, "the first letter's left")
			}
			if c.to >= 0 {
				assert.InDelta(t, c.to, to, 0.1, "the last letter's right")
			}
		})
	}
}

func TestTheKeptSpaceOfARightToLeftLineHangsAtItsLeft(t *testing.T) {
	plain := spanOn("", "XX XX ")
	_, width := lettersOn(t, plain, 5)

	laid := spanOn("text-align: left; direction: rtl", "XX XX ")
	box, ok := laid.document.BoxOf(laid.span)
	require.True(t, ok)
	assert.Less(t, box.X, float32(0), "the space hangs past the block's left")
	assert.InDelta(t, width, box.X+box.W, 0.1, "the letters start at the block's left")
}
