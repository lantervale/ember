package layout

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

// Under white-space: pre a tab does not hang: one that does not fit goes to the next line
// where the text before it wraps, and takes its room in the narrowest width.
func TestATabOfTextThatDoesNotWrapTakesItsRoom(t *testing.T) {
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
		{"too wide for the line", "a ", "\t", " b", 35, 3, 40},
		{"fits after the word", "a ", "\t", " b", 45, 2, 40},
		{"in a text too wide for the line", "a ", "c\td", " b", 45, 3, 50},
		{"no space round it, too wide", "a", "\t", "b", 35, 2, 40},
		{"no space round it, fits", "a", "\t", "b", 45, 2, 40},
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

// No line breaks between two spaces: the tab after them stays with the word before.
func TestATabAfterKeptSpacesStaysWithThem(t *testing.T) {
	t.Parallel()
	kept := el(dom.Span, tabbedInline(40), text("  \t"))
	p := el(dom.P, width(35), text("a "), kept, text(" b"))

	tr := lay(el(dom.Div, block, p), 300)

	assert.Equal(t, float32(20), tr.Of[p].Rect().H)
}

// tabbedInline is an inline element of white-space: pre with tab stops stop apart.
func tabbedInline(stop float32) func(*computed.Computed) {
	return func(st *computed.Computed) {
		st.WhiteSpace = computed.Pre
		st.TabSize = computed.TabSize{Px: stop, Length: true}
	}
}
