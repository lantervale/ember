package layout //nolint:testpackage // tests content keywords in min and max widths on the layout tree

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/lantervale/ember/ui/internal/style"
)

func TestAContentKeywordLimitsABlocksWidth(t *testing.T) {
	plain := el(dom.Div, func(st *style.Computed) {
		block(st)
		st.Size.Width = style.Length{Kind: style.MaxContent}
	}, text("HH HH"))
	atLeast := el(dom.Div, func(st *style.Computed) {
		block(st)
		st.Size.Width = style.Px(20)
		st.MinSize.Width = style.Length{Kind: style.MaxContent}
	}, text("HH HH"))
	atMost := el(dom.Div, func(st *style.Computed) {
		block(st)
		st.MaxSize.Width = style.Length{Kind: style.MaxContent, Sized: true, Scale: 1, Px: 10}
	}, text("HH HH"))
	tr := lay(el(dom.Div, block, plain, atLeast, atMost), 400)

	assert.InDelta(t, tr.Of[plain].Size.X, tr.Of[atLeast].Size.X, 0.001, "no narrower than its max-content width")
	assert.InDelta(t, tr.Of[plain].Size.X+10, tr.Of[atMost].Size.X, 0.001, "no wider than its max-content width and 10px")
}
