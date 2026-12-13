package layout //nolint:testpackage // white-box: builds box trees by hand

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/lantervale/ember/ui/internal/style"
)

// A wrapping column flex container whose only child is out of flow has no
// line: stretching its lines over its height shares nothing out, and it
// sizes as written (WPT css/css-flexbox/gap-021.html).
func TestAWrappingFlexContainerWithNoLineStretchesNone(t *testing.T) {
	out := el(dom.Div, func(st *style.Computed) { st.Display, st.Position = style.Block, style.Absolute })
	flex := el(dom.Div, func(st *style.Computed) {
		st.Display, st.Direction, st.Wrap = style.FlexDisplay, style.Column, style.Wrap
		st.Gap = style.Size[style.Length]{Width: style.Px(10)}
		st.Size = style.Size[style.Length]{Width: style.Length{Kind: style.MaxContent}, Height: style.Px(100)}
		st.MinSize = style.Size[style.Length]{Width: style.Px(100)}
	}, out)
	tr := lay(el(dom.Div, block, flex), 400)
	assert.Equal(t, float32(100), tr.Of[flex].Size.X, "its min-width")
	assert.Equal(t, float32(100), tr.Of[flex].Size.Y, "its height")
}
