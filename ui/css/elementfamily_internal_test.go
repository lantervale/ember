package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/lantervale/ember/ui/internal/rules"
	"github.com/lantervale/ember/ui/internal/values"
)

func TestALonghandOfTheElementIsReadThenResolvedOnIt(t *testing.T) {
	spacing := func(c *computed.Computed) *computed.Spacing { return &c.LetterSpacing }
	d := describedOn(spacing, (*ctx).resolveSpacing, textSpacings)

	value, ok := one(readLength)([]Component{component(t, "letter-spacing: 0.5em")})
	assert.True(t, ok)
	assert.Equal(t, computed.Fixed, value.Kind(), "read as a length, with nothing of the element")

	x := &ctx{c: computed.Blank(), parent: computed.Blank(), em: 20, rem: 16}
	assert.InDelta(t, 10, x.resolveLength(value).Px, 1e-6, "its em waiting for the element")
	assert.Equal(t, computed.Spacing{Px: 10}, d.resolve(x, value), "resolved in the element's font size")

	p := onElement(spacing, one(readLength), (*ctx).resolveSpacing, textSpacings)
	p.set(x, []Component{component(t, "letter-spacing: 0.5em")})
	assert.Equal(t, computed.Spacing{Px: 10}, x.c.LetterSpacing, "the table's entry is the described one")
	assert.True(t, p.anim.moves(), "a spacing interpolates")
}

// The longhands of the element read at parse, each in its own type, the
// element left for resolve.
func TestTheLonghandsOfTheElementReadOnceAtParse(t *testing.T) {
	x := &ctx{c: computed.Blank(), em: 10, rem: 16}
	cases := map[string]func(t *testing.T, s any){
		"word-spacing: calc(1em + 2px)": func(t *testing.T, s any) {
			t.Helper()
			assert.False(t, x.resolveLength(specifiedAs[specifiedLength](t, s)).IsPercent, "a calc() of lengths")
		},
		"text-decoration-thickness: from-font": func(t *testing.T, s any) {
			t.Helper()
			assert.True(t, specifiedAs[values.Thickness](t, s).FromFont)
		},
		"-webkit-text-stroke-width: thick": func(t *testing.T, s any) {
			t.Helper()
			assert.Equal(t, values.Width{Named: true, Pixels: 5}, s)
		},
		"border-top-left-radius: 2px 50%": func(t *testing.T, s any) {
			t.Helper()
			corner := specifiedAs[specifiedCorner](t, s)
			assert.InDelta(t, 2, x.resolveLength(corner[0]).Px, 1e-6)
			assert.InDelta(t, 50, x.resolveLength(corner[1]).Percent, 1e-6)
		},
		"tab-size: 4": func(t *testing.T, s any) {
			t.Helper()
			assert.True(t, specifiedAs[values.TabSize](t, s).Spaces)
		},
		"object-position: right 10px bottom": func(t *testing.T, s any) {
			t.Helper()
			pos := specifiedAs[specifiedPosition](t, s)
			assert.True(t, pos.Right, "the offset is from the right")
			assert.False(t, pos.Bottom, "bottom alone is the bottom edge, 100% from the top")
			assert.InDelta(t, 10, x.resolveLength(pos.X).Px, 1e-6)
			assert.InDelta(t, 100, x.resolveLength(pos.Y).Percent, 1e-6)
		},
		"fit-tolerance: infinite": func(t *testing.T, s any) {
			t.Helper()
			assert.True(t, specifiedAs[values.Tolerance](t, s).Infinite)
		},
		"line-height: 1.5": func(t *testing.T, s any) {
			t.Helper()
			assert.Equal(t, values.LineHeight{Kind: values.LineHeightFactor, Factor: 1.5}, s)
		},
		"line-height: calc(2 * 1.1)": func(t *testing.T, s any) {
			t.Helper()
			assert.Equal(t, values.LineHeightMath, specifiedAs[values.LineHeight](t, s).Kind)
		},
		"outline-offset: 2rem": func(t *testing.T, s any) {
			t.Helper()
			assert.InDelta(t, 32, x.resolveLength(specifiedAs[specifiedLength](t, s)).Px, 1e-6, "2rem at a 16px root")
		},
	}
	for text, check := range cases {
		d := declaration(t, text)
		value, read := d.Specified()
		require.True(t, read, text)
		check(t, value)
	}
}

