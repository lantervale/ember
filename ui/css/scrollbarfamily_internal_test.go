package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/computed"
)

func TestTheScrollbarLonghandsAreReadThenResolvedAndStored(t *testing.T) {
	t.Parallel()
	width := describedScrollbarWidth()
	_, ok := one(readScrollbarWidth)(nil)
	assert.False(t, ok, "a value of no component reads as nothing")
	_, ok = readScrollbarWidth(word("wide"))
	assert.False(t, ok, "a word that is no width reads as nothing")
	thin, ok := readScrollbarWidth(word("thin"))
	assert.True(t, ok)
	assert.Equal(t, computedScrollbarWidth{thin: true}, thin, "read with nothing of the element")

	_, ok = readScrollbarGutter(nil)
	assert.False(t, ok)
	both, ok := readScrollbarGutter([]Component{word("stable"), word("both-edges")})
	assert.True(t, ok)
	assert.Equal(t, computedGutter{stable: true, bothEdges: true}, both)

	x := &ctx{c: computed.Blank()}
	assert.Equal(t, thin, width.resolve(x, thin), "the flags are their own computed value")
	p := bothHalves["scrollbar-width"]
	p.readAndPlace(x, []Component{word("none")})
	assert.True(t, x.c.ScrollbarNone, "the table's entry is the described one")
	assert.False(t, x.c.ScrollbarThin)
	assert.NotNil(t, p.read, "a declaration reads it once, at parse")
	child := computed.Blank()
	p.inherit(child, x.c)
	assert.True(t, child.ScrollbarNone, "inherited whole")
}

// wholeValue is the whole value of a declaration, checked.
func wholeValue(t *testing.T, declaration string) []Component {
	t.Helper()
	decls, warns := ParseInline(declaration, Browser())
	require.Empty(t, warns, declaration)
	require.Len(t, decls, 1, declaration)

	return items(sourceOf(&decls[0]).value)
}

// What the table's entries read at parse and place on the element is what
// their set gives, for every form the two grammars take.
func TestAScrollbarFlagPlacedIsTheFlagSet(t *testing.T) {
	t.Parallel()
	forms := map[string][]string{
		"scrollbar-width":  {"auto", "thin", "none"},
		"scrollbar-gutter": {"auto", "stable", "stable both-edges", "both-edges stable"},
	}
	flags := func(c *computed.Computed) [4]bool {
		return [4]bool{c.ScrollbarNone, c.ScrollbarThin, c.GutterStable, c.GutterBothEdges}
	}
	for name, values := range forms {
		p := bothHalves[name]
		assert.Equal(t, discrete, p.anim.kind, name)
		for _, value := range values {
			v := wholeValue(t, name+": "+value)
			set := &ctx{c: computed.Blank()}
			p.readAndPlace(set, v)

			s, ok := p.read(v)
			require.True(t, ok, "%s: %s", name, value)
			placed := &ctx{c: computed.Blank()}
			p.place(placed, s)

			assert.Equal(t, flags(set.c), flags(placed.c), "%s: %s", name, value)
		}
	}
}
