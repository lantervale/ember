package layout

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

// Under white-space: pre spaces and tabs do not hang: those that do not fit go to the next
// line where the space before them wraps, and take their room in the narrowest width.
func TestSpacesOfTextThatDoesNotWrapTakeTheirRoom(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name   string
		before string
		kept   string
		after  string
		wide   float32
		lines  int
		min    float32
	}{
		{"a tab too wide for the line", "a ", "\t", " b", 35, 3, 40},
		{"a tab that fits after the word", "a ", "\t", " b", 45, 2, 40},
		{"in a text too wide for the line", "a ", "c\td", " b", 45, 3, 50},
		{"no space round a tab", "a", "\t", "b", 35, 1, 50},
		{"spaces and a word too wide for the line", "a ", "  c", " b", 45, 3, 30},
		{"spaces and a word that fit", "a ", "  c", " b", 55, 2, 30},
		{"no space round spaces", "a", "  ", "b", 25, 1, 40},
		{"a tab after spaces", "a ", "  \t", " b", 35, 3, 40},
	} {
		p := func(w computed.Length) *dom.Node {
			sized := func(st *computed.Computed) {
				st.Display = computed.Block
				st.Size.Width = w
			}
			return el(dom.P, sized,
				text(c.before),
				el(dom.Span, tabbedInline(40), text(c.kept)),
				text(c.after),
			)
		}

		laid := p(computed.Px(c.wide))
		tr := lay(el(dom.Div, block, laid), 300)
		assert.Equal(t, float32(10*c.lines), tr.Of[laid].Rect().H, c.name)

		narrow := p(computed.Length{Kind: computed.MinContent})
		tr = lay(el(dom.Div, block, narrow), 300)
		assert.Equal(t, c.min, tr.Of[narrow].Rect().W, c.name+", min-content")
	}
}

// tabbedInline is an inline element of white-space: pre with tab stops stop apart.
func tabbedInline(stop float32) func(*computed.Computed) {
	return func(st *computed.Computed) {
		st.WhiteSpace = computed.Pre
		st.TabSize = computed.TabSize{Px: stop, Length: true}
	}
}
