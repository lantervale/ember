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

func relativeBlock(st *computed.Computed) {
	st.Display = computed.Block
	st.Position = computed.Relative
}

func absoluteAtBottom(st *computed.Computed) {
	st.Display = computed.Block
	st.Position = computed.Absolute
	st.Inset.Bottom = computed.Px(0)
	st.Size.Width = computed.Px(50)
	st.Size.Height = computed.Px(10)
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

// The other way round: the wrapper stays where it is and the containing block grows. A
// badge pinned to the page's bottom (position: absolute; bottom: 0) sits in a static
// wrapper above a spacer; the spacer grows, the page's bottom moves down, the badge must
// follow it. The wrapper is still, so nothing above the badge is written: the badge's
// containing block placed it anew, and what lies between must be written to reach it
// (engine-core's case on #1607).
func TestAnAbsoluteBoxFollowsItsContainingBlockWhenItsStillParentDoesNot(t *testing.T) {
	badge := el(dom.Div, absoluteAtBottom)
	wrapper := el(dom.Div, block, badge, el(dom.P, block, text("some words in the wrapper")))
	spacer := el(dom.Div, spacerOf(40))
	page := el(dom.Div, relativeBlock, wrapper, spacer)
	root := el(dom.Div, block, page)

	var r Retained
	first := layKept(&r, root, 200)
	bottom := first.Of[page].Rect().H
	require.Equal(t, bottom-10, first.Of[badge].Rect().Y)

	for _, h := range []float32{100, 300} {
		restyle(spacer, spacerOf(h))
		kept := layKept(&r, root, 200)

		bottom = kept.Of[page].Rect().H
		assert.Equal(t, bottom-10, kept.Of[badge].Rect().Y, "the badge follows the page's bottom at %v", h)
		assert.Equal(t, drawn(lay(root, 200)), drawn(kept))
	}
}