// Placing what a longhand of the element read computes as reading it on
// the element did, in the element's units.
func TestPlacingALonghandOfTheElementComputesAsReadingDoes(t *testing.T) {
	t.Parallel()

	decls := `font-size: 20px; letter-spacing: 0.5em; word-spacing: calc(10% + 1px); line-height: calc(1em + 4px);
tab-size: 2em; border-top-left-radius: 1em 50%; text-decoration-thickness: 0.1em; -webkit-text-stroke-width: medium;
outline-offset: 1em; object-position: right 1em bottom 10%; fit-tolerance: 2em`
	placed := computedOf(t, decls)

	fresh := sheet(t, "p { "+decls+" }")
	for i := range fresh.Rules[0].Declarations() {
		decl := &fresh.Rules[0].Declarations()[i]
		*decl = rules.NewDeclaration(rules.Parts{Name: decl.Name(), Source: decl.Source()})
	}
	p := el(dom.P, "p")
	root := page(p)
	tr := NewTransitions()
	tr.SetMedia(Media{Width: 400, Height: 300})
	tr.Compute(root, []*Sheet{fresh})
	read := styleOf(p)

	assert.Equal(t, computed.Spacing{Px: 10}, placed.LetterSpacing, "0.5em of 20px")
	assert.Equal(t, computed.Spacing{Px: 1, Percent: 10}, placed.WordSpacing)
	assert.Equal(t, computed.LineHeight{Px: 24}, placed.LineHeight)
	assert.Equal(t, computed.TabSize{Px: 40, Length: true}, placed.TabSize)
	assert.InDelta(t, 20, placed.Radius.TopLeft.Width.Px, 1e-6)
	assert.InDelta(t, 50, placed.Radius.TopLeft.Height.Percent, 1e-6)
	assert.InDelta(t, 2, placed.TextDecoration.Thickness.Px, 1e-6)
	assert.InDelta(t, 3, placed.TextStroke.Width, 1e-6)
	assert.InDelta(t, 20, placed.OutlineOffset, 1e-6)
	assert.True(t, placed.ObjectPosition.FromRight && placed.ObjectPosition.FromBottom)
	assert.InDelta(t, 20, placed.ObjectPosition.X.Px, 1e-6)
	assert.InDelta(t, 40, placed.OwnGrid().FitTolerance.Length.Px, 1e-6, "2em of 20px")

	assert.Equal(t, read.LetterSpacing, placed.LetterSpacing)
	assert.Equal(t, read.WordSpacing, placed.WordSpacing)
	assert.Equal(t, read.LineHeight, placed.LineHeight)
	assert.Equal(t, read.TabSize, placed.TabSize)
	assert.Equal(t, read.Radius, placed.Radius)
	assert.Equal(t, read.TextDecoration.Thickness, placed.TextDecoration.Thickness)
	assert.Equal(t, read.TextStroke.Width, placed.TextStroke.Width)
	assert.Equal(t, read.OutlineOffset, placed.OutlineOffset)
	assert.Equal(t, read.ObjectPosition, placed.ObjectPosition)
	assert.Equal(t, read.OwnGrid().FitTolerance, placed.OwnGrid().FitTolerance)
}

// specifiedAs is s read as T, the test failing where it is anything else.
func specifiedAs[T any](t *testing.T, s any) T {
	t.Helper()

	value, ok := s.(T)
	require.True(t, ok, "specified as %T", s)

	return value
}
