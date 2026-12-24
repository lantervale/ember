package cascade

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/ui/style"
)

// widthHint has the attribute wide of a cell, read on carrier, give it a width.
func widthHint(carrier rules.HintCarrier, pixels float64) rules.Hint {
	return rules.Hint{
		Elements:   []string{"td"},
		From:       carrier,
		Attributes: []string{"wide"},
		Declares: func([]rules.Attribute) []rules.Declaration {
			return []rules.Declaration{style.Width(style.Px(pixels))}
		},
	}
}

// hintedBy are hints sorted, as those of one sheet.
func hintedBy(name string, hints ...rules.Hint) []*hinting {
	made, _ := Prepare(rules.Hinted(style.Sheet(name), hints...))

	return hintingsOf([]*rules.Sheet{made})
}

func TestTheKeptHintsStartOverPastTheirCap(t *testing.T) {
	hint := widthHint(rules.OwnAttributes, 1)
	var kept keptHints
	keep := func(value string) {
		cell := attrs(el(dom.Td, ""), "wide", value)
		key, written := readOn(cell, &hint)
		require.True(t, written)
		kept.of(key)
	}
	for i := range hintCap {
		keep(strconv.Itoa(i))
	}
	assert.Len(t, kept.declared, hintCap)

	keep("one more")

	assert.Len(t, kept.declared, 1)
}

func TestAKeptHintAllocatesNothing(t *testing.T) {
	own := widthHint(rules.OwnAttributes, 1)
	ofItsTable := widthHint(rules.TableAttributes, 2)
	hintings := hintedBy("kept", own, ofItsTable)
	cell := attrs(el(dom.Td, ""), "wide", "")
	with(attrs(el(dom.Table, ""), "wide", ""), with(el(dom.Tr, ""), cell))
	var kept keptHints
	list := appendHints(nil, cell, hintings, &kept)
	require.Len(t, list, 2, "the cell's own and its table's")

	allocated := testing.AllocsPerRun(100, func() {
		list = appendHints(list[:0], cell, hintings, &kept)
	})

	assert.Zero(t, allocated)
}

func TestTheHintsOfALaterSheetComeAfter(t *testing.T) {
	first, _ := Prepare(rules.Hinted(style.Sheet("first"), widthHint(rules.OwnAttributes, 10)))
	second, _ := Prepare(rules.Hinted(style.Sheet("second"), widthHint(rules.OwnAttributes, 20)))
	hintings := hintingsOf([]*rules.Sheet{first, {}, second})
	cell := attrs(el(dom.Td, ""), "wide", "")

	var kept keptHints
	var got []any
	for _, d := range appendHints(nil, cell, hintings, &kept) {
		width, _ := d.Specified()
		got = append(got, width)
	}

	assert.Len(t, hintings, 2, "a sheet of no hint is left out")
	assert.Equal(t, []any{style.Px(10), style.Px(20)}, got, "one attribute read by two hints, each kept as its own")
}

func TestAnAttributeOfTheTableHintsWhatIsInside(t *testing.T) {
	own := hintedBy("own", widthHint(rules.OwnAttributes, 1))
	ofTheTable := hintedBy("table", widthHint(rules.TableAttributes, 1))

	assert.False(t, hintsBelow(own, "[wide"))
	assert.True(t, hintsBelow(ofTheTable, "[wide"))
	assert.False(t, hintsBelow(ofTheTable, "[border"), "one that no hint reads")
}
