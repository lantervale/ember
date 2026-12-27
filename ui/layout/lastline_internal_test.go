package layout

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/internal/box"
)

// lastAligned is a block 100 wide of an alignment, its last lines' and a direction, whose
// text keeps its line feeds. A character is 10 wide.
func lastAligned(align computed.TextAlign, last string, dir computed.Direction) func(*computed.Computed) {
	return func(st *computed.Computed) {
		st.Display = computed.Block
		st.Dir = dir
		st.TextAlign = align
		st.AlignLast = computed.LastLine{Word: last}
		st.WhiteSpace = computed.PreLine
		st.Size.Width = computed.Px(100)
	}
}

// lineStarts is where the lines of the text n start.
func lineStarts(tr *box.Tree, n *dom.Node) []float32 {
	b := tr.Of[n]
	var out []float32
	for _, f := range b.Lines {
		out = append(out, b.Pos.X+f.Rect.X)
	}

	return out
}

func TestTheLastLineAndOneBeforeAForcedBreakAlignByTextAlignLast(t *testing.T) {
	t.Parallel()
	// three lines: a wrapped one of 80, one before a line feed of 40, the last of 20
	const lines = "HHHH HHH HHHH\nHH"

	for _, c := range []struct {
		align computed.TextAlign
		last  string
		dir   computed.Direction
		want  []float32
	}{
		{computed.Start, "auto", computed.LTR, []float32{0, 0, 0}},
		{computed.Center, "auto", computed.LTR, []float32{10, 30, 40}},
		{computed.Start, "end", computed.LTR, []float32{0, 60, 80}},
		{computed.Start, "right", computed.LTR, []float32{0, 60, 80}},
		{computed.End, "start", computed.LTR, []float32{20, 0, 0}},
		{computed.Right, "left", computed.LTR, []float32{20, 0, 0}},
		{computed.Start, "center", computed.LTR, []float32{0, 30, 40}},
		{computed.Center, "justify", computed.LTR, []float32{10, 0, 0}},
		{computed.Start, "start", computed.RTL, []float32{20, 60, 80}},
		{computed.Start, "end", computed.RTL, []float32{20, 0, 0}},
		{computed.Start, "left", computed.RTL, []float32{20, 0, 0}},
		{computed.End, "justify", computed.RTL, []float32{0, 60, 80}},
	} {
		content := text(lines)
		tr := lay(el(dom.P, lastAligned(c.align, c.last, c.dir), content), 100)

		assert.Equal(t, c.want, lineStarts(tr, content), "%v, last %s, direction %v", c.align, c.last, c.dir)
	}
}

func TestAJustifiedLastLineSpreadsItsSpaces(t *testing.T) {
	t.Parallel()

	for name, dir := range map[string]computed.Direction{"ltr": computed.LTR, "rtl": computed.RTL} {
		first, second := text("HH "), text("HHH")
		p := el(dom.P, lastAligned(computed.Start, "justify", dir), el(dom.Span, nil, first), el(dom.Span, nil, second))

		tr := lay(p, 100)

		a, b := tr.Of[first].Parent, tr.Of[second].Parent
		assert.InDelta(t, 0, min(a.Pos.X, b.Pos.X), 0.01, name)
		assert.InDelta(t, 100, max(a.Pos.X+a.Size.X, b.Pos.X+b.Size.X), 0.01, name)
	}
}

func TestTextAlignLastRunsDownAVerticalLine(t *testing.T) {
	t.Parallel()
	content := text("HH")
	p := el(dom.P, func(st *computed.Computed) {
		st.Display = computed.Block
		st.Mode = computed.VerticalRL
		st.Orientation = computed.OrientSideways
		st.AlignLast = computed.LastLine{Word: "end"}
		st.Size.Height = computed.Px(100)
	}, content)

	b := lay(p, 100).Of[content]

	assert.InDelta(t, 80, b.Pos.Y+b.Lines[0].Rect.Y, 0.01, "at the bottom, the end of its line")
}

func TestTextJustifyNoneKeepsItsSpacesAsWideAsTheyAre(t *testing.T) {
	t.Parallel()
	justified := func(st *computed.Computed) {
		st.Display = computed.Block
		st.TextAlign = computed.Justify
		st.Size.Width = computed.Px(110)
	}
	none := func(st *computed.Computed) { st.Justify = "none" }

	for name, c := range map[string]struct {
		outer func(*computed.Computed)
		inner func(*computed.Computed)
		want  []float32
	}{
		"nowhere":         {func(*computed.Computed) {}, func(*computed.Computed) {}, []float32{0, 33.3333, 100}},
		"on the block":    {none, none, []float32{0, 20, 50}},
		"on a span alone": {func(*computed.Computed) {}, none, []float32{0, 40, 100}},
	} {
		// the first line is "H H H H", 70 wide of 110
		before, after := text("H "), text(" H HHHHHHHHHHH")
		span := el(dom.Span, c.inner, text("H H"))
		p := el(dom.P, func(st *computed.Computed) {
			justified(st)
			c.outer(st)
		}, before, span, after)

		tr := lay(el(dom.Div, block, p), 300)

		got := []float32{lineStarts(tr, before)[0], tr.Of[span].Pos.X, lineStarts(tr, after)[0]}
		assert.InDeltaSlice(t, c.want, got, 0.01, name)
	}
}
