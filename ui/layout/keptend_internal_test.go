package layout

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/internal/box"
)

// The spaces pre-wrap keeps at the end of a paragraph's last line, or before a newline,
// take the room they fit in, and only hang past it. Right to left, they show on the left of the
// Latin letters, apart from them.
func TestKeptSpacesThatFitCountWhereALineIsAligned(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name  string
		text  string
		align computed.TextAlign
		dir   computed.Direction
		want  []float32
	}{
		{"right", "HH  ", computed.Right, computed.LTR, []float32{60}},
		{"center", "HH  ", computed.Center, computed.LTR, []float32{30}},
		{"left", "HH  ", computed.Left, computed.LTR, []float32{0}},
		{"right to left, left", "HH  ", computed.Left, computed.RTL, []float32{0, 20}},
		{"right to left, center", "HH  ", computed.Center, computed.RTL, []float32{30, 50}},
		{"right to left, right", "HH  ", computed.Right, computed.RTL, []float32{60, 80}},
		{"before a newline", "HH \nH", computed.Right, computed.LTR, []float32{70, 90}},
		{"some past the edge", "HHHHHHHH    ", computed.Right, computed.LTR, []float32{0}},
		{"a line that breaks by itself", "HHHHHH  HHHHHH", computed.Right, computed.LTR, []float32{40, 40}},
	} {
		content := text(c.text)
		p := el(dom.P, func(st *computed.Computed) {
			width(100)(st)
			st.WhiteSpace = computed.PreWrap
			st.TextAlign = c.align
			st.Dir = c.dir
		}, content)

		tr := lay(el(dom.Div, block, p), 300)

		assert.Equal(t, c.want, lineStarts(tr, content), c.name)
	}
}

// endsOfLines is the text of each of n's fragments and how wide it is, in letters of 10.
func endsOfLines(tr *box.Tree, n *dom.Node) map[string]int {
	out := map[string]int{}
	for _, f := range tr.Of[n].Lines {
		out[f.Text] = int(f.Rect.W / 10)
	}

	return out
}

func TestTheKeptSpacesEndingALineAreOfItsText(t *testing.T) {
	t.Parallel()

	for s, want := range map[string]map[string]int{
		" H ":          {" H ": 3},
		"HHHHH ":       {"HHHHH ": 6},
		"HHH  HHH":     {"HHH  ": 5, "HHH": 3},
		"HHHHH  HH":    {"HHHHH  ": 7, "HH": 2},
		"HH  \nH":      {"HH  ": 4, "H": 1},
		"HHHHH   \nHH": {"HHHHH   ": 8, "HH": 2},
	} {
		content := text(s)
		p := el(dom.P, func(st *computed.Computed) {
			width(50)(st)
			st.WhiteSpace = computed.PreWrap
		}, content)

		tr := lay(el(dom.Div, block, p), 300)

		assert.Equal(t, want, endsOfLines(tr, content), "%q", s)
		assert.InDelta(t, 50, tr.Of[p].Size.X, 0.01)
	}
}

func TestTheBoxOfAnElementReachesOverTheKeptSpacesItsLineEndsWith(t *testing.T) {
	t.Parallel()

	span := el(dom.Span, func(st *computed.Computed) { st.WhiteSpace = computed.PreWrap }, text("HHHH  HH"))
	p := el(dom.P, func(st *computed.Computed) {
		width(50)(st)
		st.WhiteSpace = computed.PreWrap
	}, span)

	tr := lay(el(dom.Div, block, p), 300)

	parts := tr.Of[span].Fragments
	assert.Len(t, parts, 2)
	assert.InDelta(t, 60, parts[0].W, 0.01, "the letters and both spaces")
	assert.InDelta(t, 20, parts[1].W, 0.01)
}

func TestASignBeforeTheKeptSpacesEndingAJustifiedLineTakesNoRoomAfterIt(t *testing.T) {
	t.Parallel()

	// roomAfter is the room the first of four signs, 40 wide in a line of 100, takes after it.
	roomAfter := func(s string) float32 {
		signs := text(s)
		p := el(dom.P, func(st *computed.Computed) {
			width(100)(st)
			st.WhiteSpace = computed.PreWrap
			st.TextAlign, st.AlignLast = computed.Justify, computed.LastLine{Word: "justify"}
		}, signs)
		tr := lay(el(dom.Div, block, p), 300)

		return tr.Of[signs].Lines[0].Spacing[0].Space
	}

	assert.InDelta(t, 60.0/3, roomAfter("漢字漢字"), 0.1)
	assert.InDelta(t, 50.0/3, roomAfter("漢字漢字 "), 0.1, "the space has its room, and the last sign none")
	assert.InDelta(t, 50.0/3, roomAfter("漢字漢字 \n漢"), 0.1, "before a newline too")
}
