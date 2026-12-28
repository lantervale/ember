package layout

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

// A space collapses into one that collapses before it, not into one its text keeps.
func TestASpaceAfterKeptOnesStays(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name string
		ws   computed.WhiteSpace
		kept string
		want float32
	}{
		{"after spaces of pre", computed.Pre, "  ", 40},
		{"after spaces of pre-wrap", computed.PreWrap, "  ", 40},
		{"after spaces of break-spaces", computed.BreakSpaces, "  ", 40},
		{"after a word and a space of pre", computed.Pre, "c ", 40},
		{"after a space that collapses", computed.NoWrapSpace, "  ", 20},
	} {
		after := el(dom.Span, func(*computed.Computed) {}, text("b"))
		p := el(dom.P, block,
			text("a"),
			el(dom.Span, func(st *computed.Computed) { st.WhiteSpace = c.ws }, text(c.kept)),
			text(" "),
			after,
		)

		tr := lay(el(dom.Div, block, p), 300)

		assert.Equal(t, c.want, tr.Of[after].Rect().X, c.name)
	}
}
