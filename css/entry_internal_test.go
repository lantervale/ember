package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// component is the first component of a declaration's value.
func component(t *testing.T, declaration string) Component {
	t.Helper()
	decls, warns := ParseInline(declaration, Browser())
	require.Empty(t, warns)
	require.Len(t, decls, 1)

	return items(sourceOf(&decls[0]).value())[0]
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

func TestAWidthIsResolvedOnTheElementAndInherited(t *testing.T) {
	t.Parallel()

	for value, want := range map[string]computed.Length{
		"2em":             computed.Px(20),
		"calc(50% + 3px)": {Kind: computed.Fixed, Px: 3, Percent: 50, IsPercent: true},
		"min-content":     {Kind: computed.MinContent},
		"fit-content":     {Kind: computed.FitContent},
		"calc-size(auto, size * 2 + 4px)": {
			Kind:  computed.Auto,
			Sized: true,
			Scale: 2,
			Px:    4,
		},
		"calc-size(calc(10% + 5px), size + 2em)": {
			Kind:      computed.Fixed,
			Sized:     true,
			Px:        25,
			Percent:   10,
			IsPercent: true,
		},
	} {
		style := resolvedOn(t, cascade.Element{}, "font-size: 10px; width: "+value)

		assert.Equal(t, want, style.Size.Width, value)
		assert.Equal(t, want, inheriting(t, style, "width").Size.Width, "%s, inherited", value)
	}
}

func TestAFitContentTrackKeepsItsLimit(t *testing.T) {
	t.Parallel()

	style := resolvedOn(t, cascade.Element{}, "grid-auto-rows: fit-content(10%)")

	limit := computed.Length{Kind: computed.FitContent, Percent: 10, IsPercent: true}
	require.Len(t, style.OwnGrid().AutoRows, 1)
	assert.Equal(t, limit, style.OwnGrid().AutoRows[0].Max)
}
