package layout //nolint:testpackage // tests the layout tree and its unexported helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

func TestALinesEndBesideAZeroWidthSpaceTakesNoRoom(t *testing.T) {
	t.Parallel()

	for source, want := range map[string]float32{
		"HH\u200b\nHH":              40,
		"HH\u200b  \n  HH":          40,
		"HH\n\u200bHH":              40,
		"HH \n\n \u200bHH":          40,
		"HH\nHH":                    50,
		"HH\u200b HH":               50,
		"HH \u200bHH":               50,
		"H H\u200b\nHH\nH\n\u200bH": 80,
	} {
		inline := el(dom.Span, func(st *computed.Computed) { st.Display = computed.InlineBlock }, text(source))
		tr := Layout(el(dom.Div, block, inline), geom.V2(400, 100), ahemFonts{})

		assert.InDelta(t, want, tr.Of[inline].Size.X, 0.01, "%q", source)
	}
}

func TestAKeptLinesEndBesideAZeroWidthSpaceStillBreaks(t *testing.T) {
	t.Parallel()

	kept := func(st *computed.Computed) {
		st.Display = computed.InlineBlock
		st.WhiteSpace = computed.PreLine
	}
	inline := el(dom.Span, kept, text("HH\u200b\nHH"))
	tr := Layout(el(dom.Div, block, inline), geom.V2(400, 100), ahemFonts{})

	assert.InDelta(t, 20, tr.Of[inline].Size.X, 0.01)
}

func TestALinesEndBesideAZeroWidthSpaceOfAnotherElementTakesNoRoom(t *testing.T) {
	t.Parallel()

	span := func(s string) *dom.Node { return el(dom.Span, nil, text(s)) }
	floated := func() *dom.Node {
		return el(dom.Span, func(st *computed.Computed) {
			st.Display = computed.Block
			st.Float = computed.FloatLeft
		})
	}
	placed := func() *dom.Node {
		return el(dom.Span, func(st *computed.Computed) { st.Position = computed.Absolute }, text("H"))
	}
	box := func() *dom.Node {
		return el(dom.Span, func(st *computed.Computed) { st.Display = computed.InlineBlock })
	}

	for name, c := range map[string]struct {
		content []*dom.Node
		want    float32
	}{
		"before it, in a span":        {[]*dom.Node{text("HH"), span("\u200b"), text("\nHH")}, 40},
		"after it, in a span":         {[]*dom.Node{text("HH\n"), span("\u200b"), text("HH")}, 40},
		"with an empty span between":  {[]*dom.Node{text("HH\u200b"), span(""), text(" \n HH")}, 40},
		"with a float between":        {[]*dom.Node{text("HH\u200b"), floated(), text("\nHH")}, 40},
		"with a placed box between":   {[]*dom.Node{text("HH\u200b"), placed(), text("\nHH")}, 40},
		"with a box in line between":  {[]*dom.Node{text("HH\u200b"), box(), text("\nHH")}, 50},
		"a space, which is no end":    {[]*dom.Node{text("HH"), span("\u200b"), text(" HH")}, 50},
		"no zero-width space between": {[]*dom.Node{text("HH"), span("H"), text("\nHH")}, 60},
	} {
		inline := el(dom.Span, func(st *computed.Computed) { st.Display = computed.InlineBlock }, c.content...)
		tr := Layout(el(dom.Div, block, inline), geom.V2(400, 100), ahemFonts{})

		assert.InDelta(t, c.want, tr.Of[inline].Size.X, 0.01, name)
	}
}
