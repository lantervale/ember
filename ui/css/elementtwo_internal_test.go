package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/values"
)

func TestTheWholeNumbersAndWordsOfTheElementAreReadThenResolved(t *testing.T) {
	w, ok := readWhole(component(t, "order: 3"))
	require.True(t, ok)
	assert.Equal(t, values.Whole{Plain: true, Num: 3}, w, "a number as written")

	order := resolvedOn(t, cascade.Element{}, "order: calc(2.5 * 1)")
	assert.Equal(t, 3, order.OwnFlex().Order, "math rounded, halves up")
	assert.Equal(t, 1, resolvedOn(t, cascade.Element{}, "orphans: calc(-4)").Orphans, "at least one")
	assert.Equal(t, 0, resolvedOn(t, cascade.Element{}, "column-count: auto").ColumnCount, "auto is 0 columns")

	grid := resolvedOn(t, cascade.Element{}, "grid-column: span main 2 / auto").OwnGrid()
	assert.Equal(t, computed.GridLine{Name: "main", Span: 2}, grid.Column[0])
	assert.Equal(t, computed.GridLine{}, grid.Column[1])

	raised := resolvedOn(t, cascade.Element{}, "font-size: 10px; baseline-shift: 1em")
	assert.InDelta(t, 10, raised.Baseline.Shift.Length.Px, 1e-6)
	sub := resolvedOn(t, cascade.Element{}, "baseline-shift: Sub")
	assert.Equal(t, computed.BaselineShift{Word: "sub"}, sub.Baseline.Shift)

	adjusted := resolvedOn(t, cascade.Element{}, "font-size-adjust: cap-height 0.5")
	assert.Equal(t, computed.FontSizeAdjust{Set: true, Metric: computed.CapHeight, Value: 0.5}, adjusted.SizeAdjust)
	assert.Equal(t, computed.FontSizeAdjust{}, resolvedOn(t, cascade.Element{}, "font-size-adjust: none").SizeAdjust)

	across := resolvedOn(t, cascade.Element{}, "text-emphasis-style: open")
	assert.Equal(t, "open circle", across.EmphasisStyle, "circle in horizontal text")
	down := resolvedOn(t, cascade.Element{}, "text-emphasis-style: open; writing-mode: vertical-rl")
	assert.Equal(t, "open sesame", down.EmphasisStyle, "sesame in vertical text")

	rtl := resolvedOn(t, cascade.Element{}, "float: Inline-Start; clear: inline-end; direction: rtl")
	assert.Equal(t, computed.FloatRight, rtl.Float, "inline-start in rtl is the right")
	assert.Equal(t, computed.ClearLeft, rtl.Clear)
}

func TestTheSecondBatchOfTheElementReadsOnceAtParse(t *testing.T) {
	texts := []string{"order: 2", "orphans: 3", "column-count: 4", "hyphenate-limit-lines: no-limit",
		"grid-row-end: span 2", "opacity: 0.5", "outline-width: thick", "baseline-shift: 2px",
		"font-size-adjust: from-font", "text-emphasis-style: filled dot", "float: left", "clear: both"}
	for _, text := range texts {
		d := declaration(t, text)
		value, read := d.Specified()
		assert.True(t, read, text)
		assert.NotNil(t, value, text)
	}
}

// Placing what the second batch read computes as reading on the element
// did: math rounded, the direction and the writing mode read at resolve.
func TestPlacingTheSecondBatchOfTheElementComputesAsReadingDoes(t *testing.T) {
	t.Parallel()

	decls := `direction: rtl; font-size: 20px; order: calc(1 + 1); orphans: 2; column-count: calc(0.4 * 2);
hyphenate-limit-lines: 3; grid-column-start: span 2; grid-row-end: side 3; opacity: 2; outline-width: medium;
baseline-shift: 1em; font-size-adjust: 0.6; text-emphasis-style: open; float: inline-start; clear: inline-end`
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

	assert.Equal(t, 2, placed.OwnFlex().Order)
	assert.Equal(t, 2, placed.Orphans)
	assert.Equal(t, 1, placed.ColumnCount, "0.8 rounds to 1")
	assert.Equal(t, computed.HyphenLines{N: 3}, placed.Hyphenation.Lines)
	assert.Equal(t, computed.GridLine{Span: 2}, placed.OwnGrid().Column[0])
	assert.Equal(t, computed.GridLine{Name: "side", Line: 3}, placed.OwnGrid().Row[1])
	assert.InDelta(t, 1, placed.Opacity, 1e-6, "clamped")
	assert.InDelta(t, 3, placed.OutlineWidth, 1e-6)
	assert.InDelta(t, 20, placed.Baseline.Shift.Length.Px, 1e-6)
	assert.InDelta(t, 0.6, placed.SizeAdjust.Value, 1e-6)
	assert.Equal(t, "open circle", placed.EmphasisStyle)
	assert.Equal(t, computed.FloatRight, placed.Float, "inline-start in rtl")
	assert.Equal(t, computed.ClearLeft, placed.Clear, "inline-end in rtl")

	assert.Equal(t, read.OwnFlex().Order, placed.OwnFlex().Order)
	assert.Equal(t, read.Orphans, placed.Orphans)
	assert.Equal(t, read.ColumnCount, placed.ColumnCount)
	assert.Equal(t, read.Hyphenation, placed.Hyphenation)
	assert.Equal(t, read.OwnGrid().Column, placed.OwnGrid().Column)
	assert.Equal(t, read.OwnGrid().Row, placed.OwnGrid().Row)
	assert.Equal(t, read.Opacity, placed.Opacity)
	assert.Equal(t, read.OutlineWidth, placed.OutlineWidth)
	assert.Equal(t, read.Baseline, placed.Baseline)
	assert.Equal(t, read.SizeAdjust, placed.SizeAdjust)
	assert.Equal(t, read.EmphasisStyle, placed.EmphasisStyle)
	assert.Equal(t, read.Float, placed.Float)
	assert.Equal(t, read.Clear, placed.Clear)
}
