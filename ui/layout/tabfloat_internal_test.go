package layout

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

// Tab stops stand on the content box's edge, whatever floats take beside the line.
func TestTabStopsBesideAFloatAreThoseOfTheOtherLines(t *testing.T) {
	t.Parallel()
	const content = 200
	indented := func(st *computed.Computed) { st.TextIndent = computed.Px(10) }
	for _, c := range []struct {
		name string
		dir  computed.Direction
		edit func(*computed.Computed)
		want float32
	}{
		{"left to right", computed.LTR, block, 80},
		{"right to left", computed.RTL, block, content - 80 - 10},
		{"with a text-indent", computed.LTR, indented, 80},
	} {
		after := el(dom.Span, func(*computed.Computed) {}, text("b"))
		p := el(dom.P, func(st *computed.Computed) {
			tabbed(computed.Pre, 40)(st)
			width(content)(st)
			st.Dir = c.dir
			c.edit(st)
		}, startBox(50, 10, c.dir), text("a\t"), after)

		tr := lay(el(dom.Div, block, p), 300)

		assert.Equal(t, c.want, tr.Of[after].Rect().X, c.name)
	}
}

// startBox is a float w wide and h high at the start of lines of direction dir.
func startBox(w, h float32, dir computed.Direction) *dom.Node {
	return el(dom.Div, func(st *computed.Computed) {
		block(st)
		st.Float = computed.FloatLeft
		if dir == computed.RTL {
			st.Float = computed.FloatRight
		}
		st.Size.Width = computed.Px(w)
		st.Size.Height = computed.Px(h)
	})
}
