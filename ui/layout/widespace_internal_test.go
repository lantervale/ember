package layout

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

// The numbers are Chrome 158's, asked on ember#1657, at half its size: a character is 10
// wide, "_" stands for the ideographic space.

// wideText is a text whose "_" are ideographic spaces.
func wideText(s string) *dom.Node { return text(strings.ReplaceAll(s, "_", ideographicSpace)) }

// wideLines are the lines of a block w wide holding content, under edits, spaces at their
// ends left out.
func wideLines(w float32, content string, edits ...func(*computed.Computed)) []string {
	p := el(dom.P, func(st *computed.Computed) {
		width(w)(st)
		for _, edit := range edits {
			edit(st)
		}
	}, wideText(content))
	tr := lay(el(dom.Div, block, p), 300)

	var out []string
	for _, l := range lines(tr.Of[p]) {
		out = append(out, strings.ReplaceAll(l, ideographicSpace, "_"))
	}

	return out
}

func under(ws computed.WhiteSpace) func(*computed.Computed) {
	return func(st *computed.Computed) { st.WhiteSpace = ws }
}

func TestAnIdeographicSpaceHangsAtALinesEnd(t *testing.T) {
	t.Parallel()

	for _, ws := range []computed.WhiteSpace{computed.Normal, computed.PreLine, computed.PreWrap} {
		for _, c := range []struct {
			w       float32
			content string
			want    []string
		}{
			{25, "XX_XX", []string{"XX", "XX"}},
			{20, "XX_XX", []string{"XX", "XX"}},
			{20, "XX___XX", []string{"XX", "XX"}},
			{20, "XX_ _XX", []string{"XX", "XX"}},
			{30, "XX_XX", []string{"XX", "XX"}},
			{50, "XX_XX", []string{"XX_XX"}},
		} {
			got := wideLines(c.w, c.content, under(ws))
			for i := range got {
				got[i] = strings.TrimRight(got[i], "_ ")
			}
			assert.Equal(t, c.want, got, "%v, %q in %v", ws, c.content, c.w)
		}
	}
}

func TestAnIdeographicSpaceAfterACollapsibleOneWrapsAsAWord(t *testing.T) {
	t.Parallel()

	assert.Equal(t, []string{"XX", "_", "XX"}, wideLines(20, "XX _XX"))
	assert.Equal(t, []string{"XX", "XX"}, trimmedLines(wideLines(20, "XX _XX", under(computed.PreWrap))))
}

func trimmedLines(all []string) []string {
	out := make([]string, len(all))
	for i, l := range all {
		out[i] = strings.TrimRight(l, "_ ")
	}

	return out
}

func TestAnIdeographicSpaceIsHeldUnderBreakSpaces(t *testing.T) {
	t.Parallel()
	anywhere := func(st *computed.Computed) { st.BreakWord = true }

	for _, c := range []struct {
		w       float32
		content string
		more    func(*computed.Computed)
		want    []string
	}{
		{20, "XX_XX", block, []string{"XX_", "XX"}},
		{20, "XX___XX", block, []string{"XX_", "__", "XX"}},
		{20, "XX_ _XX", block, []string{"XX_", " _", "XX"}},
		{20, "XX _XX", block, []string{"XX ", "_", "XX"}},
		{20, "___XX", block, []string{"__", "_", "XX"}},
		{20, "XX_XX", anywhere, []string{"XX", "_", "XX"}},
		{20, "XXX_X", anywhere, []string{"XX", "X_", "X"}},
		{20, "XX___X", anywhere, []string{"XX", "__", "_X"}},
		{30, "X_X_", anywhere, []string{"X_", "X_"}},
	} {
		assert.Equal(t, c.want, wideLines(c.w, c.content, under(computed.BreakSpaces), c.more), "%q in %v", c.content, c.w)
	}
}

