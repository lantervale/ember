package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// component is the first component of a declaration's value.
func component(t *testing.T, declaration string) Component {
	t.Helper()
	decls, warns := ParseInline(declaration, Browser())
	require.Empty(t, warns)
	require.Len(t, decls, 1)

	return items(sourceOf(&decls[0]).value)[0]
}

func TestALengthIsReadWithNothingOfTheElement(t *testing.T) {
	plain, ok := readLength(component(t, "width: 2em"))
	assert.True(t, ok)
	assert.Equal(t, computed.Fixed, plain.Kind())
	assert.Equal(t, 2.0, plain.Em(), "the unit waits for the element")

	keyword, _ := readLength(component(t, "width: min-content"))
	assert.Equal(t, values.NewSize(computed.MinContent, Dim{}), keyword)

	auto, _ := readLength(component(t, "width: auto"))
	assert.Equal(t, specifiedLength{}, auto, "auto is the zero value")

	fit, _ := readLength(component(t, "grid-template-columns: fit-content(10%)"))
	assert.Equal(t, computed.FitContent, fit.Kind())
	percent, _ := fit.Percent()
	assert.Equal(t, 10.0, percent)

	sized, _ := readLength(component(t, "width: calc-size(auto, size * 2 + 4px)"))
	require.NotNil(t, sized.Sized())
	assert.Equal(t, specifiedLength{}, sized.Sized().Basis(), "the basis is read as a length")
	zero, one := sized.Sized().Line()
	assert.Equal(t, 4.0, zero.Px(), "the calculation at size 0")
	assert.Equal(t, 6.0, one.Px(), "and at size 1px")
	_, bends := sized.Sized().Bent()
	assert.False(t, bends)

	bent, _ := readLength(component(t, "width: calc-size(auto, min(size, 100px))"))
	require.NotNil(t, bent.Sized())
	kept, bends := bent.Sized().Bent()
	assert.True(t, bends, "size inside min() is no line through size")
	require.NotNil(t, kept.Maths(), "the calculation is kept whole")
	assert.Len(t, kept.Maths().Terms(), 1, "size a term of it")
}

func TestAReadLengthResolvesOnTheElement(t *testing.T) {
	x := &ctx{c: computed.Blank(), em: 10}
	resolved := func(declaration string) computed.Length {
		v, ok := readLength(component(t, declaration))
		require.True(t, ok)
		return x.resolveLength(v)
	}

	assert.Equal(t, computed.Length{Kind: computed.Fixed, Px: 20}, resolved("width: 2em"))
	assert.Equal(t, computed.Length{Kind: computed.Fixed, Px: 3, Percent: 50, IsPercent: true},
		resolved("width: calc(50% + 3px)"))
	assert.Equal(t, computed.Length{Kind: computed.MinContent}, resolved("width: min-content"))
	assert.Equal(t, computed.Length{Kind: computed.FitContent, Percent: 10, IsPercent: true},
		resolved("grid-template-columns: fit-content(10%)"))
	assert.Equal(t, computed.Length{Kind: computed.FitContent}, resolved("width: fit-content"))
	assert.Equal(t, computed.Length{Kind: computed.Auto, Sized: true, Scale: 2, Px: 4},
		resolved("width: calc-size(auto, size * 2 + 4px)"))
	assert.Equal(t, computed.Length{Kind: computed.Fixed, Sized: true, Px: 25, Percent: 10, IsPercent: true},
		resolved("width: calc-size(calc(10% + 5px), size + 2em)"))
}

func TestWidthIsReadThenResolvedAndStored(t *testing.T) {
	p := bothHalves["width"]
	x := &ctx{c: computed.Blank(), em: 10}

	p.readAndPlace(x, []Component{component(t, "width: 3em")})
	assert.Equal(t, computed.Length{Kind: computed.Fixed, Px: 30}, x.c.Size.Width)

	other := computed.Blank()
	p.inherit(other, x.c)
	assert.Equal(t, x.c.Size.Width, other.Size.Width, "inherit copies the stored value")
	assert.True(t, p.anim.moves(), "a width interpolates")

	dst := computed.Blank()
	b := computed.Blank()
	b.Size.Width = computed.Length{Kind: computed.Fixed, Px: 50}
	assert.True(t, p.anim.lerp(dst, x.c, b, 0.5))
	assert.Equal(t, computed.Length{Kind: computed.Fixed, Px: 40}, dst.Size.Width, "halfway from 30 to 50")
}

func TestADescribedLonghandStoresWhatItReadAsTheTableDid(t *testing.T) {
	read := func(v []Component) (int, bool) { return len(v), len(v) > 1 }
	e := described[int, int]{
		resolve: func(_ *ctx, n int) int { return n * 10 },
		store:   func(c *computed.Computed) *int { return &c.ZIndex },
		how:     flips[int](),
	}
	p := met(e.engine(), reads(read).prop())
	x := &ctx{c: computed.Blank()}
	x.c.ZIndex = 7

	p.readAndPlace(x, []Component{{}})
	assert.Equal(t, 10, x.c.ZIndex, "one component reads as nothing, and is stored all the same")

	p.readAndPlace(x, []Component{{}, {}})
	assert.Equal(t, 20, x.c.ZIndex, "two read, resolved and stored")
}
