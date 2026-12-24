package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/computed"
)

// alignValue is the whole value of an alignment declaration, checked.
func alignValue(t *testing.T, declaration string) []Component {
	t.Helper()
	decls, warns := ParseInline(declaration, Browser())
	require.Empty(t, warns, declaration)
	require.Len(t, decls, 1, declaration)

	return items(sourceOf(&decls[0]).value)
}

func TestEveryAlignmentLonghandIsReadThenResolvedAndStored(t *testing.T) {
	t.Parallel()
	alignItems := func(c *computed.Computed) *computed.Align { return &c.OwnFlex().AlignItems }
	d := describedAlign(alignItems)

	_, ok := readSelfAlign(nil)
	assert.False(t, ok, "a value of no component reads as nothing")

	s, ok := readSelfAlign(alignValue(t, "align-items: safe self-start"))
	assert.True(t, ok)
	assert.Equal(t, computed.AlignStart|computed.AlignSafe|computed.AlignOwnSide, s,
		"read with nothing of the element")

	x := &ctx{c: computed.Blank()}
	assert.Equal(t, s, d.resolve(x, s), "an alignment is its own computed value")

	p := met(describedAlign(alignItems).engine(), reads(readSelfAlign).prop())
	p.readAndPlace(x, alignValue(t, "align-items: last baseline"))
	assert.Equal(t, computed.AlignLastBaseline, x.c.OwnFlex().AlignItems, "the table's entry is the described one")
	assert.False(t, p.anim.moves(), "it flips")
	assert.NotNil(t, p.read, "a declaration reads it once, at parse")
}

// What the table's entry reads at parse and places on the element is what its
// set gives, for every alignment longhand and the forms its grammar takes.
func TestAnAlignmentPlacedIsTheAlignmentSet(t *testing.T) {
	t.Parallel()
	forms := map[string][]string{
		"align-content":   {"normal", "space-between", "unsafe center", "baseline", "flex-end", "stretch"},
		"justify-content": {"left", "safe right", "space-evenly", "start", "flex-start", "unsafe end"},
		"align-items":     {"self-start", "unsafe self-end", "first baseline", "last baseline", "stretch", "normal"},
		"align-self":      {"auto", "anchor-center", "safe anchor-center", "self-end", "center"},
		"justify-items":   {"legacy", "legacy right", "center legacy", "left", "safe right", "normal"},
		"justify-self":    {"left", "unsafe right", "self-start", "anchor-center", "auto"},
	}
	for name, values := range forms {
		p := bothHalves[name]
		for _, value := range values {
			v := alignValue(t, name+": "+value)
			set := &ctx{c: computed.Blank()}
			p.readAndPlace(set, v)

			s, ok := p.read(v)
			require.True(t, ok, "%s: %s", name, value)
			placed := &ctx{c: computed.Blank()}
			p.place(placed, s)

			assert.Equal(t, *set.c.OwnFlex(), *placed.c.OwnFlex(), "%s: %s", name, value)
		}
	}
}