func TestAnIdeographicSpaceInTheContentSizes(t *testing.T) {
	t.Parallel()
	sizes := func(ws computed.WhiteSpace, content string) [2]float32 {
		var out [2]float32
		for i, kind := range []computed.LengthKind{computed.MinContent, computed.MaxContent} {
			p := el(dom.P, func(st *computed.Computed) {
				st.Display, st.WhiteSpace = computed.Block, ws
				st.Size.Width = computed.Length{Kind: kind}
			}, wideText(content))
			tr := lay(el(dom.Div, block, p), 300)
			out[i] = tr.Of[p].Size.X
		}

		return out
	}

	for content, want := range map[string]map[computed.WhiteSpace][2]float32{
		"X_":   {computed.Normal: {20, 20}, computed.PreWrap: {20, 20}, computed.BreakSpaces: {20, 20}, computed.NoWrapSpace: {20, 20}},
		"_X":   {computed.Normal: {10, 20}, computed.PreWrap: {10, 20}, computed.BreakSpaces: {10, 20}, computed.NoWrapSpace: {20, 20}},
		"X_X":  {computed.Normal: {20, 30}, computed.PreWrap: {20, 30}, computed.BreakSpaces: {20, 30}, computed.NoWrapSpace: {30, 30}},
		"X__X": {computed.Normal: {30, 40}, computed.PreWrap: {30, 40}, computed.BreakSpaces: {20, 40}, computed.NoWrapSpace: {40, 40}},
		"X_ ":  {computed.Normal: {20, 20}, computed.PreWrap: {20, 30}, computed.BreakSpaces: {20, 30}, computed.NoWrapSpace: {20, 20}},
		"X _X": {computed.Normal: {10, 40}, computed.PreWrap: {10, 40}, computed.BreakSpaces: {20, 40}, computed.NoWrapSpace: {40, 40}},
		"_":    {computed.Normal: {10, 10}, computed.PreWrap: {10, 10}, computed.BreakSpaces: {10, 10}, computed.NoWrapSpace: {10, 10}},
	} {
		for ws, size := range want {
			assert.Equal(t, size, sizes(ws, content), "%q under %v", content, ws)
		}
	}
}

func TestAnIdeographicSpaceAtTheEndLeavesTheLineAligned(t *testing.T) {
	t.Parallel()

	for _, ws := range []computed.WhiteSpace{computed.Normal, computed.PreLine, computed.NoWrapSpace} {
		content := wideText("XX_")
		p := el(dom.P, func(st *computed.Computed) {
			width(50)(st)
			st.WhiteSpace, st.TextAlign = ws, computed.Right
		}, content)

		tr := lay(el(dom.Div, block, p), 300)

		assert.Equal(t, []float32{30}, lineStarts(tr, content), "%v", ws)
	}
}

func TestJustifyWidensAnIdeographicSpace(t *testing.T) {
	t.Parallel()
	mark := el(dom.Span, func(*computed.Computed) {}, text("X"))
	p := el(dom.P, func(st *computed.Computed) {
		width(45)(st)
		st.TextAlign = computed.Justify
	}, wideText("X_"), mark, text(" X XX"))

	tr := lay(el(dom.Div, block, p), 300)

	assert.InDelta(t, 35, tr.Of[mark].Pos.X, 0.01)
}

func TestNoLineBreaksBetweenAnIdeographicSpaceAndAClosingBracket(t *testing.T) {
	t.Parallel()

	assert.Equal(t, []string{"XX", "Y_」"}, wideLines(30, "XX Y_」"))
}

func TestKeptSpacesBeforeAHangingIdeographicSpaceHangWithIt(t *testing.T) {
	t.Parallel()
	kept := el(dom.Span, under(computed.PreWrap), text("X  "))
	p := el(dom.P, func(st *computed.Computed) {
		width(50)(st)
		st.TextAlign = computed.Right
	}, kept, wideText("_"), el(dom.Br, func(*computed.Computed) {}), text("X"))

	tr := lay(el(dom.Div, block, p), 300)

	assert.InDelta(t, 40, tr.Of[kept].Pos.X, 0.01)
}
