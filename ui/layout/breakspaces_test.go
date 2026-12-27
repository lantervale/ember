package layout //nolint:testpackage // tests the layout tree and its unexported helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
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

func TestBreakSpacesBreakBeforeASpaceThatDoesNotFitWhereWordsMayBreak(t *testing.T) {
	t.Parallel()
	anywhere := func(st *computed.Computed) { st.BreakWord, st.BreakAnywhere = true, true }
	breakWord := func(st *computed.Computed) { st.BreakWord = true }
	wordBreak := func(st *computed.Computed) { st.WordBreak = computed.WordBreakBreakWord }

	for name, c := range map[string]struct {
		content []*dom.Node
		want    []string
	}{
		"after a word as wide as the line": {[]*dom.Node{text("HHHH HH")}, []string{"HHHH", " HH"}},
		"after a space that opens it":      {[]*dom.Node{text(" HHHH HHH")}, []string{" ", "HHHH", " HHH"}},
		"after a word that fits with it":   {[]*dom.Node{text("HHH HH")}, []string{"HHH ", "HH"}},
		"after a word cut before":          {[]*dom.Node{text("HHHHHH HH")}, []string{"HHHH", "HH ", "HH"}},
		"where the space ends the text":    {[]*dom.Node{text("HHHH HHHH ")}, []string{"HHHH", " ", "HHHH", " "}},
	} {
		for word, may := range map[string]func(*computed.Computed){
			"anywhere": anywhere, "break-word": breakWord, "word-break": wordBreak,
		} {
			p := el(dom.P, breakSpaces(40, may), c.content...)

			tr := lay(el(dom.Div, block, p), 300)

			assert.Equal(t, c.want, lines(tr.Of[p]), "%s, %s", name, word)
		}
	}
}

func TestBreakSpacesBreakBeforeASpaceAnElementOpens(t *testing.T) {
	t.Parallel()
	inline := func(st *computed.Computed) {
		st.WhiteSpace = computed.BreakSpaces
		st.BreakWord = true
	}
	span := el(dom.Span, inline, text(" HH"))
	p := el(dom.P, breakSpaces(40, inline), text("HHHH"), span)

	tr := lay(el(dom.Div, block, p), 300)

	assert.Equal(t, []string{"HHHH"}, lines(tr.Of[p]))
	assert.Equal(t, []string{" HH"}, lines(tr.Of[span]))
}

func TestAFloatNarrowerThanItsWordIsAsTallAsItsLines(t *testing.T) {
	t.Parallel()
	for content, want := range map[string]geom.Vec2{
		"HH":  {X: 20, Y: 10},
		"H  ": {X: 20, Y: 20},
	} {
		float := el(dom.P, func(st *computed.Computed) {
			st.Display, st.Float = computed.Block, computed.FloatLeft
			st.WhiteSpace = computed.BreakSpaces
			st.BreakWord = true
		}, text(content))

		tr := lay(el(dom.Div, width(0), float), 300)

		assert.Equal(t, want, tr.Of[float].Size, "%q", content)
	}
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
