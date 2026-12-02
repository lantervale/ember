package layout //nolint:testpackage // tests content-keyword min and max sizes on the layout tree

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/lantervale/ember/ui/internal/style"
)

func TestEveryBoxKeepsToItsContentKeywordMinAndMaxSizes(t *testing.T) {
	plain := el(dom.Span, func(st *style.Computed) { st.Display = style.InlineBlock }, text("HH HH"))
	wide := el(dom.Span, func(st *style.Computed) {
		st.Display = style.InlineBlock
		st.Size.Width = style.Px(20)
		st.MinSize.Width = style.Length{Kind: style.MaxContent}
	}, text("HH HH"))
	tall := el(dom.Div, func(st *style.Computed) {
		st.Display = style.Block
		st.Size.Height = style.Px(4)
		st.MinSize.Height = style.Length{Kind: style.MaxContent, Sized: true, Scale: 1, Px: 6}
	}, text("HH HH"))
	row := func(st *style.Computed) { st.Display = style.FlexDisplay }
	tr := lay(el(dom.Div, block, el(dom.Div, block, plain), el(dom.Div, block, wide), el(dom.Div, row, tall)), 400)

	assert.InDelta(t, tr.Of[plain].Size.X, tr.Of[wide].Size.X, 0.001, "an inline block no narrower than its content")
	assert.InDelta(t, 16, tr.Of[tall].Size.Y, 0.001, "a flex item no shorter than its line and 6px")
}
