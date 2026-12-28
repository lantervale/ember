package layout //nolint:testpackage // reads the pieces of a line

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

// Each count is Chrome 158's, by the room it leaves at each place of a line of that text.
func TestAJustifiedLineTakesRoomAtItsSpacesAndBesideSigns(t *testing.T) {
	for written, want := range map[string]int{
		"ab": 0, "a b": 1, "ab cd ef": 2, "漢": 0, "漢字": 1, "漢a字": 2, "ab漢字cd": 3, "漢 字": 2, "漢\u00a0字": 2,
		"漢、字。": 3, "カー": 1, "한국": 0, "漢字12": 2, "漢-字": 2, "漢…字": 2, "ｱｲ": 1, "漢👍字": 2,
		"漢\u2066字": 1, "漢\u200b字": 1, "漢\u00ad字": 1, "漢\ufe0f字": 1, "漢\u0301字": 1, "か\u3099字": 1,
		"👍\U0001f3fd字": 1, "👨\u200d👩字": 1, "漢a\u0301字": 2, "a\u2066漢": 1,
		"a\u3000b": 2, "漢\u3000字": 2,
	} {
		assert.Equal(t, want, placesOf(t, text(written)), written)
	}
	box := func() *dom.Node {
		return el(dom.Span, func(st *computed.Computed) {
			inlineBlock(st)
			st.Size.Width = computed.Px(10)
		})
	}
	assert.Equal(t, 2, placesOf(t, text("a"), box(), text("b")), "on each side of a box")
	assert.Equal(t, 2, placesOf(t, text("漢"), box(), text("字")), "once between a sign and a box")
	assert.Equal(t, 2, placesOf(t, text("漢字"), box()))
}

func placesOf(t *testing.T, content ...*dom.Node) int {
	t.Helper()
	justified := func(st *computed.Computed) {
		width(500)(st)
		st.TextAlign = computed.Justify
	}
	p := el(dom.P, justified, content...)
	c := laidNodes(el(dom.Div, block, p), 600)[p].inline

	return c.spreadOn(line{from: 0, to: len(c.pieces), hyphen: -1})
}
