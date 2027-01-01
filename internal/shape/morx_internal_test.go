package shape

import (
	"encoding/binary"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The glyphs of the table made here, and their classes in its machine.
const (
	glyphF, glyphI, glyphFI, glyphOne, glyphOld = 10, 11, 20, 30, 40

	classF, classI, classes = 4, 5, 6
)

func shorts(values ...int) data {
	var out []byte
	for _, v := range values {
		out = binary.BigEndian.AppendUint16(out, uint16(v))
	}

	return out
}

func longs(values ...int) data {
	var out []byte
	for _, v := range values {
		out = binary.BigEndian.AppendUint32(out, uint32(v))
	}

	return out
}

func joined(parts ...data) data {
	var out data
	for _, p := range parts {
		out = append(out, p...)
	}

	return out
}

// ligatureTable joins glyphF and glyphI into glyphFI.
func ligatureTable() data {
	const header = 28
	class := shorts(trimmedArray, glyphF, 2, classF, classI)
	// the states: the start of the text, of a line, and after an f
	states := shorts(
		0, 0, 0, 0, 1, 0,
		0, 0, 0, 0, 1, 0,
		0, 0, 0, 0, 1, 2,
	)
	entries := shorts(
		0, 0, 0,
		2, setComponent, 0,
		0, setComponent|performAction, 0,
	)
	// the i counts 0 and the f 1, and the ligature list has the glyph at 1
	actions := longs((0-glyphI)&actionOffset, lastAction|(1-glyphF)&actionOffset)
	parts := shorts(0, 1)
	ids := shorts(0, glyphFI)

	at := header
	offsets := []int{classes}
	for _, t := range []data{class, states, entries, actions, parts} {
		offsets = append(offsets, at)
		at += len(t)
	}
	offsets = append(offsets, at)

	return joined(longs(offsets...), class, states, entries, actions, parts, ids)
}

// madeMorx is a morx and its feat: a chain with the ligature on by itself, and an old-style figure one asks for.
func madeMorx(kinds ...int) (data, data) {
	const ligatures, figures = 1, 2
	swaps := shorts(singleGlyphs, 4, 1, 0, 0, 0, glyphOne, glyphOld)
	subtable := func(kind, flag int, body data) data {
		return joined(longs(12+len(body), morxAllLines|kind, flag), body)
	}
	subtables := joined(
		subtable(morxLigature, ligatures, ligatureTable()),
		subtable(morxSwap, figures, swaps),
	)
	count := 2
	for _, kind := range kinds {
		subtables = append(subtables, subtable(kind, ligatures, shorts(0, 0))...)
		count++
	}
	features := joined(
		shorts(1, 3), longs(0, ^ligatures),
		shorts(21, 0), longs(figures, -1),
	)
	chain := joined(longs(ligatures, 16+len(features)+len(subtables), 2, count), features, subtables)
	feat := joined(
		longs(0x10000), shorts(2, 0), longs(0),
		shorts(1, 1), longs(0), shorts(0, 0),
		shorts(21, 2), longs(0), shorts(0x8000, 0),
	)

	return joined(shorts(2, 0), longs(1), chain), feat
}

// contextTable has an f before an i swapped for glyphOne, and that i for glyphOld.
func contextTable() data {
	const header = 20
	class := shorts(trimmedArray, glyphF, 2, classF, classI)
	// the states: the start of the text, of a line, and after an f
	states := shorts(
		0, 0, 0, 0, 1, 0,
		0, 0, 0, 0, 1, 0,
		0, 0, 0, 0, 1, 2,
	)
	entries := shorts(
		0, 0, noIndex, noIndex,
		2, setMark, noIndex, noIndex,
		0, 0, 0, 1,
	)
	first, second := shorts(trimmedArray, glyphF, 1, glyphOne), shorts(trimmedArray, glyphI, 1, glyphOld)
	lookups := joined(longs(8, 8+len(first)), first, second)

	at := header
	offsets := []int{classes}
	for _, t := range []data{class, states, entries} {
		offsets = append(offsets, at)
		at += len(t)
	}
	offsets = append(offsets, at)

	return joined(longs(offsets...), class, states, entries, lookups)
}

// insertionTable puts glyphOne before an f that an i follows, and glyphOld and glyphOne after the i.
func insertionTable() data {
	const header = 20
	class := shorts(trimmedArray, glyphF, 2, classF, classI)
	// the states: the start of the text, of a line, and after an f
	states := shorts(
		0, 0, 0, 0, 1, 0,
		0, 0, 0, 0, 1, 0,
		0, 0, 0, 0, 1, 2,
	)
	entries := shorts(
		0, 0, noIndex, noIndex,
		2, setMark, noIndex, noIndex,
		0, 2<<hereShift|markedBefore|1, 1, 0,
	)
	glyphs := shorts(glyphOne, glyphOld, glyphOne)

	at := header
	offsets := []int{classes}
	for _, t := range []data{class, states, entries} {
		offsets = append(offsets, at)
		at += len(t)
	}
	offsets = append(offsets, at)

	return joined(longs(offsets...), class, states, entries, glyphs)
}

// reorderTable moves an f behind the i that follows it.
func reorderTable() data {
	const header, endsWithFirst = 16, 1
	class := shorts(trimmedArray, glyphF, 2, classF, classI)
	// the states: the start of the text, of a line, and after an f
	states := shorts(
		0, 0, 0, 0, 1, 0,
		0, 0, 0, 0, 1, 0,
		0, 0, 0, 0, 1, 2,
	)
	entries := shorts(
		0, 0,
		2, markFirst,
		0, markLast|endsWithFirst,
	)
	from := header + len(class)

	return joined(longs(classes, header, from, from+len(states)), class, states, entries)
}

// morxOf is a morx of one subtable, on by itself.
func morxOf(kind int, body data) data {
	subtable := joined(longs(12+len(body), morxAllLines|kind, 1), body)
	chain := joined(longs(1, 16+len(subtable), 0, 1), subtable)

	return joined(shorts(2, 0), longs(1), chain)
}

func TestAContextualSubtableSwapsTheMarkedGlyphAndTheOneItIsAt(t *testing.T) {
	got, taken := shapedByMorx(t, morxOf(morxContext, contextTable()), nil, "")

	assert.True(t, taken)
	assert.Equal(t, []uint16{glyphOne, glyphOld, glyphOne, glyphF, glyphOne, glyphOld}, got, "f i 1 f f i")
}

func TestAnInsertionSubtablePutsGlyphsBesideTheMarkedOneAndTheOneItIsAt(t *testing.T) {
	got, taken := shapedByMorx(t, morxOf(morxInsert, insertionTable()), nil, "")

	put := []uint16{glyphOne, glyphF, glyphI, glyphOld, glyphOne}
	assert.True(t, taken)
	assert.Equal(t, slices.Concat(put, []uint16{glyphOne, glyphF}, put), got, "f i 1 f f i")
}

func TestARearrangementSubtableMovesTheEndsOfAStretch(t *testing.T) {
	got, taken := shapedByMorx(t, morxOf(morxReorder, reorderTable()), nil, "")

	assert.True(t, taken)
	assert.Equal(t, []uint16{glyphI, glyphF, glyphOne, glyphF, glyphI, glyphF}, got, "f i 1 f f i")
}

// TestEachVerbMovesTheEndsAsItSays has A and B first, C and D last, and x between.
func TestEachVerbMovesTheEndsAsItSays(t *testing.T) {
	for verb, want := range []string{
		"ABxCD", "BxCDA", "DABxC", "DBxCA", "xCDAB", "xCDBA", "CDABx", "DCABx", "CDBxA", "DCBxA", "DxCAB", "DxCBA",
		"CDxAB", "CDxBA", "DCxAB", "DCxBA",
	} {
		var stretch []Glyph
		for _, r := range "ABxCD" {
			stretch = append(stretch, Glyph{Char: r})
		}

		moves[verb].apply(stretch)

		got := ""
		for _, g := range stretch {
			got += string(g.Char)
		}
		assert.Equal(t, want, got, "verb %d", verb)
	}
}

func TestASpaceStandsApartFromAWordWhereTheMachineTakesItForTheEnd(t *testing.T) {
	const space = 3
	table, feat := madeMorx()
	for name, c := range map[string]struct {
		table data
		ties  bool
	}{
		"both are nothing to it": {table: table},
		"it is in the middle of something at a space": {
			table: morxOf(morxContext, waitingTable()),
			ties:  true,
		},
		"it swaps the space itself, and at the end the last glyph": {
			table: morxOf(morxContext, swappingHereTable()),
			ties:  true,
		},
	} {
		m := readMorx(c.table, feat, 100)
		subtables, whole := m.plan(nil)
		require.True(t, whole)

		for _, s := range subtables {
			s.read(m.glyphs)
			assert.Equal(t, c.ties, s.ties(space), name)
		}
	}
}

// swappingHereTable is contextTable that swaps the glyph it is at after an f, whatever that is.
func swappingHereTable() data {
	const header, after, swaps = 20, 2, 2
	table := append(data(nil), contextTable()...)
	classTable := len(shorts(trimmedArray, glyphF, 2, classF, classI))
	for class := range classes {
		table[header+classTable+2*(after*classes+class)+1] = swaps
	}

	return table
}

// waitingTable is contextTable that stays after an f through what has no class.
func waitingTable() data {
	const header, after, outside = 20, 2, 1
	table := append(data(nil), contextTable()...)
	classTable := len(shorts(trimmedArray, glyphF, 2, classF, classI))
	table[header+classTable+2*(after*classes+outside)+1] = 1

	return table
}

func shapedByMorx(t *testing.T, table, feat data, features string) ([]uint16, bool) {
	t.Helper()
	f := &Font{plans: map[planKey]*Plan{}, morx: readMorx(table, feat, 100)}
	require.NotNil(t, f.morx)

	p := &Plan{font: f}
	p.morx, p.apple = f.takesMorx(ParseFeatures(features))
	for _, s := range p.morx {
		s.read(f.morx.glyphs)
		p.first.union(s.starts)
	}
	b := &buffer{f: f, plan: p, limit: 64}
	for i, id := range []uint16{glyphF, glyphI, glyphOne, glyphF, glyphF, glyphI} {
		b.glyphs = append(b.glyphs, Glyph{ID: id, Cluster: int32(i)})
	}
	b.substituteApple()
	b.dropDeleted()

	var ids []uint16
	for _, g := range b.glyphs {
		ids = append(ids, g.ID)
	}

	return ids, p.apple
}

func TestMorxJoinsAndSwapsGlyphsByItsFeatures(t *testing.T) {
	table, feat := madeMorx()
	for features, want := range map[string][]uint16{
		"":           {glyphFI, glyphOne, glyphF, glyphFI},
		"-liga":      {glyphF, glyphI, glyphOne, glyphF, glyphF, glyphI},
		"onum":       {glyphFI, glyphOld, glyphF, glyphFI},
		"onum,-liga": {glyphF, glyphI, glyphOld, glyphF, glyphF, glyphI},
		"smcp":       {glyphFI, glyphOne, glyphF, glyphFI},
	} {
		got, taken := shapedByMorx(t, table, feat, features)

		assert.True(t, taken)
		assert.Equal(t, want, got, features)
	}
}

func TestAMorxThatTurnsOnAKindNotReadIsLeftOut(t *testing.T) {
	const unknown = 3
	table, feat := madeMorx(unknown)

	_, taken := shapedByMorx(t, table, feat, "")
	_, without := shapedByMorx(t, table, feat, "-liga")

	assert.False(t, taken, "the one of no kind is on")
	assert.True(t, without, "it is turned off")
}

func TestAMorxPlanStartsWhereItsSubtablesDo(t *testing.T) {
	table, feat := madeMorx()
	m := readMorx(table, feat, 100)
	subtables, whole := m.plan(ParseFeatures("onum"))
	require.True(t, whole)

	var starts glyphSet
	for _, s := range subtables {
		s.read(m.glyphs)
		starts.union(s.starts)
	}

	assert.True(t, starts.has(glyphF), "a ligature begins with it")
	assert.True(t, starts.has(glyphOne), "it is swapped")
	assert.False(t, starts.has(glyphI), "it ends a ligature alone")
}

// TestADamagedMorxNeitherPanicsNorHangs shapes by tables cut short and with bytes changed.
func TestADamagedMorxNeitherPanicsNorHangs(t *testing.T) {
	made, feat := madeMorx()
	for name, whole := range map[string]data{
		"ligatures": made,
		"context":   morxOf(morxContext, contextTable()),
		"insertion": morxOf(morxInsert, insertionTable()),
		"order":     morxOf(morxReorder, reorderTable()),
	} {
		t.Run(name, func(t *testing.T) { shapeDamaged(t, whole, feat) })
	}
}

func shapeDamaged(t *testing.T, whole, feat data) {
	t.Helper()
	r := rand.New(rand.NewPCG(1876, 1))
	read := 0
	for range 20_000 {
		table := append(data(nil), whole...)
		for range 1 + r.IntN(4) {
			table[r.IntN(len(table))] = byte(r.IntN(256))
		}
		if r.IntN(3) == 0 {
			table = table[:r.IntN(len(table))]
		}
		if readMorx(table, feat, 100) == nil {
			continue
		}
		read++
		ids, _ := shapedByMorx(t, table, feat, "onum")
		require.LessOrEqual(t, len(ids), 64, "the most a run may have here")
	}
	assert.Greater(t, read, 5_000, "most are read")
}

// TestALookupAsksEachGlyphOnce counts the glyphs of a table whose 4,000 segments all hold
// every glyph of the font.
func TestALookupAsksEachGlyphOnce(t *testing.T) {
	const segments, glyphs = 4000, 60_000
	table := shorts(segmentValue, 6, segments, 0, 0, 0)
	for range segments {
		table = append(table, shorts(glyphs-1, 0, classF)...)
	}

	asked := 0
	appleLookup(table).each(glyphs, func(_, class uint16) {
		asked++
		assert.EqualValues(t, classF, class)
	})

	assert.Equal(t, glyphs, asked)
}

func TestAMorxOfTooManySubtablesIsNotRead(t *testing.T) {
	kinds := make([]int, maxSubtables)
	table, feat := madeMorx(kinds...)

	assert.Nil(t, readMorx(table, feat, 100))
}
