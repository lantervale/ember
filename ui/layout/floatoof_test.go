package layout //nolint:testpackage // tests the layout tree and its unexported helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
)

func TestAFloatAfterABrStandsBelowItsLineWithWhatItHolds(t *testing.T) {
	abs := absBox(nil)
	f := el(dom.Div, float(computed.FloatLeft, 50, 50), abs)
	p := el(dom.P, width(200), text("HH"), el(dom.Br, nil), el(dom.Span, nil, f, text("H")))
	tr := Layout(el(dom.Div, block, p), geom.V2(400, 300), ahemFonts{})
	assert.Equal(t, onPage(tr.Of[f]), onPage(tr.Of[abs]), "at its static place, the float's content top-left")
	assert.Equal(t, float32(10), onPage(tr.Of[f]).Y, "on the second line")

	abs = absBox(nil)
	f = el(dom.Div, float(computed.FloatLeft, 50, 50), abs)
	tallLine := func(st *computed.Computed) { st.LineHeight = computed.LineHeight{Px: 40} }
	p = el(dom.Div, func(st *computed.Computed) {
		st.Display = computed.Block
		st.Overflow = computed.Size[computed.Overflow]{Width: computed.Hidden, Height: computed.Hidden}
	},
		el(dom.Span, tallLine, el(dom.Br, nil), f))
	tr = Layout(el(dom.Div, block, p), geom.V2(400, 300), ahemFonts{})
	assert.Equal(t, float32(40), onPage(tr.Of[f]).Y, "below the first line")
	assert.Equal(t, onPage(tr.Of[f]), onPage(tr.Of[abs]), "alone on its line too")

	abs = absBox(nil)
	f = el(dom.Div, float(computed.FloatLeft, 50, 50), abs)
	p = el(dom.Div, func(st *computed.Computed) {
		st.Display = computed.Block
		st.Overflow = computed.Size[computed.Overflow]{Width: computed.Hidden, Height: computed.Hidden}
	},
		el(dom.Span, tallLine, text("\n  "), el(dom.Br, nil), text("\n  "), f, text("\n")))
	tr = Layout(el(dom.Div, block, p), geom.V2(400, 300), ahemFonts{})
	assert.Equal(t, float32(40), onPage(tr.Of[f]).Y, "below the first line, the white space round it collapsed")
	assert.Equal(t, onPage(tr.Of[f]), onPage(tr.Of[abs]), "and what it holds with it")
}
