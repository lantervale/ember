package layout //nolint:testpackage // reads the lines of the inline content, unexported

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

// anywhere is a block w wide whose words break anywhere, 0 for one as narrow as its
// content lets it be.
func anywhere(w float32) func(*computed.Computed) {
	return func(st *computed.Computed) {
		st.Display = computed.Block
		st.Size.Width = computed.Px(w)
		if w == 0 {
			st.Size.Width = computed.Length{Kind: computed.MinContent}
		}
		st.BreakWord = true
		st.BreakAnywhere = true
	}
}

func unwrapped(s string) *dom.Node {
	return el(dom.Span, func(st *computed.Computed) {
		st.WhiteSpace = computed.NoWrapSpace
		st.BreakWord = true
		st.BreakAnywhere = true
	}, text(s))
}

// linesOf is the text of each line of n's content.
func linesOf(n *node) []string {
	c := n.inline
	lines := []string{}
	for _, l := range c.lines(n.final.size.w) {
		shown := ""
		for _, p := range c.pieces[l.from:l.to] {
			shown += p.text
		}
		lines = append(lines, shown)
	}

	return lines
}

func TestALineBreaksBetweenElementsThatDoNotWrap(t *testing.T) {
	for _, c := range []struct {
		name  string
		block *dom.Node
		want  []string
	}{
		{
			name:  "at the last boundary that fits",
			block: el(dom.Div, anywhere(100), unwrapped("X XX"), unwrapped("XX XX"), unwrapped("X XXX")),
			want:  []string{"X XXXX XX", "X XXX"},
		},
		{
			name:  "after each element wider than the line",
			block: el(dom.Div, anywhere(10), unwrapped("X XX"), unwrapped("XX XX"), unwrapped("X XXX")),
			want:  []string{"X XX", "XX XX", "X XXX"},
		},
		{
			name:  "at the space before them first",
			block: el(dom.Div, anywhere(100), text("XX "), unwrapped("X XX"), unwrapped("XX XX"), unwrapped("X XXX")),
			want:  []string{"XX", "X XXXX XX", "X XXX"},
		},
		{
			name:  "not after a space inside one",
			block: el(dom.Div, anywhere(100), unwrapped("XXXXX "), unwrapped("XXXXX")),
			want:  []string{"XXXXX XXXXX"},
		},
		{
			name:  "at their narrowest",
			block: el(dom.Div, anywhere(0), unwrapped("X XX"), unwrapped("XX XX"), unwrapped("X XXX")),
			want:  []string{"X XX", "XX XX", "X XXX"},
		},
	} {
		laid := laidNodes(el(dom.Div, block, c.block), 600)[c.block]
		assert.Equal(t, c.want, linesOf(laid), c.name)
	}
}

func TestNothingBreaksInsideAnElementThatDoesNotWrap(t *testing.T) {
	outer := el(dom.Div, func(st *computed.Computed) {
		anywhere(50)(st)
		st.WhiteSpace = computed.NoWrapSpace
	}, unwrapped("X XX"), unwrapped("XX XX"))

	laid := laidNodes(el(dom.Div, block, outer), 600)[outer]
	assert.Equal(t, []string{"X XXXX XX"}, linesOf(laid))
}
