package layout //nolint:testpackage // white-box: builds box trees by hand

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
)

// A wrapping column flex container whose only child is out of flow has no
// line: stretching its lines over its height shares nothing out, and it
// sizes as written (WPT css/css-flexbox/gap-021.html).
func TestAWrappingFlexContainerWithNoLineStretchesNone(t *testing.T) {
	out := el(dom.Div, func(st *computed.Computed) { st.Display, st.Position = computed.Block, computed.Absolute })
	flex := el(dom.Div, func(st *computed.Computed) {
		st.Display, st.Direction, st.Wrap = computed.FlexDisplay, computed.Column, computed.Wrap
		st.Gap = computed.Size[computed.Length]{Width: computed.Px(10)}
		st.Size = computed.Size[computed.Length]{Width: computed.Length{Kind: computed.MaxContent}, Height: computed.Px(100)}
		st.MinSize = computed.Size[computed.Length]{Width: computed.Px(100)}
	}, out)
	tr := lay(el(dom.Div, block, flex), 400)
	assert.Equal(t, float32(100), tr.Of[flex].Size.X, "its min-width")
	assert.Equal(t, float32(100), tr.Of[flex].Size.Y, "its height")
}
