package layout //nolint:testpackage // tests the layout tree and its unexported helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
)

func breakSpaces(w float32, edits ...func(*computed.Computed)) func(*computed.Computed) {
	return func(st *computed.Computed) {
		width(w)(st)
		st.WhiteSpace = computed.BreakSpaces
		for _, e := range edits {
			e(st)
		}
	}
}

func TestBreakSpacesTakeRoomAtALinesEnd(t *testing.T) {
	p := el(dom.P, breakSpaces(50), text("HH   HH"))
	tr := lay(el(dom.Div, block, p), 300)
	assert.Equal(t, []string{"HH   ", "HH"}, lines(tr.Of[p]))
	assert.Equal(t, float32(50), tr.Of[p].Children[0].Size.X, "the spaces are the line's")
}

func TestBreakSpacesBreakAfterEachSpace(t *testing.T) {
	p := el(dom.P, breakSpaces(0), text("HH  HH"))
	tr := lay(el(dom.Div, block, p), 300)
	assert.Equal(t, []string{"HH ", " ", "HH"}, lines(tr.Of[p]), "the first space stays with its word")
}

func TestBreakSpacesKeepTheFirstSpaceWithItsWord(t *testing.T) {
	p := el(dom.P, breakSpaces(30), text("HHH HH"))
	tr := lay(el(dom.Div, block, p), 300)
	assert.Equal(t, []string{"HHH ", "HH"}, lines(tr.Of[p]))
}

func TestBreakSpacesStartALineWithTheSpacesThatWrap(t *testing.T) {
	p := el(dom.P, breakSpaces(40), text("HHH  HH"))
	tr := lay(el(dom.Div, block, p), 300)
	assert.Equal(t, []string{"HHH ", " HH"}, lines(tr.Of[p]))
}

func TestBreakSpacesBreakingAnywhere(t *testing.T) {
	p := el(dom.P, breakSpaces(30, func(st *computed.Computed) { st.LineBreak = computed.LineBreakAnywhere }),
		text("HHH  HHHH"))
	tr := lay(el(dom.Div, block, p), 300)
	assert.Equal(t, []string{"HHH", "  H", "HHH"}, lines(tr.Of[p]))
}

func TestBreakSpacesAreInTheContentSizes(t *testing.T) {
	p := el(dom.P, func(st *computed.Computed) {
		st.Display, st.WhiteSpace = computed.InlineBlock, computed.BreakSpaces
	}, text("HH   "))
	tr := lay(el(dom.Div, block, p), 300)
	assert.Equal(t, float32(50), tr.Of[p].Size.X)

	p = el(dom.P, func(st *computed.Computed) {
		st.Display, st.WhiteSpace, st.Size.Width = computed.Block, computed.BreakSpaces,
			computed.Length{Kind: computed.MinContent}
	}, text("H  HHH  "))
	tr = lay(el(dom.Div, block, p), 300)
	assert.Equal(t, float32(40), tr.Of[p].Size.X, "HHH and the space after it")
}
