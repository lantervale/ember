package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/computed"
)

// snapValue is the whole value of a declaration, checked.
func snapValue(t *testing.T, declaration string) []Component {
	t.Helper()
	decls, warns := ParseInline(declaration, Browser())
	require.Empty(t, warns, declaration)
	require.Len(t, decls, 1, declaration)

	return items(sourceOf(&decls[0]).value)
}

func TestTheScrollSnapLonghandsAreReadThenResolvedAndStored(t *testing.T) {
	t.Parallel()
	typ := describedSnapType()
	_, ok := readSnapType(nil)
	assert.False(t, ok, "a value of no component reads as nothing")
	both, ok := readSnapType(snapValue(t, "scroll-snap-type: both mandatory"))
	assert.True(t, ok)
	assert.Equal(t, computedSnapType{axes: computed.SnapX | computed.SnapY, mandatory: true}, both,
		"read with nothing of the element")
	none, _ := readSnapType(snapValue(t, "scroll-snap-type: none"))
	assert.Equal(t, computedSnapType{}, none, "none snaps on no axis")

	_, ok = readSnapAlign(nil)
	assert.False(t, ok)
	two, _ := readSnapAlign(snapValue(t, "scroll-snap-align: start center"))
	assert.Equal(t, computedSnapAlign{y: computed.SnapStart, x: computed.SnapCenter}, two, "block then inline")
	one, _ := readSnapAlign(snapValue(t, "scroll-snap-align: end"))
	assert.Equal(t, computedSnapAlign{y: computed.SnapEnd, x: computed.SnapEnd}, one, "one word is both")

	x := &ctx{c: computed.Blank()}
	assert.Equal(t, both, typ.resolve(x, both), "the value is its own computed value")
	p := bothHalves[propSnapType]
	p.readAndPlace(x, snapValue(t, "scroll-snap-type: y proximity"))
	assert.Equal(t, computed.SnapY, x.c.Snap.Type, "the table's entry is the described one")
	assert.False(t, x.c.Snap.Mandatory)
	assert.NotNil(t, p.read, "a declaration reads it once, at parse")
	child := computed.Blank()
	p.inherit(child, x.c)
	assert.Equal(t, computed.SnapY, child.Snap.Type, "inherited whole")
}

// What the table's entries read at parse and place on the element is what
// their set gives, for every form the two grammars take.
func TestAScrollSnapValuePlacedIsTheValueSet(t *testing.T) {
	t.Parallel()
	forms := map[string][]string{
		propSnapType:  {"none", "x", "y", "block", "inline", "both", "x mandatory", "both proximity"},
		propSnapAlign: {"none", "start", "end center", "center start", "none end"},
	}
	kept := func(c *computed.Computed) computed.Snap {
		return computed.Snap{Type: c.Snap.Type, Mandatory: c.Snap.Mandatory, AlignX: c.Snap.AlignX, AlignY: c.Snap.AlignY}
	}
	for name, values := range forms {
		p := bothHalves[name]
		assert.Equal(t, discrete, p.anim.kind, name)
		for _, value := range values {
			v := snapValue(t, name+": "+value)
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
