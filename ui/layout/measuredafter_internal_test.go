package layout

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

// A box measured at another width once it is laid out is laid out again, as the measure
// lays out the inline blocks in it at that width.
func TestABoxInAnInlineBlockIsAsWideOnceMeasuredNarrower(t *testing.T) {
	t.Parallel()
	shrunk := func(st *computed.Computed) { st.Display = computed.InlineBlock }
	words := el(dom.Div, block, text("some to wrap over"))
	inner := el(dom.Div, shrunk, words)
	outer := el(dom.Div, shrunk, inner, el(dom.Div, block, text("changed")))

	tr := lay(el(dom.Div, block, el(dom.Div, width(50), outer)), 200)

	assert.Equal(t, float32(70), tr.Of[inner].Rect().W)
	assert.Equal(t, tr.Of[inner].Rect(), tr.Of[words].Rect(), "the block fills the inline block")
}

// A table's row passes over cells that stand where it would put them, unless a measure
// laid out the inline blocks in them since.
func TestAnInlineBlockInACellIsAsWideOnceMeasuredNarrower(t *testing.T) {
	t.Parallel()
	shrunk := func(st *computed.Computed) { st.Display = computed.InlineBlock }
	middle := func(st *computed.Computed) { st.VerticalAlign = computed.AlignMiddle }
	for room := float32(10); room <= 200; room += 10 {
		for _, beside := range []string{"c", "changed", "changed to more"} {
			words := el(dom.Div, block, text("some to wrap over"))
			inner := el(dom.Div, shrunk, words)
			cell := el(dom.Td, middle, inner)
			inCell := el(dom.Table, nil, el(dom.Tr, nil, cell, el(dom.Td, middle, text("b"))))
			outer := el(dom.Div, shrunk, inCell, el(dom.Div, block, text(beside)))

			tr := lay(el(dom.Div, block, el(dom.Div, width(room), outer)), 300)

			assert.Equal(t, tr.Of[inner].Rect(), tr.Of[words].Rect(), "in %v, beside %q", room, beside)
		}
	}
}
