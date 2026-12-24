package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/internal/computed"
)

// A longhand's language reads a value with nothing of the element and writes
// it back; the engine's half resolves and stores it; the table's entry holds
// both, met once.
func TestALonghandsLanguageReadsAndWritesWhatTheEngineResolves(t *testing.T) {
	t.Parallel()
	words := map[string]computed.BoxSizing{"border-box": computed.BorderBox, "content-box": computed.ContentBox}
	l := keywords(words)
	sizing := func(c *computed.Computed) *computed.BoxSizing { return &c.BoxSizing }
	d := describedKeyword(sizing)

	value, ok := l.read([]Component{word("Border-Box")})
	require.True(t, ok)
	assert.Equal(t, computed.BorderBox, value)
	assert.Equal(t, "border-box", l.write(value), "written as its word")

	p := d.lateProp(l)
	x := &ctx{c: computed.Blank()}
	p.place(x, value)
	assert.Equal(t, computed.BorderBox, x.c.BoxSizing, "placed through the engine's half")
	assert.Equal(t, "border-box", p.write(value), "the table writes through the language's")
	require.NotNil(t, p.late)
	require.NotNil(t, p.settle)
}

// The table's write is held to its read: a text that does not read back as
// the value it was written from is no text, and so is a value of another
// type.
func TestATableEntryWritesOnlyWhatReadsBackAsItself(t *testing.T) {
	t.Parallel()
	read := func(v []Component) (int, bool) {
		if len(v) == 0 || v[0].Kind != Number {
			return 0, false
		}

		return int(v[0].Num), true
	}
	halved := func(n int) string { return decimal(float32(n) / 2) }
	honest := reads(read).writtenAs(func(n int) string { return decimal(float32(n)) })

	assert.Equal(t, "4", honest.writeAny()(4), "a text that reads back as the value")
	assert.Equal(t, "", reads(read).writtenAs(halved).writeAny()(4), "a text that reads back as another value")
	assert.Equal(t, "", honest.writeAny()("4"), "a value of another type")
	assert.Equal(t, "", reads(read).writtenAs(func(int) string { return "" }).writeAny()(4), "a value with no text")
}

// A value read then placed is what the table set from the tokens, so the
// shape before the split and the typed path compute alike.
func TestSettingFromTokensIsReadingThenPlacing(t *testing.T) {
	t.Parallel()
	read := func(v []Component) (int, bool) { return len(v), len(v) > 1 }
	e := described[int, int]{
		resolve: func(_ *ctx, n int) int { return n * 10 },
		store:   func(c *computed.Computed) *int { return &c.ZIndex },
		how:     flips[int](),
	}
	p := e.prop(reads(read))

	set := &ctx{c: computed.Blank()}
	p.readAndPlace(set, []Component{{}, {}, {}})

	placed := &ctx{c: computed.Blank()}
	value, _ := p.read([]Component{{}, {}, {}})
	p.place(placed, value)

	assert.Equal(t, 30, set.c.ZIndex)
	assert.Equal(t, set.c.ZIndex, placed.c.ZIndex)
	assert.PanicsWithValue(t, "css: a string placed on a longhand reading int", func() { p.place(placed, "3") })
}
