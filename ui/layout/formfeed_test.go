package layout //nolint:testpackage // tests the layout tree and its unexported helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

func TestAFormFeedIsACharacterWhereSpacesCollapse(t *testing.T) {
	t.Parallel()

	for s, want := range map[string]string{
		"a\fb":     "a\fb",
		"a \f b":   "a \f b",
		"a\n\f\nb": "a \f b",
		" \fa":     "\fa",
		"a\f ":     "a\f",
	} {
		n := text(s)
		p := el(dom.P, width(200), n)

		tr := lay(el(dom.Div, block, p), 400)

		assert.Equal(t, []string{want}, lines(tr.Of[p]), "%q", s)
	}
}

func TestAFormFeedTakesNoRoomWhereSpacesAreKept(t *testing.T) {
	t.Parallel()

	for _, ws := range []computed.WhiteSpace{computed.Pre, computed.PreWrap, computed.BreakSpaces} {
		p := el(dom.P, func(st *computed.Computed) {
			width(200)(st)
			st.WhiteSpace = ws
		}, text("a\fb"))

		tr := lay(el(dom.Div, block, p), 400)

		assert.Equal(t, []string{"ab"}, lines(tr.Of[p]), "white-space %v", ws)
	}
}

func TestAFormFeedBetweenBlocksMakesNoLine(t *testing.T) {
	t.Parallel()

	first, second := el(dom.P, block, text("a")), el(dom.P, block, text("b"))
	root := el(dom.Div, block, first, text(" \f "), second)

	tr := lay(root, 400)

	assert.InDelta(t, 20, tr.Of[root].Size.Y, 0.01)
}
