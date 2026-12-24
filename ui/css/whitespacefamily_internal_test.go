package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/computed"
)

// Each half of WhiteSpace is read as its own value and stored beside the
// other half as it stands.
func TestTheHalvesOfWhiteSpaceAreReadThenResolvedAndStored(t *testing.T) {
	t.Parallel()
	_, ok := one(readCollapse)(nil)
	assert.False(t, ok, "a value of no component reads as nothing")
	_, ok = readCollapse(word("fold"))
	assert.False(t, ok, "a word that is no collapse reads as nothing")
	preserve, ok := readCollapse(word("preserve"))
	assert.True(t, ok)
	assert.Equal(t, computed.Preserve, preserve, "read with nothing of the element")
	nowrap, ok := readWrapMode(word("nowrap"))
	assert.True(t, ok)
	assert.False(t, nowrap)

	x := &ctx{c: computed.Blank()}
	x.c.WhiteSpace = computed.WhiteSpaceOf(computed.CollapseSpaces, false)
	p := bothHalves[propCollapse]
	p.readAndPlace(x, []Component{word("preserve")})
	assert.Equal(t, computed.Preserve, x.c.WhiteSpace.Collapse(), "the table's entry is the described one")
	assert.False(t, x.c.WhiteSpace.Wraps(), "the other half stands")
	bothHalves[propTextWrapMode].readAndPlace(x, []Component{word("wrap")})
	assert.True(t, x.c.WhiteSpace.Wraps())
	assert.Equal(t, computed.Preserve, x.c.WhiteSpace.Collapse(), "the other half stands")
	assert.NotNil(t, p.read, "a declaration reads it once, at parse")

	child := computed.Blank()
	child.WhiteSpace = computed.WhiteSpaceOf(computed.CollapseSpaces, false)
	p.inherit(child, x.c)
	assert.Equal(t, computed.Preserve, child.WhiteSpace.Collapse(), "collapse inherited")
	assert.False(t, child.WhiteSpace.Wraps(), "its own wrapping kept")
}

// What the table's entries read at parse and place on the element is what
// their set gives, for every word of the two.
func TestAHalfOfWhiteSpacePlacedIsTheHalfSet(t *testing.T) {
	t.Parallel()
	words := map[string][]string{}
	for w := range collapses {
		words[propCollapse] = append(words[propCollapse], w)
	}
	for w := range wrapModes {
		words[propTextWrapMode] = append(words[propTextWrapMode], w)
	}
	for name, values := range words {
		p := bothHalves[name]
		assert.Equal(t, discrete, p.anim.kind, name)
		for _, value := range values {
			v := []Component{word(value)}
			set := &ctx{c: computed.Blank()}
			set.c.WhiteSpace = computed.WhiteSpaceOf(computed.PreserveBreaks, true)
			p.readAndPlace(set, v)

			s, ok := p.read(v)
			require.True(t, ok, "%s: %s", name, value)
			placed := &ctx{c: computed.Blank()}
			placed.c.WhiteSpace = computed.WhiteSpaceOf(computed.PreserveBreaks, true)
			p.place(placed, s)

			assert.Equal(t, set.c.WhiteSpace, placed.c.WhiteSpace, "%s: %s", name, value)
		}
	}
}
