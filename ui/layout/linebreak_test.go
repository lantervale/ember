package layout //nolint:testpackage // tests the layout tree and its unexported helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

func strictly(s computed.Strictness) func(*computed.Computed) {
	return func(st *computed.Computed) {
		width(50)(st)
		st.Strictness = s
	}
}

// strictLines are the lines of content in a paragraph five characters wide
// broken by s.
func strictLines(s computed.Strictness, content string) []string {
	p := el(dom.P, strictly(s), text(content))
	tr := Layout(el(dom.Div, block, p), geom.V2(200, 600), ahemFonts{})
	return lines(tr.Of[p])
}

func TestStrictKeepsSmallKanaOffALinesStart(t *testing.T) {
	for _, s := range []computed.Strictness{computed.StrictnessNormal, computed.StrictnessNormalCJK,
		computed.StrictnessLoose,
		computed.StrictnessLooseCJK} {
		assert.Equal(t, []string{"字字字字字", "ぁ字"}, strictLines(s, "字字字字字ぁ字"), "strictness %d", s)
		assert.Equal(t, []string{"字字字字字", "ー字"}, strictLines(s, "字字字字字ー字"), "strictness %d", s)
	}
	assert.Equal(t, []string{"字字字字", "字ぁ字"}, strictLines(computed.StrictnessStrict, "字字字字字ぁ字"))
	assert.Equal(t, []string{"字字字字", "「ぁ字"}, strictLines(computed.StrictnessNormal, "字字字字「ぁ字"),
		"an opening bracket keeps the kana after it")
}

func TestLooseBreaksBeforeIterationMarksAndBetweenInseparables(t *testing.T) {
	assert.Equal(t, []string{"字字字字", "字々字"}, strictLines(computed.StrictnessNormal, "字字字字字々字"))
	assert.Equal(t, []string{"字字字字字", "々字"}, strictLines(computed.StrictnessLoose, "字字字字字々字"))
	assert.Equal(t, []string{"字字字", "字……字"}, strictLines(computed.StrictnessNormal, "字字字字……字"))
	assert.Equal(t, []string{"字字字字…", "…字"}, strictLines(computed.StrictnessLoose, "字字字字……字"))
}

func TestTheCJKRulesBreakBeforeHyphensPunctuationAndPostfixes(t *testing.T) {
	assert.Equal(t, []string{"字字字字", "字〜字"}, strictLines(computed.StrictnessNormal, "字字字字字〜字"))
	assert.Equal(t, []string{"字字字字字", "〜字"}, strictLines(computed.StrictnessNormalCJK, "字字字字字〜字"))
	assert.Equal(t, []string{"字字字字", "字‐字"}, strictLines(computed.StrictnessLoose, "字字字字字‐字"))
	for text, want := range map[string][]string{
		"字字字字字‐字": {"字字字字字", "‐字"},
		"字字字字字！字": {"字字字字字", "！字"},
		"字字字字1％":  {"字字字字1", "％"},
		"字字字字字°":  {"字字字字字", "°"},
		"字字字字1°":  {"字字字字", "1°"},
		"字字字字A＄":  {"字字字字A", "＄"},
		"字字字字＄1":  {"字字字字＄", "1"},
		"字字字字‐A字": {"字字字字", "‐A字"},
		"字字字字字℉":  {"字字字字字", "℉"},
		"字字字字字‵":  {"字字字字字", "‵"},
		"字字字字字﹪":  {"字字字字字", "﹪"},
		"字字字字字･字": {"字字字字字", "･字"},
	} {
		assert.Equal(t, want, strictLines(computed.StrictnessLooseCJK, text), text)
	}
}

func TestTheTextBeforeAnElementBreaksBeforeItsFirstCharacter(t *testing.T) {
	loose := func(st *computed.Computed) { st.Strictness = computed.StrictnessLoose }
	strict := el(dom.P, strictly(computed.StrictnessStrict), text("字字字字字"), el(dom.Span, loose, text("ぁ字")))
	relaxed := el(dom.P, strictly(computed.StrictnessLoose), text("字字字字字"),
		el(dom.Span, func(st *computed.Computed) { st.Strictness = computed.StrictnessStrict }, text("ぁ字")))
	tr := Layout(el(dom.Div, block, strict, relaxed), geom.V2(200, 600), ahemFonts{})
	assert.Equal(t, []string{"字字字字", "字"}, lines(tr.Of[strict]), "the kana stays with the ideograph before it")
	assert.Equal(t, []string{"字字字字字"}, lines(tr.Of[relaxed]), "the kana starts the next line")
}

func TestBreakAllLeavesWhatTheStrictnessKeepsOffALinesStart(t *testing.T) {
	all := func(s computed.Strictness) func(*computed.Computed) {
		return func(st *computed.Computed) {
			strictly(s)(st)
			st.WordBreak = computed.BreakAll
		}
	}
	strict := el(dom.P, all(computed.StrictnessStrict), text("字字字字字ぁ字"))
	normal := el(dom.P, all(computed.StrictnessNormal), text("字字字字字ぁ字"))
	mark := el(dom.P, all(computed.StrictnessNormal), text("字字字字字々字"))
	tr := Layout(el(dom.Div, block, strict, normal, mark), geom.V2(200, 600), ahemFonts{})
	assert.Equal(t, []string{"字字字字", "字ぁ字"}, lines(tr.Of[strict]))
	assert.Equal(t, []string{"字字字字字", "ぁ字"}, lines(tr.Of[normal]))
	assert.Equal(t, []string{"字字字字", "字々字"}, lines(tr.Of[mark]))
}

