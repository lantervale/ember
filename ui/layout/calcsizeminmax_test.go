package layout //nolint:testpackage // tests calc-size() min and max sizes on the layout tree

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/lantervale/ember/ui/internal/style"
)

func TestCalcSizeWorksOnMinAndMaxSizes(t *testing.T) {
	atLeast := el(dom.Div, func(st *style.Computed) {
		block(st)
		st.Size.Width = style.Px(100)
		st.MinSize.Width = style.Length{Kind: style.Auto, Sized: true, Scale: 1, Px: 150}
	}, text("HH"))
	atMost := el(dom.Div, func(st *style.Computed) {
		block(st)
		st.MaxSize.Width = style.Length{Kind: style.Stretch, Sized: true, Scale: 0.5}
		st.Padding = style.All(style.Px(5))
		st.BoxSizing = style.ContentBox
	}, text("HH"))
	tr := lay(el(dom.Div, block, atLeast, atMost), 200)

	assert.InDelta(t, 150, tr.Of[atLeast].Size.X, 0.001, "an auto minimum of nothing, and 150px")
	assert.InDelta(t, 105, tr.Of[atMost].Size.X, 0.001, "half the 190 the content stretches to, then the padding")
}
