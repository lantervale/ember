package layout //nolint:testpackage // tests the layout tree and its unexported helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui/internal/box"
	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
)

func onPage(b *box.Box) geom.Vec2 {
	var p geom.Vec2
	for ; b != nil; b = b.Parent {
		p = p.Add(b.Pos)
	}
	return p
}

func absBox(edit func(*computed.Computed)) *dom.Node {
	return el(dom.Div, func(st *computed.Computed) {
		st.Display = computed.Block
		st.Position = computed.Absolute
		st.Size = computed.Size[computed.Length]{Width: computed.Px(5), Height: computed.Px(5)}
		if edit != nil {
			edit(st)
		}
	})
}

func TestAnOutOfFlowBoxInASpanStartsWhereItStandsInTheLine(t *testing.T) {
	abs := absBox(func(st *computed.Computed) { st.StaticInline = true })
	p := el(dom.P, width(200), text("HHH "), el(dom.Span, nil, text("HH"), abs, text("H")))
	tr := Layout(el(dom.Div, block, p), geom.V2(400, 300), ahemFonts{})
	assert.Equal(t, onPage(tr.Of[p]).Add(geom.V2(60, 0)), onPage(tr.Of[abs]), "after HHH, the space and HH")
}

func TestABlockLevelOutOfFlowBoxInASpanStartsTheNextLine(t *testing.T) {
	abs := absBox(nil)
	p := el(dom.P, width(200), text("HHH "), el(dom.Span, nil, text("HH"), abs, text("H")))
	tr := Layout(el(dom.Div, block, p), geom.V2(400, 300), ahemFonts{})
	assert.Equal(t, onPage(tr.Of[p]).Add(geom.V2(0, 10)), onPage(tr.Of[abs]), "below the line, at its start, as Chrome's")
}

func TestAPositionedSpanIsTheContainingBlockOfWhatItHolds(t *testing.T) {
	abs := absBox(func(st *computed.Computed) {
		st.Inset.Right = computed.Px(0)
		st.Inset.Bottom = computed.Px(0)
	})
	s := el(dom.Span, func(st *computed.Computed) {
		st.Position = computed.Relative
		st.Padding.Left = computed.Px(2)
	}, text("HH"), abs, text("H"))
	outer := el(dom.Div, func(st *computed.Computed) { st.Display = computed.Block; st.Position = computed.Relative },
		el(dom.P, width(200), text("HHH "), s))
	tr := Layout(el(dom.Div, block, outer), geom.V2(400, 300), ahemFonts{})
	p := onPage(tr.Of[outer.Children()[0]])
	assert.Equal(t, p.Add(geom.V2(40+2+30-5, 10-5)), onPage(tr.Of[abs]), "the span's padding box, not the outer div")
}

func TestABlockLevelOutOfFlowBoxStartsARightToLeftLineAtItsRight(t *testing.T) {
	rtl := func(st *computed.Computed) { width(200)(st); st.Dir = computed.RTL }
	first, after := absBox(nil), absBox(nil)
	a := el(dom.P, rtl, first, text("HHH"))
	b := el(dom.P, rtl, text("HHH"), after)
	tr := Layout(el(dom.Div, block, a, b), geom.V2(400, 300), ahemFonts{})
	assert.Equal(t, onPage(tr.Of[a]).Add(geom.V2(195, 0)), onPage(tr.Of[first]), "at the line's right, on it")
	assert.Equal(t, onPage(tr.Of[b]).Add(geom.V2(195, 10)), onPage(tr.Of[after]), "at the right, below the text")
}

func TestABlockLevelOutOfFlowBoxAfterAFramedInlineStartStartsTheNextLine(t *testing.T) {
	abs := absBox(nil)
	framed := func(st *computed.Computed) {
		st.Border.Left, st.BorderStyle.Left = 20, computed.BorderSolid
		st.Margin.Left = computed.Px(-20)
	}
	p := el(dom.P, width(200), el(dom.Span, framed, abs, text("H")))
	tr := Layout(el(dom.Div, block, p), geom.V2(400, 300), ahemFonts{})
	assert.Equal(t, onPage(tr.Of[p]).Add(geom.V2(0, 10)), onPage(tr.Of[abs]),
		"a border and a margin adding up to nothing still make the line hold something, as Chrome's")
}
