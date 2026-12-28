package layout //nolint:testpackage // tests the layout tree and its unexported helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

// An icon placed by its box beside an empty padded element, as pages have them, in a box
// narrower than that padding.
func TestALineOfNoTextBreaksAfterAnAbsoluteBox(t *testing.T) {
	absolute := func(st *computed.Computed) { st.Position = computed.Absolute }
	padded := func(st *computed.Computed) {
		st.Padding.Left, st.Padding.Right = computed.Px(5), computed.Px(5)
	}
	narrow := func(st *computed.Computed) {
		block(st)
		width(5)(st)
	}
	span := el(dom.Span, padded)
	d := el(dom.Div, narrow, el(dom.Span, absolute), span)

	tr := lay(el(dom.Div, block, d), 200)

	assert.InDelta(t, 10, tr.Of[span].Size.X, 0.01)
}
