package layout //nolint:testpackage // white-box: the kept layout's write path

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

func absoluteAtTop(top float32) func(*computed.Computed) {
	return func(st *computed.Computed) {
		st.Display = computed.Block
		st.Position = computed.Absolute
		st.Inset.Top = computed.Px(top)
		st.Size.Width = computed.Px(50)
		st.Size.Height = computed.Px(10)
	}
}

func spacerOf(h float32) func(*computed.Computed) {
	return func(st *computed.Computed) {
		st.Display = computed.Block
		st.Size.Height = computed.Px(h)
	}
}

// A badge placed by the page (position: absolute; top: 0) sits in a static wrapper the
// kept layout takes from its cache. Content above the wrapper grows: the wrapper moves
// down, the badge must not; its box is the wrapper's child, so its place in it changes
// though neither was laid out again (#1594).
func TestAnAbsoluteBoxStaysWhereItsContainingBlockPutItWhenItsParentIsKept(t *testing.T) {
	badge := el(dom.Div, absoluteAtTop(0))
	wrapper := el(dom.Div, block, badge, el(dom.P, block, text("some words in the wrapper")))
	spacer := el(dom.Div, spacerOf(40))
	root := el(dom.Div, block, spacer, wrapper)

	var r Retained
	first := layKept(&r, root, 200)
	require.Equal(t, float32(0), first.Of[badge].Rect().Y)

	restyle(spacer, spacerOf(100))
	kept := layKept(&r, root, 200)

	assert.Equal(t, float32(100), kept.Of[wrapper].Rect().Y, "the wrapper moved down")
	assert.Equal(t, float32(0), kept.Of[badge].Rect().Y, "the badge stays at the page's top")
	assert.Equal(t, drawn(lay(root, 200)), drawn(kept))
}