func TestAnywhereBreaksWhereItsTextEnds(t *testing.T) {
	anywhere := func(st *computed.Computed) { st.LineBreak = computed.LineBreakAnywhere }
	p := el(dom.P, width(50), el(dom.Span, anywhere, text("HHH")), text("HHHH"))
	tr := Layout(el(dom.Div, block, p), geom.V2(200, 600), ahemFonts{})
	assert.Equal(t, float32(20), tr.Of[p].Size.Y, "the text after the span starts a second line")
}

// asciiLines are the lines of content in a paragraph five characters
// wide.
func asciiLines(content string) []string {
	p := el(dom.P, width(50), text(content))
	tr := Layout(el(dom.Div, block, p), geom.V2(200, 600), ahemFonts{})
	return lines(tr.Of[p])
}

func TestASCIIPairsBreakByChromesTable(t *testing.T) {
	for content, want := range map[string][]string{
		"ab!cdefg":    {"ab!cdefg"},
		"ab}cdefg":    {"ab}cdefg"},
		"ab|c1234":    {"ab|c1234"},
		"$$$$$$$$":    {"$$$$$$$$"},
		"%%%%%%%%":    {"%%%%%%%%"},
		"abc,(def)":   {"abc,", "(def)"},
		"abcd-12":     {"abcd-", "12"},
		"1234-56":     {"1234-", "56"},
		"!!!!-12":     {"!!!!-12"},
		"what?nowhy":  {"what?", "nowhy"},
		"a/b/c/d/e/f": {"a/b/c/d/e/f"},
		"ab!éfgh":     {"ab!", "éfgh"},
	} {
		assert.Equal(t, want, asciiLines(content), content)
	}
}

func TestBreakAllTakesChromesASCIITable(t *testing.T) {
	p := el(dom.P, breaking(computed.BreakAll, computed.LineBreakAuto, width(10)), text("ab(cd)"))
	tr := Layout(el(dom.Div, block, p), geom.V2(200, 600), ahemFonts{})
	assert.Equal(t, []string{"a", "b", "(c", "d)"}, lines(tr.Of[p]), "no break after ( nor before )")
}

func TestASCIITableBreaksAcrossElements(t *testing.T) {
	p := el(dom.P, width(50), text("ab!"), el(dom.Span, nil, text("cdefg")))
	tr := Layout(el(dom.Div, block, p), geom.V2(200, 600), ahemFonts{})
	assert.Equal(t, float32(10), tr.Of[p].Size.Y, "no break after ! before the span's letter")
}

// rowsOf are the lines of content in a paragraph five characters wide of the style
// set gives, the fragments of a line in the order they are drawn.
func rowsOf(set func(*computed.Computed), content string) []string {
	p := el(dom.P, func(st *computed.Computed) {
		width(50)(st)
		set(st)
	}, text(content))
	tr := Layout(el(dom.Div, block, p), geom.V2(200, 600), ahemFonts{})

	var rows []string
	last := float32(-1)
	for _, c := range tr.Of[p].Children {
		for _, f := range c.Lines {
			if f.Baseline != last {
				rows = append(rows, "")
				last = f.Baseline
			}
			rows[len(rows)-1] += f.Text
		}
	}

	return rows
}

func TestALineBreaksWhereTheDirectionOfAWordChanges(t *testing.T) {
	plain := func(*computed.Computed) {}
	anywhere := func(st *computed.Computed) { st.BreakWord = true }
	all := func(st *computed.Computed) { st.WordBreak = computed.BreakAll }

	for _, c := range []struct {
		name, content string
		set           func(*computed.Computed)
		want          []string
	}{
		{"after a Hebrew hyphen between Latin letters", "aaa\u05bebbb", plain, []string{"aaa\u05be", "bbb"}},
		{"after a Kharoshthi dot", "aaa\U00010a50bbb", plain, []string{"aaa\U00010a50", "bbb"}},
		{"after a hyphen between Hebrew and Latin", "\u05d0\u05d1\u05d2-abc", plain, []string{"\u05d0\u05d1\u05d2-", "abc"}},
		{"before an ideograph after Hebrew", "\u05d0\u05d1\u05d2\u05d3字字字", plain,
			[]string{"\u05d0\u05d1\u05d2\u05d3字", "字字"}},
		{"not between letters", "\u05d0\u05d1\u05d2abc", plain, []string{"\u05d0\u05d1\u05d2abc"}},
		{"between letters where a word breaks", "\u05d0\u05d1\u05d2\u05d3\u05d4abc", anywhere,
			[]string{"\u05d0\u05d1\u05d2\u05d3\u05d4", "abc"}},
		{"between letters under break-all", "a \u05d0\u05d1\u05d2abc", all, []string{"a \u05d0\u05d1\u05d2", "abc"}},
	} {
		assert.Equal(t, c.want, rowsOf(c.set, c.content), c.name)
	}
}
