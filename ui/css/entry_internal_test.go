package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/internal/style"
)

// component is the first component of a declaration's value.
func component(t *testing.T, declaration string) Component {
	t.Helper()
	decls, warns := ParseInline(declaration, Browser())
	require.Empty(t, warns)
	require.Len(t, decls, 1)

	return items(decls[0].Value)[0]
}

func TestALengthIsReadWithNothingOfTheElement(t *testing.T) {
	plain, ok := readLength(component(t, "width: 2em"))
	assert.True(t, ok)
	assert.Equal(t, style.Fixed, plain.kind)
	assert.Equal(t, 2.0, plain.dim.Em, "the unit waits for the element")

	keyword, _ := readLength(component(t, "width: min-content"))
	assert.Equal(t, specifiedLength{kind: style.MinContent}, keyword)

	auto, _ := readLength(component(t, "width: auto"))
	assert.Equal(t, specifiedLength{}, auto, "auto is the zero value")

	fit, _ := readLength(component(t, "grid-template-columns: fit-content(10%)"))
	assert.Equal(t, style.FitContent, fit.kind)
	assert.Equal(t, 10.0, fit.dim.Pct)

	sized, _ := readLength(component(t, "width: calc-size(auto, size * 2 + 4px)"))
	require.NotNil(t, sized.sized)
	assert.Equal(t, specifiedLength{}, sized.sized.basis, "the basis is read as a length")
	assert.Equal(t, 4.0, sized.sized.zero.dim.Px, "the calculation at size 0")
	assert.Equal(t, 6.0, sized.sized.one.dim.Px, "and at size 1px")
	assert.False(t, sized.sized.bends)

	bent, _ := readLength(component(t, "width: calc-size(auto, min(size, 100px))"))
	require.NotNil(t, bent.sized)
	assert.True(t, bent.sized.bends, "size inside min() is no line through size")
	assert.Len(t, bent.sized.kept.dim.terms, 1, "the calculation is kept whole, size a term of it")
}

func TestAReadLengthResolvesOnTheElement(t *testing.T) {
	x := &ctx{c: style.Blank(), em: 10}
	resolved := func(declaration string) style.Length {
		v, ok := readLength(component(t, declaration))
		require.True(t, ok)
		return x.resolveLength(v)
	}

	assert.Equal(t, style.Length{Kind: style.Fixed, Px: 20}, resolved("width: 2em"))
	assert.Equal(t, style.Length{Kind: style.Fixed, Px: 3, Percent: 50, IsPercent: true},
		resolved("width: calc(50% + 3px)"))
	assert.Equal(t, style.Length{Kind: style.MinContent}, resolved("width: min-content"))
	assert.Equal(t, style.Length{Kind: style.FitContent, Percent: 10, IsPercent: true},
		resolved("grid-template-columns: fit-content(10%)"))
	assert.Equal(t, style.Length{Kind: style.FitContent}, resolved("width: fit-content"))
	assert.Equal(t, style.Length{Kind: style.Auto, Sized: true, Scale: 2, Px: 4},
		resolved("width: calc-size(auto, size * 2 + 4px)"))
	assert.Equal(t, style.Length{Kind: style.Fixed, Sized: true, Px: 25, Percent: 10, IsPercent: true},
		resolved("width: calc-size(calc(10% + 5px), size + 2em)"))
}

func TestWidthIsReadThenResolvedAndStored(t *testing.T) {
	p := props["width"]
	x := &ctx{c: style.Blank(), em: 10}

	p.set(x, items(component(t, "width: 3em").Args)[0:0])
	assert.Equal(t, style.Length{}, x.c.Size.Width, "nothing read from no component")

	p.set(x, []Component{component(t, "width: 3em")})
	assert.Equal(t, style.Length{Kind: style.Fixed, Px: 30}, x.c.Size.Width)

	other := style.Blank()
	p.inherit(other, x.c)
	assert.Equal(t, x.c.Size.Width, other.Size.Width, "inherit copies the stored value")
	assert.True(t, p.anim.moves(), "a width interpolates")

	dst := style.Blank()
	b := style.Blank()
	b.Size.Width = style.Length{Kind: style.Fixed, Px: 50}
	assert.True(t, p.anim.lerp(dst, x.c, b, 0.5))
	assert.Equal(t, style.Length{Kind: style.Fixed, Px: 40}, dst.Size.Width, "halfway from 30 to 50")
}

func TestAnEntryStoresNothingItCannotRead(t *testing.T) {
	e := described[int, int]{
		read:    func(v []Component) (int, bool) { return len(v), len(v) > 1 },
		resolve: func(_ *ctx, n int) int { return n * 10 },
		store:   func(c *style.Computed) *int { return &c.ZIndex },
		how:     flips[int](),
	}
	p := e.prop()
	x := &ctx{c: style.Blank()}
	x.c.ZIndex = 7

	p.set(x, []Component{{}})
	assert.Equal(t, 7, x.c.ZIndex, "one component does not read: the field is left")

	p.set(x, []Component{{}, {}})
	assert.Equal(t, 20, x.c.ZIndex, "two read, resolved and stored")
}
