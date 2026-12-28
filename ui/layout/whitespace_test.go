package layout //nolint:testpackage // tests the layout tree and its unexported helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

func padRight(px float32) func(*computed.Computed) {
	return func(st *computed.Computed) { st.Padding.Right = computed.Px(px) }
}

func padLeft5(st *computed.Computed) { st.Padding.Left = computed.Px(5) }

func TestASpanAloneInItsBlockIsAsWideAsItsWords(t *testing.T) {
	a := el(dom.Span, nil, text("\n\t\t\tHH HH\t\t\t"))
	li := el(dom.Li, block, a, text("\n\t\t"))
	tr := lay(el(dom.Div, width(200), li), 200)
	assert.Equal(t, geom.Rect{W: 50, H: 10}, tr.Of[a].Rect(), "neither the space before HH nor the one after HH")
	assert.Equal(t, []string{"HH HH"}, lines(tr.Of[a]))
}

func TestSpacesAZeroWidthSpaceKeepsApartNeverCollapse(t *testing.T) {
	apart := el(dom.Span, nil, text("\u200b \u200b \u200b \u200b"))
	inside := el(dom.Span, nil, text(" \u200b \u200b "))
	tr := lay(el(dom.Div, block,
		el(dom.P, block, text("H"), apart, text("H")),
		el(dom.P, block, text("H"), inside, text("H")),
	), 200)
	assert.InDelta(t, 30, tr.Of[apart].Rect().W, 1e-3, "three spaces, a zero-width space between each")
	assert.InDelta(t, 30, tr.Of[inside].Rect().W, 1e-3)
}

func TestASpaceBeforeASpansEndIsDroppedAtTheLinesEnd(t *testing.T) {
	s := el(dom.Span, nil, text("HH  "))
	inner := el(dom.Span, nil, text(" HH "))
	outer := el(dom.Span, nil, inner, text(" "))
	blank := el(dom.Span, nil, text(" "))
	padded := el(dom.Span, padRight(5), text("HH "))
	empty := el(dom.Span, nil)
	tr := lay(el(dom.Div, block,
		el(dom.P, block, text("HH "), s),
		el(dom.P, block, outer),
		el(dom.P, block, text("HH"), blank),
		el(dom.P, block, text("HH "), padded, text(" "), empty),
	), 200)
	assert.Equal(t, float32(30), tr.Of[s].Rect().X)
	assert.Equal(t, float32(20), tr.Of[s].Size.X)
	assert.Equal(t, float32(20), tr.Of[inner].Size.X, "a nested span's too")
	assert.Equal(t, float32(20), tr.Of[outer].Size.X)
	assert.Equal(t, float32(20), tr.Of[blank].Rect().X, "a span of spaces alone ends where it starts")
	assert.Zero(t, tr.Of[blank].Size.X)
	assert.Equal(t, float32(25), tr.Of[padded].Size.X, "its padding follows its last word")
	assert.Equal(t, float32(55), tr.Of[empty].Rect().X, "what follows it on the line has no space before it either")
}

func TestSpacesInsideASpanStayInTheMiddleOfALine(t *testing.T) {
	s := el(dom.Span, nil, text(" H "))
	last := el(dom.Span, nil, text("H "))
	p := el(dom.P, block, text("H"), s, text("H "), last, text("H"))
	tr := lay(el(dom.Div, block, p), 200)
	assert.Equal(t, float32(10), tr.Of[s].Rect().X)
	assert.Equal(t, float32(30), tr.Of[s].Size.X)
	assert.Equal(t, float32(20), tr.Of[last].Size.X, "the space before its end, words following")
	assert.Equal(t, float32(90), tr.Of[p].Content.X)
}

func TestASpaceBeforeASpansEndAtAWrap(t *testing.T) {
	s := el(dom.Span, nil, text("HHH HH "))
	p := el(dom.P, width(50), text("HH "), s, text("HHH"))
	tr := lay(el(dom.Div, block, p), 200)
	assert.Equal(t, float32(40), tr.Of[p].Size.Y, "HH, HHH, HH and HHH: the span's end takes no line")
	frags := tr.Of[s].Fragments
	require.Len(t, frags, 2)
	assert.Equal(t, float32(20), frags[1].W, "HH without the space after it")

	fit := el(dom.Span, nil, text("HH "))
	p = el(dom.P, width(50), text("HH "), fit, text("HH"))
	tr = lay(el(dom.Div, block, p), 200)
	assert.Equal(t, float32(20), tr.Of[p].Size.Y, "HH HH fills the line, the space past its end")
	assert.Equal(t, float32(20), tr.Of[fit].Size.X)

	padded := el(dom.Span, padRight(5), text("HH "))
	p = el(dom.P, width(50), text("HH "), padded, text("HH"))
	tr = lay(el(dom.Div, block, p), 200)
	assert.Equal(t, float32(20), tr.Of[p].Size.Y, "HH HH and the padding past the line's end, then HH")
	assert.Equal(t, geom.Rect{X: 30, W: 25, H: 10}, tr.Of[padded].Rect(), "its end stays with its last word")
}

