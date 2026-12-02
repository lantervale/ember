package layout //nolint:testpackage // tests calc-size() heights of positioned boxes on the layout tree

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/lantervale/ember/ui/internal/style"
)

func TestCalcSizeWorksOnAPositionedBoxsHeight(t *testing.T) {
	auto := style.Length{Kind: style.Auto}
	between := style.Sides[style.Length]{Top: style.Px(0), Right: auto, Bottom: style.Px(0), Left: style.Px(0)}
	half := el(dom.Div, func(st *style.Computed) {
		st.Display, st.Position, st.Inset = style.Block, style.Absolute, between
		st.Size.Height = style.Length{Kind: style.Auto, Sized: true, Scale: 0.5}
	}, text("HH"))
	cb := el(dom.Div, func(st *style.Computed) {
		st.Display, st.Position, st.Size.Height = style.Block, style.Relative, style.Px(200)
	}, half)
	tr := lay(el(dom.Div, block, cb), 400)

	assert.InDelta(t, 100, tr.Of[half].Size.Y, 0.001, "half the room between its insets")
}
