package layout //nolint:testpackage // tests the layout tree through the helpers of its tests

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/internal/box"
)

// cutTo has a block keep its text on one line w wide, cut with an ellipsis.
func cutTo(w float32, dir computed.Direction) func(st *computed.Computed) {
	return func(st *computed.Computed) {
		width(w)(st)
		st.Dir = dir
		st.WhiteSpace = computed.NoWrapSpace
		st.Overflow = computed.Size[computed.Overflow]{Width: computed.Hidden, Height: computed.Hidden}
		st.Ellipsis = true
	}
}

func cutFragments(t *testing.T, dir computed.Direction, shown string) []box.Fragment {
	t.Helper()
	p := el(dom.P, cutTo(45, dir), text(shown))
	tr := lay(el(dom.Div, block, p), 200)
	frags := tr.Of[p].Children[0].Lines
	require.Len(t, frags, 2)

	return frags
}

// Hebrew letters stand from the right: a cut on the left of the line drops a word's last
// letters, a cut on its right the first ones.
func TestACutRightToLeftWordKeepsTheLettersBesideThoseShown(t *testing.T) {
	const word = "אבגדהוזח"

	left := cutFragments(t, computed.RTL, word)
	assert.True(t, left[0].Ellipsis)
	assert.Equal(t, "אבג", left[1].Text, "the word's first letters, on its right")
	assert.True(t, left[1].RTL)
	assert.Equal(t, int32(0), left[1].Start)
	assert.Equal(t, int32(3), left[0].Start)

	right := cutFragments(t, computed.LTR, word)
	assert.Equal(t, "וזח", right[0].Text, "the word's last letters, on its left")
	assert.True(t, right[0].RTL)
	assert.Equal(t, int32(5), right[0].Start)
	assert.True(t, right[1].Ellipsis)
	assert.Equal(t, int32(5), right[1].Start)
}

// The first line's text fits, and the padding it repeats alone stands past the box.
func TestAnEdgeRepeatedPastTheBoxCutsNoText(t *testing.T) {
	span := el(dom.Span, func(st *computed.Computed) {
		st.Padding.Right = computed.Px(20)
		st.ClonesDecoration = true
	}, text("HH HH HH"))
	p := el(dom.P, func(st *computed.Computed) {
		width(50)(st)
		st.Overflow = computed.Size[computed.Overflow]{Width: computed.Hidden, Height: computed.Hidden}
		st.Ellipsis = true
	}, span)

	tr := lay(el(dom.Div, block, p), 200)

	assert.Equal(t, []string{"HH HH", "HH"}, lines(tr.Of[span]), "as in Chrome 159")
}
