package layout //nolint:testpackage // tests the layout tree and its unexported helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

func spacedAs(ws computed.WhiteSpace, children ...*dom.Node) *dom.Node {
	return el(dom.Span, func(st *computed.Computed) { st.WhiteSpace = ws }, children...)
}

// linesIn is how many lines of 10 the children take in a block w wide.
func linesIn(w float32, ws computed.WhiteSpace, children ...*dom.Node) int {
	p := el(dom.P, func(st *computed.Computed) {
		width(w)(st)
		st.WhiteSpace = ws
	}, children...)
	tr := lay(el(dom.Div, block, p), 400)

	return int(tr.Of[p].Size.Y / 10)
}

func TestALineBreaksAtASpaceCollapsedIntoOneThatWrapsNothing(t *testing.T) {
	t.Parallel()

	const wraps, keeps = computed.Normal, computed.NoWrapSpace

	assert.Equal(t, 2, linesIn(100, keeps, spacedAs(wraps, spacedAs(keeps, text("12345 ")), text(" ")), text("67890")))
	assert.Equal(t, 1, linesIn(100, keeps, spacedAs(keeps, text("12345 ")), text(" "), text("67890")),
		"neither of the two wraps")
	assert.Equal(t, 1, linesIn(110, keeps, spacedAs(wraps, spacedAs(keeps, text("12345 ")), text(" ")), text("67890")),
		"both words have room")
}

func TestKeptSpacesStandOnALineOfTheirOwnWhateverElementHoldsThem(t *testing.T) {
	t.Parallel()

	const kept = computed.PreWrap

	assert.Equal(t, 2, linesIn(20, kept, text("   X")))
	assert.Equal(t, 2, linesIn(20, kept, text(" "), spacedAs(kept, text("  ")), text("X")))
	assert.Equal(t, 2, linesIn(20, kept, spacedAs(kept, text("   ")), text("X")))
	assert.Equal(t, 1, linesIn(40, kept, text(" "), spacedAs(kept, text("  ")), text("X")), "all has room")
}