func TestASpanStartingWithASpaceAtAWrap(t *testing.T) {
	s := el(dom.Span, nil, text(" HHH"))
	p := el(dom.P, width(50), text("HHH"), s)
	tr := lay(el(dom.Div, block, p), 200)
	require.Len(t, tr.Of[s].Fragments, 1, "nothing of it on the first line")
	assert.Equal(t, geom.Rect{Y: 10, W: 30, H: 10}, tr.Of[s].Rect())

	fits := el(dom.Span, padLeft5, text(" HHH"))
	p = el(dom.P, width(50), text("HHH"), fits)
	tr = lay(el(dom.Div, block, p), 200)
	require.Len(t, tr.Of[fits].Fragments, 2)
	assert.Equal(t, geom.Rect{X: 30, W: 5, H: 10}, tr.Of[fits].Fragments[0], "its padding fits after HHH and stays")
	assert.Equal(t, geom.Rect{Y: 10, W: 30, H: 10}, tr.Of[fits].Fragments[1])

	s = el(dom.Span, padLeft5, text(" HHH"))
	p = el(dom.P, width(32), text("HHH"), s)
	tr = lay(el(dom.Div, block, p), 200)
	require.Len(t, tr.Of[s].Fragments, 1, "its padding has no room after HHH")
	assert.Equal(t, geom.Rect{Y: 10, W: 35, H: 10}, tr.Of[s].Rect())
	assert.Equal(t, float32(5), tr.Of[s].Children[0].Rect().X, "no space between its padding and its word")

	same := el(dom.Span, padLeft5, text(" H"))
	p = el(dom.P, width(60), text("HHH"), same)
	tr = lay(el(dom.Div, block, p), 200)
	assert.Equal(t, geom.Rect{X: 30, W: 25, H: 10}, tr.Of[same].Rect(), "on the same line the space stays")
}

func TestPreservedSpacesStayAtASpansEdges(t *testing.T) {
	for _, ws := range []computed.WhiteSpace{computed.Pre, computed.PreWrap} {
		keep := func(st *computed.Computed) { st.WhiteSpace = ws }
		s := el(dom.Span, keep, text(" H "))
		tr := lay(el(dom.Div, block, el(dom.P, func(st *computed.Computed) { block(st); keep(st) }, s)), 200)
		assert.Equal(t, float32(30), tr.Of[s].Size.X)
	}
}

func TestContentWidthsLeaveOutSpacesAtASpansEdges(t *testing.T) {
	sized := func(w computed.Length, kids ...*dom.Node) *dom.Node {
		return el(dom.Div, func(st *computed.Computed) {
			st.Display = computed.InlineBlock
			st.Size.Width = w
		}, kids...)
	}
	fit := sized(computed.Length{}, el(dom.Span, nil, text(" HH HHH ")))
	minC := sized(computed.Length{Kind: computed.MinContent}, text("H "), el(dom.Span, padRight(5), text("HH HHH ")))
	lead := sized(computed.Length{Kind: computed.MinContent}, text("HHH"), el(dom.Span, padLeft5, text(" H")))
	tr := lay(el(dom.Div, block, el(dom.Div, block, fit), el(dom.Div, block, minC), el(dom.Div, block, lead)), 200)
	assert.Equal(t, float32(60), tr.Of[fit].Size.X, "shrunk to its words")
	assert.Equal(t, float32(35), tr.Of[minC].Size.X, "HHH and the padding at the span's end")
	assert.Equal(t, float32(35), tr.Of[lead].Size.X, "HHH and the padding at the span's start")
}

func TestSpacesAtASpansEdgesAlign(t *testing.T) {
	aligned := func(a computed.TextAlign, kids ...*dom.Node) *dom.Node {
		return el(dom.P, func(st *computed.Computed) { width(100)(st); st.TextAlign = a }, kids...)
	}
	right := el(dom.Span, nil, text(" HH "))
	centre := el(dom.Span, nil, text(" HH "))
	first := el(dom.Span, nil, text("HH HH "))
	tr := lay(el(dom.Div, block,
		aligned(computed.Right, right),
		aligned(computed.Center, centre),
		aligned(computed.Justify, text("HH "), first, text("HHHHHH")),
	), 200)
	assert.Equal(t, float32(80), tr.Of[right].Rect().X)
	assert.Equal(t, float32(40), tr.Of[centre].Rect().X)
	assert.Equal(t, float32(60), tr.Of[first].Size.X, "the space inside it grows, the one before its end is no gap")
}

