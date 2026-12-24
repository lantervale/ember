package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/values"
)

func TestAGapRuleListIsReadThenResolvedValueByValue(t *testing.T) {
	const widths = "thin, repeat(2, 4px, 1em), repeat(auto, 2px), 3px"
	s, ok := readRuleList(items(componentsOf(widths)), readWidth)
	require.True(t, ok)
	assert.Equal(t, values.Width{Named: true, Pixels: 1}, s.First, "the first value, by firstRuleValue")
	require.Len(t, s.Entries, 4)
	assert.True(t, s.Entries[2].Auto)

	listed := resolvedOn(t, cascade.Element{}, "font-size: 10px; column-rule-width: "+widths)
	want := computed.RuleList[float32]{
		Leading:  []float32{1, 4, 10, 4, 10},
		Auto:     []float32{2},
		Trailing: []float32{3},
	}
	assert.Equal(t, want, listed.ColumnRuleWidths, "a repeat() of a number written out, the em on the element")

	s, ok = readRuleList(items(componentsOf("repeat(calc(1 + 1), 5px)")), readWidth)
	require.True(t, ok)
	assert.Equal(t, values.Width{Length: lengthOf(t, "5px")}, s.First, "the first value inside a repeat()")
	counted := resolvedOn(t, cascade.Element{}, "column-rule-width: repeat(calc(1 + 1), 5px)")
	assert.Equal(t, computed.RuleList[float32]{Leading: []float32{5, 5}}, counted.ColumnRuleWidths,
		"a count worked out")

	_, ok = readRuleList(items(componentsOf(`thin, "wide"`)), readWidth)
	assert.False(t, ok, "a value that does not read")

	coloured := resolvedOn(t, cascade.Element{}, "color: #abc; column-rule-color: currentcolor, red")
	colours := computed.RuleList[color.Color]{Leading: []color.Color{hex("#abc"), hex("#f00")}}
	assert.Equal(t, colours, coloured.ColumnRuleColors)
}

func TestARuleInsetReadsOverlapJoinOrALength(t *testing.T) {
	s, ok := readRuleInset(component(t, "column-rule-inset-cap-start: Overlap-Join"))
	require.True(t, ok)
	assert.Equal(t, values.RuleInset{OverlapJoin: true}, s)

	thirty := computed.Length{Kind: computed.Fixed, Percent: 30, IsPercent: true}
	insets := map[string]computed.RuleInset{
		"Overlap-Join": {OverlapJoin: true},
		"2em":          {Length: computed.Px(20)},
		"30%":          {Length: thirty},
	}
	for inset, want := range insets {
		style := resolvedOn(t, cascade.Element{}, "font-size: 10px; column-rule-inset-cap-start: "+inset)
		assert.Equal(t, want, style.ColumnRuleInsets.CapStart, inset)
	}
}

func TestTheRulesReadOnceAtParse(t *testing.T) {
	texts := []string{"column-rule-width: thin, repeat(2, 4px)", "row-rule-width: repeat(auto, 1px)",
		"column-rule-color: currentcolor, red", "row-rule-color: repeat(calc(1 + 1), blue)",
		"column-rule-inset-cap-start: 1px", "column-rule-inset-cap-end: overlap-join",
		"column-rule-inset-junction-start: 2em", "column-rule-inset-junction-end: 5%",
		"row-rule-inset-cap-start: -1px", "row-rule-inset-cap-end: 0", "row-rule-inset-junction-start: overlap-join",
		"row-rule-inset-junction-end: calc(1px + 1px)"}
	for _, text := range texts {
		d := declaration(t, text)
		value, read := d.Specified()
		assert.True(t, read, text)
		assert.NotNil(t, value, text)
	}
}

