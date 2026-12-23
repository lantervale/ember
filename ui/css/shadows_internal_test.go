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

func TestAShadowListIsReadThenResolvedOnTheElement(t *testing.T) {
	list, ok := readShadows(items(componentsOf("1em 2px 3px inset, 4px 5px red")))
	require.True(t, ok)
	require.Len(t, list, 2)
	assert.True(t, list[0].inset)
	assert.Len(t, list[0].lengths, 3)
	em10 := &ctx{c: computed.Blank(), em: 10, rem: 16}
	assert.InDelta(t, 10, em10.resolveLength(list[0].lengths[0]).Px, 1e-6, "its em waiting for the element")
	assert.Equal(t, colourCurrent, list[0].colour.Kind(), "no colour written is currentcolor")
	assert.Equal(t, colourPlain, list[1].colour.Kind(), "red is a plain colour")

	list, ok = readShadows(items(componentsOf("none")))
	assert.True(t, ok)
	assert.Nil(t, list, "none is no shadow")

	_, ok = readShadows(nil)
	assert.False(t, ok, "a value of nothing")

	x := &ctx{c: computed.Blank(), parent: computed.Blank(), em: 10, rem: 16}
	x.c.Color = hex("#123")
	lengthOf := func(text string) specifiedLength {
		l, _ := readLength(items(componentsOf(text))[0])

		return l
	}
	lengths := []specifiedLength{lengthOf("1em"), lengthOf("2px")}
	current := values.CurrentColourValue()
	shadows := x.resolveShadows([]specifiedShadow{{lengths: lengths, colour: current}})
	require.Len(t, shadows, 1)
	want := computed.Shadow{X: 10, Y: 2, Color: hex("#123"), CurrentColor: true}
	assert.Equal(t, want, shadows[0], "1em of 10px, the element's colour")
}

func TestTheShadowListsReadOnceAtParse(t *testing.T) {
	texts := []string{"text-shadow: 1px 1px light-dark(#100, #200)", "box-shadow: inset 0 0 2px 1px CanvasText"}
	for _, text := range texts {
		d := declaration(t, text)
		value, read := d.Specified()
		require.True(t, read, text)
		list := specifiedAs[[]specifiedShadow](t, value)
		require.Len(t, list, 1, text)
		assert.Equal(t, colourWritten, list[0].colour.Kind(), "a colour of the scheme waits for the element")
	}
}

// Placing what a shadow list read computes as reading it on the element
// did: lengths in the element's units, currentcolor its colour, the
// scheme's colours in its scheme.
func TestPlacingAShadowListComputesAsReadingDoes(t *testing.T) {
	t.Parallel()

	decls := `color: #abc; font-size: 20px; color-scheme: dark;
text-shadow: 0.5em 1px 2px, 1px 1px light-dark(#100, #200); box-shadow: inset 0 0 1em 2px CanvasText, 1px 2px red`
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

	require.Len(t, placed.TextShadows, 2)
	first := computed.Shadow{X: 10, Y: 1, Blur: 2, Color: hex("#abc"), CurrentColor: true}
	assert.Equal(t, first, placed.TextShadows[0])
	assert.Equal(t, hex("#200"), placed.TextShadows[1].Color, "light-dark() in the dark scheme")
	require.Len(t, placed.Shadows, 2)
	assert.True(t, placed.Shadows[0].Inset)
	assert.InDelta(t, 20, placed.Shadows[0].Blur, 1e-6)
	assert.InDelta(t, 2, placed.Shadows[0].Spread, 1e-6)
	assert.Equal(t, hex("#fff"), placed.Shadows[0].Color, "CanvasText in the dark scheme")
	assert.Equal(t, hex("#f00"), placed.Shadows[1].Color)

	assert.Equal(t, read.TextShadows, placed.TextShadows)
	assert.Equal(t, read.Shadows, placed.Shadows)
}

// A shadow whose colour is currentcolor inside light-dark() keeps the
// mark, as a colour longhand does: the mark comes from the colour's
// resolve, not from the shape of what was written.
func TestAShadowKeepsTheCurrentColorMarkInsideLightDark(t *testing.T) {
	t.Parallel()

	for _, decls := range []string{
		"text-shadow: 1px 1px light-dark(currentcolor, red)",
		"box-shadow: 1px 1px currentcolor",
	} {
		c := computedOf(t, decls)
		shadows := c.TextShadows
		if len(shadows) == 0 {
			shadows = c.Shadows
		}
		require.Len(t, shadows, 1, decls)
		assert.True(t, shadows[0].CurrentColor, decls)
	}
	plain := computedOf(t, "box-shadow: 1px 1px light-dark(red, currentcolor)")
	require.Len(t, plain.Shadows, 1)
	assert.False(t, plain.Shadows[0].CurrentColor, "the light side is red")
}
