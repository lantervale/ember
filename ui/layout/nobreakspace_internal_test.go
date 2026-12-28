package layout

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

// Justify shares the room of a line out to its no-break spaces as to its spaces, but for
// one that ends the line, and no line breaks at them.
func TestJustifyWidensNoBreakSpaces(t *testing.T) {
	t.Parallel()
	const nbsp = "\u00a0"
	for _, c := range []struct {
		name          string
		before, after string
		edit          func(*computed.Computed)
		want          float32
	}{
		{"with a space", "H" + nbsp, " HHH", nil, 35},
		{"alone", "HHH" + nbsp, "", nil, 90},
		{"at the line's end", "H ", nbsp, nil, 80},
		{"in words that may break", "HHH" + nbsp, "",
			func(st *computed.Computed) { st.BreakWord = true }, 90},
		{"not justified", "HHH" + nbsp, "",
			func(st *computed.Computed) { st.TextAlign = computed.Left }, 40},
		{"of a text that says no", "HHH" + nbsp, "",
			func(st *computed.Computed) { st.Justify = computed.JustifyNone }, 40},
	} {
		word := el(dom.Span, func(*computed.Computed) {}, text("H"))
		p := el(dom.P, func(st *computed.Computed) {
			width(100)(st)
			st.TextAlign = computed.Justify
			if c.edit != nil {
				c.edit(st)
			}
		}, text(c.before), word, text(c.after+" HHHHHHHH"))

		tr := lay(el(dom.Div, block, p), 300)

		assert.Equal(t, c.want, tr.Of[word].Rect().X, c.name)
	}
}