// Placing what the rules read computes as reading on the element did: the
// lists value by value, the first value beside each, the currentcolor mark
// of the first colour, the insets on the element.
func TestPlacingTheRulesComputesAsReadingDoes(t *testing.T) {
	t.Parallel()

	decls := `font-size: 20px; color: #abc; column-rule-width: thin, repeat(2, 0.5em);
column-rule-color: currentcolor, red; row-rule-width: repeat(auto, 2px), 3px; row-rule-color: repeat(calc(1 + 1), blue);
column-rule-inset-cap-start: 1em; column-rule-inset-cap-end: overlap-join; column-rule-inset-junction-start: 5%;
column-rule-inset-junction-end: calc(1px + 1px); row-rule-inset-cap-start: -2px; row-rule-inset-cap-end: 0;
row-rule-inset-junction-start: overlap-join; row-rule-inset-junction-end: 3px`
	placed := resolvedOn(t, cascade.Element{}, decls)

	fresh := sheet(t, "p { "+decls+" }")
	for i := range fresh.Rules[0].Declarations() {
		decl := &fresh.Rules[0].Declarations()[i]
		*decl = readOnTheElement(decl)
	}
	p := el(dom.P, "p")
	root := page(p)
	tr := cascade.NewTransitions()
	tr.SetMedia(Media{Width: 400, Height: 300})
	tr.Compute(root, []*Sheet{fresh})
	read := styleOf(p)

	assert.Equal(t, computed.RuleList[float32]{Leading: []float32{1, 10, 10}}, placed.ColumnRuleWidths)
	assert.InDelta(t, 1, placed.ColumnRuleWidth, 1e-6)
	assert.Equal(t, computed.RuleList[color.Color]{Leading: []color.Color{hex("#abc"), hex("#f00")}},
		placed.ColumnRuleColors)
	assert.Equal(t, hex("#abc"), placed.ColumnRuleColor)
	assert.NotZero(t, placed.CurrentColor&computed.ColumnRuleCurrent, "the first colour is currentcolor")
	assert.Equal(t, computed.RuleList[float32]{Auto: []float32{2}, Trailing: []float32{3}}, placed.RowRuleWidths)
	assert.InDelta(t, 2, placed.RowRuleWidth, 1e-6)
	assert.Equal(t, computed.RuleList[color.Color]{Leading: []color.Color{hex("#00f"), hex("#00f")}},
		placed.RowRuleColors)
	assert.Zero(t, placed.CurrentColor&computed.RowRuleCurrent)
	assert.Equal(t, computed.RuleInsets{CapStart: computed.RuleInset{Length: computed.Px(20)},
		CapEnd:        computed.RuleInset{OverlapJoin: true},
		JunctionStart: computed.RuleInset{Length: computed.Length{Kind: computed.Fixed, Percent: 5, IsPercent: true}},
		JunctionEnd:   computed.RuleInset{Length: computed.Px(2)}}, placed.ColumnRuleInsets)
	assert.Equal(t, computed.RuleInsets{CapStart: computed.RuleInset{Length: computed.Px(-2)},
		CapEnd: computed.RuleInset{Length: computed.Px(0)}, JunctionStart: computed.RuleInset{OverlapJoin: true},
		JunctionEnd: computed.RuleInset{Length: computed.Px(3)}}, placed.RowRuleInsets)

	assert.Equal(t, read.ColumnRuleWidths, placed.ColumnRuleWidths)
	assert.Equal(t, read.ColumnRuleWidth, placed.ColumnRuleWidth)
	assert.Equal(t, read.ColumnRuleColors, placed.ColumnRuleColors)
	assert.Equal(t, read.ColumnRuleColor, placed.ColumnRuleColor)
	assert.Equal(t, read.RowRuleWidths, placed.RowRuleWidths)
	assert.Equal(t, read.RowRuleWidth, placed.RowRuleWidth)
	assert.Equal(t, read.RowRuleColors, placed.RowRuleColors)
	assert.Equal(t, read.RowRuleColor, placed.RowRuleColor)
	assert.Equal(t, read.CurrentColor, placed.CurrentColor)
	assert.Equal(t, read.ColumnRuleInsets, placed.ColumnRuleInsets)
	assert.Equal(t, read.RowRuleInsets, placed.RowRuleInsets)
}

// A rule colour list inherited by the keyword brings the first colour's
// currentcolor mark along, so the child draws its own colour.
func TestARuleColourListInheritedKeepsItsCurrentColorMark(t *testing.T) {
	t.Parallel()

	src := "#o { color: #f00; column-rule-color: currentcolor, blue }\n#i { color: #00f; column-rule-color: inherit }"
	inner := el(dom.P, "p")
	inner.SetAttr("id", "i")
	outer := el(dom.Div, "div")
	outer.SetAttr("id", "o")
	outer.Append(inner)
	root := page(outer)
	tr := cascade.NewTransitions()
	tr.SetMedia(Media{Width: 400, Height: 300})
	tr.Compute(root, []*Sheet{sheet(t, src)})

	style := styleOf(inner)
	assert.Equal(t, hex("#00f"), style.ColumnRuleColor, "the child's own colour")
	assert.NotZero(t, style.CurrentColor&computed.ColumnRuleCurrent)
	assert.Equal(t, computed.RuleList[color.Color]{Leading: []color.Color{hex("#f00"), hex("#00f")}},
		style.ColumnRuleColors, "the list as the parent computed it")
}

func TestARuleStyleIsTheFirstOfItsList(t *testing.T) {
	t.Parallel()
	longhand := languageProps["column-rule-style"]
	for value, want := range map[string]computed.BorderStyle{
		"dashed, solid":         computed.BorderDashed,
		"repeat(2, dotted)":     computed.BorderDotted,
		"repeat(auto, dashed)":  computed.BorderDashed,
		"repeat(2, solid none)": computed.BorderSolid,
	} {
		specified, read := longhand.read(items(componentsOf(value)))

		assert.True(t, read, value)
		assert.Equal(t, want, specified, value)
	}

	_, read := longhand.read(nil)

	assert.False(t, read, "a value of none")
}
