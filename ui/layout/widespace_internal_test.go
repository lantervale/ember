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
	sizes := func(ws computed.WhiteSpace, content string) size {
		var out [2]float32
		for i, kind := range []computed.LengthKind{computed.MinContent, computed.MaxContent} {
			p := el(dom.P, func(st *computed.Computed) {
				st.Display, st.WhiteSpace = computed.Block, ws
				st.Size.Width = computed.Length{Kind: kind}
			}, wideText(content))
			tr := lay(el(dom.Div, block, p), 300)
			out[i] = tr.Of[p].Size.X
		}

		return size{out[0], out[1]}
	}

	for content, want := range map[string]struct{ normal, preWrap, breakSpaces, noWrap size }{
		"X_":   {normal: size{20, 20}, preWrap: size{20, 20}, breakSpaces: size{20, 20}, noWrap: size{20, 20}},
		"_X":   {normal: size{10, 20}, preWrap: size{10, 20}, breakSpaces: size{10, 20}, noWrap: size{20, 20}},
		"X_X":  {normal: size{20, 30}, preWrap: size{20, 30}, breakSpaces: size{20, 30}, noWrap: size{30, 30}},
		"X__X": {normal: size{30, 40}, preWrap: size{30, 40}, breakSpaces: size{20, 40}, noWrap: size{40, 40}},
		"X_ ":  {normal: size{20, 20}, preWrap: size{20, 30}, breakSpaces: size{20, 30}, noWrap: size{20, 20}},
		"X _X": {normal: size{10, 40}, preWrap: size{10, 40}, breakSpaces: size{20, 40}, noWrap: size{40, 40}},
		"_":    {normal: size{10, 10}, preWrap: size{10, 10}, breakSpaces: size{10, 10}, noWrap: size{10, 10}},
	} {
		assert.Equal(t, want.normal, sizes(computed.Normal, content), "%q, normal", content)
		assert.Equal(t, want.preWrap, sizes(computed.PreWrap, content), "%q, pre-wrap", content)
		assert.Equal(t, want.breakSpaces, sizes(computed.BreakSpaces, content), "%q, break-spaces", content)
		assert.Equal(t, want.noWrap, sizes(computed.NoWrapSpace, content), "%q, nowrap", content)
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

// Chrome 158 counts the space, and so fails trailing-ideographic-space-001 and 026.
func TestAnIdeographicSpaceBeforeALineBreakCountsInTheMaxContentWidth(t *testing.T) {
	t.Parallel()
	p := el(dom.P, func(st *computed.Computed) {
		st.Display = computed.Block
		st.Size.Width = computed.Length{Kind: computed.MaxContent}
	}, wideText("X X_"), el(dom.Br, func(*computed.Computed) {}), text("XX"))

	tr := lay(el(dom.Div, block, p), 300)

	assert.InDelta(t, 40, tr.Of[p].Size.X, 0.01)
}

func TestAnIdeographicSpaceBeforeAnotherElementReadsWhatFollows(t *testing.T) {
	t.Parallel()

	span := func(s string) *dom.Node { return el(dom.Span, nil, wideText(s)) }
	before := wideText
	for _, c := range []struct {
		name    string
		content []*dom.Node
		want    []string
	}{
		{"a bracket", []*dom.Node{before("ああ_"), span("」い")}, []string{"あ", "あ_」", "い"}},
		{"a bracket past an empty element", []*dom.Node{before("ああ_"), span(""), span("」い")}, []string{"あ", "あ_」", "い"}},
		{"a bracket past another space", []*dom.Node{before("あ_"), span("_」い")}, []string{"あ__」", "い"}},
		{"a letter", []*dom.Node{before("ああ_"), span("いい")}, []string{"ああ", "いい"}},
	} {
		p := el(dom.P, width(35), c.content...)
		tr := lay(el(dom.Div, block, p), 300)

		var got []string
		for _, row := range rows(tr.Of[p]) {
			got = append(got, strings.TrimRight(strings.ReplaceAll(row, ideographicSpace, "_"), "_"))
		}
		assert.Equal(t, c.want, got, c.name)
	}
}