// TestKeptSpacesTakeTheirRoomAsInChrome gives each white-space value's size of an
// inline-block that shrinks to content, in a container of no width and in a wide one: the
// sizes of css-text/white-space/white-space-intrinsic-size-021.
func TestKeptSpacesTakeTheirRoomAsInChrome(t *testing.T) {
	for _, c := range []struct {
		content      string
		ws           computed.WhiteSpace
		narrow, wide geom.Vec2
	}{
		{" ", computed.PreWrap, geom.V2(0, 10), geom.V2(10, 10)},
		{"  ", computed.PreWrap, geom.V2(0, 10), geom.V2(20, 10)},
		{"H", computed.PreWrap, geom.V2(10, 10), geom.V2(10, 10)},
		{" H", computed.PreWrap, geom.V2(10, 20), geom.V2(20, 10)},
		{"  H", computed.PreWrap, geom.V2(10, 20), geom.V2(30, 10)},
		{"H ", computed.PreWrap, geom.V2(10, 10), geom.V2(20, 10)},
		{"H  ", computed.PreWrap, geom.V2(10, 10), geom.V2(30, 10)},
		{"H \nH", computed.PreWrap, geom.V2(10, 20), geom.V2(20, 20)},
		{" ", computed.Pre, geom.V2(10, 10), geom.V2(10, 10)},
		{" H", computed.Pre, geom.V2(20, 10), geom.V2(20, 10)},
		{" ", computed.PreLine, geom.V2(0, 0), geom.V2(0, 0)},
		{" H", computed.PreLine, geom.V2(10, 10), geom.V2(10, 10)},
	} {
		for avail, want := range map[float32]geom.Vec2{0: c.narrow, 800: c.wide} {
			shrunk := el(dom.Div, func(st *computed.Computed) {
				st.Display = computed.InlineBlock
				st.WhiteSpace = c.ws
			}, text(c.content))
			tr := lay(el(dom.Div, width(avail), shrunk), 800)
			assert.Equal(t, want, tr.Of[shrunk].Size, "%q, white-space %d in %gpx", c.content, c.ws, avail)
		}
	}
}

func TestAKeptSpaceThatDoesNotWrapWidensBesideTextThatDoes(t *testing.T) {
	wraps := el(dom.Span, whiteSpace(computed.PreLine), text("\n"))
	shrunk := el(dom.Div, func(st *computed.Computed) {
		st.Display = computed.InlineBlock
		st.WhiteSpace = computed.Pre
	}, text("H "), wraps, text("H"))
	tr := lay(el(dom.Div, width(0), shrunk), 800)
	assert.Equal(t, geom.V2(20, 20), tr.Of[shrunk].Size)
}

// The first is a line of css-text/white-space/white-space-intrinsic-size-021, its break in
// a pseudo-element of its own.
func TestASpaceThatCollapsesAtTheEndOfALineAddsNoWidth(t *testing.T) {
	breaks := func() *dom.Node { return el(dom.Span, whiteSpace(computed.PreLine), text("\n")) }
	empty := func() *dom.Node { return el(dom.Span, whiteSpace(computed.Normal)) }
	kept := el(dom.Span, whiteSpace(computed.Pre), text(" "))
	padded := el(dom.Span, padLeft5)
	for _, c := range []struct {
		name    string
		content []*dom.Node
		want    float32
	}{
		{"before a break in an element", []*dom.Node{text("H "), breaks(), text("H")}, 10},
		{"before an empty element, last", []*dom.Node{breaks(), text("H "), empty()}, 10},
		{"before an element with text", []*dom.Node{breaks(), text("H "), el(dom.Span, nil, text("H"))}, 30},
		{"before a kept space, an edge after it", []*dom.Node{breaks(), text("H "), kept, padded}, 35},
	} {
		shrunk := el(dom.Div, func(st *computed.Computed) {
			st.Display = computed.InlineBlock
			st.WhiteSpace = computed.NoWrapSpace
		}, c.content...)
		tr := lay(el(dom.Div, width(0), shrunk), 800)
		assert.InDelta(t, c.want, tr.Of[shrunk].Size.X, 1e-3, c.name)
	}
}
