package layout //nolint:testpackage // tests calc-size() widths of inline blocks on the layout tree

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/lantervale/ember/ui/internal/style"
)

func inlineBlockOf(width style.Length) func(*style.Computed) {
	return func(st *style.Computed) {
		st.Display = style.InlineBlock
		st.Size.Width = width
		st.Padding = style.All(style.Px(5))
		st.BoxSizing = style.ContentBox
	}
}

func TestCalcSizeWorksOnAnInlineBlocksWidth(t *testing.T) {
	plain := el(dom.Span, inlineBlockOf(style.Length{Kind: style.Auto}), text("HH"))
	more := el(dom.Span, inlineBlockOf(style.Length{Kind: style.Auto, Sized: true, Scale: 1, Px: 20}), text("HH"))
	half := el(dom.Span, inlineBlockOf(style.Length{Kind: style.Stretch, Sized: true, Scale: 0.5}), text("HH"))
	tr := lay(el(dom.Div, block, el(dom.Div, block, plain), el(dom.Div, block, more), el(dom.Div, block, half)), 200)

	assert.InDelta(t, tr.Of[plain].Size.X+20, tr.Of[more].Size.X, 0.001, "its shrink-to-fit width and 20 more")
	assert.InDelta(t, 105, tr.Of[half].Size.X, 0.001, "half the 190 the content stretches to, then the padding")
}

func TestInlineBlocksOfAWidthHangingOnTheLineStayOnOneLine(t *testing.T) {
	for _, l := range []style.Length{
		{Kind: style.Fixed, Percent: 25, IsPercent: true},
		{Kind: style.MaxContent, Sized: true, Scale: 1, Percent: 10, IsPercent: true},
	} {
		a := el(dom.Span, inlineBlockOf(l), text("HH HH"))
		b := el(dom.Span, inlineBlockOf(l), text("HH HH"))
		line := el(dom.Div, block, a, b)
		tr := lay(el(dom.Div, block, line), 400)

		assert.InDelta(t, 20, tr.Of[line].Size.Y, 0.001, "two boxes side by side in 400: one line, %+v", l)
	}
}
