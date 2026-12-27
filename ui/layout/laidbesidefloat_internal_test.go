package layout

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

// A box measured for its content's width once it is laid out keeps its lines where the
// layout put them, beside its float.
func TestLinesStayBesideAFloatOnceTheirBoxIsMeasured(t *testing.T) {
	t.Parallel()
	shrunk := func(st *computed.Computed) { st.Display = computed.InlineBlock }
	const said = "a word"
	for _, c := range []struct {
		name string
		kids func(float, words *dom.Node) []*dom.Node
	}{
		{"the float first", func(float, words *dom.Node) []*dom.Node { return []*dom.Node{float, words} }},
		{"the float last", func(float, words *dom.Node) []*dom.Node { return []*dom.Node{words, float} }},
		{"words of a span", func(float, words *dom.Node) []*dom.Node {
			return []*dom.Node{el(dom.Span, func(*computed.Computed) {}, words), float}
		}},
		{"a box beside them", func(float, words *dom.Node) []*dom.Node {
			return []*dom.Node{float, words, el(dom.Span, shrunk, text("b"))}
		}},
	} {
		float, words := sideBox(30, 10), text(said)
		held := el(dom.Div, shrunk, el(dom.Div, block, c.kids(float, words)...))

		tr := lay(el(dom.Div, block, el(dom.Div, block, held)), 300)

		assert.Equal(t, float32(30), tr.Of[words].Rect().X, c.name)
		assert.Equal(t, float32(10), tr.Of[held].Rect().H, c.name)
	}
}
