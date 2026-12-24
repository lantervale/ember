package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/computed"
)

// A keyword that stands still is described as every keyword is, read once at
// parse, and does not move: direction, writing-mode and unicode-bidi.
func TestAStillKeywordIsDescribedAndStandsStill(t *testing.T) {
	t.Parallel()
	dir := func(c *computed.Computed) *computed.Direction { return &c.Dir }
	p := met(describedKeyword(dir).engine().still(), keywords(directions).prop())
	assert.Equal(t, still, p.anim.kind)
	assert.NotNil(t, p.read, "a declaration reads it once, at parse")

	x := &ctx{c: computed.Blank()}
	p.readAndPlace(x, []Component{word("rtl")})
	assert.Equal(t, computed.RTL, x.c.Dir, "the table's entry is the described one")
	child := computed.Blank()
	p.inherit(child, x.c)
	assert.Equal(t, computed.RTL, child.Dir)

	for name, table := range map[string]int{"direction": len(directions), "writing-mode": len(writingModes),
		"unicode-bidi": len(unicodeBidis)} {
		entry := bothHalves[name]
		assert.Equal(t, still, entry.anim.kind, name)
		assert.Positive(t, table, name)
	}
}

// What the table's entry reads at parse and places on the element is what
// its set gives, for every word of the three.
func TestAStillKeywordPlacedIsTheKeywordSet(t *testing.T) {
	t.Parallel()
	words := map[string][]string{}
	for w := range directions {
		words["direction"] = append(words["direction"], w)
	}
	for w := range writingModes {
		words["writing-mode"] = append(words["writing-mode"], w)
	}
	for w := range unicodeBidis {
		words["unicode-bidi"] = append(words["unicode-bidi"], w)
	}
	kept := func(c *computed.Computed) [3]uint8 { return [3]uint8{uint8(c.Dir), uint8(c.Mode), uint8(c.Bidi)} }
	for name, values := range words {
		p := bothHalves[name]
		for _, value := range values {
			v := []Component{word(value)}
			set := &ctx{c: computed.Blank()}
			p.readAndPlace(set, v)

			s, ok := p.read(v)
			require.True(t, ok, "%s: %s", name, value)
			placed := &ctx{c: computed.Blank()}
			p.place(placed, s)

			assert.Equal(t, kept(set.c), kept(placed.c), "%s: %s", name, value)
		}
	}
}
