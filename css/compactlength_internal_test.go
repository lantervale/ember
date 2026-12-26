package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
)

// commonLengths are sums of pixels, ems, rems and a percentage, the lengths
// nearly every declaration writes.
//
//nolint:gochecknoglobals // test data
var commonLengths = []string{
	"width: 10px",
	"width: 0",
	"width: 2em",
	"width: 1.5rem",
	"width: 50%",
	"width: 0%",
	"width: calc(50% + 1em - 4px)",
	"width: calc(10px * 2)",
	"width: calc(1rem / 2 + 1em)",
}

// mathLengths wait for the element with more than the font's size: a
// function left on them, a unit beyond em and rem, a flex value.
//
//nolint:gochecknoglobals // test data
var mathLengths = []string{
	"width: min(10px, 5%)",
	"width: round(1em, 4px)",
	"width: 10vw",
	"width: 2ch",
	"grid-template-columns: 1fr",
}

func TestACommonLengthKeepsNoMaths(t *testing.T) {
	t.Parallel()
	for _, declaration := range commonLengths {
		s, ok := readLength(component(t, declaration))
		require.True(t, ok, declaration)
		assert.Nil(t, s.Maths(), "%s is pixels, ems, rems and a percentage", declaration)
	}
	for _, declaration := range mathLengths {
		s, ok := readLength(component(t, declaration))
		require.True(t, ok, declaration)
		assert.NotNil(t, s.Maths(), "%s waits for the element", declaration)
	}

	fit, _ := readLength(component(t, "grid-template-columns: fit-content(10%)"))
	assert.Nil(t, fit.Maths(), "fit-content() of a percentage is as common")
	assert.Equal(t, computed.FitContent, fit.Kind())
}

func TestACommonLengthIsResolvedOnTheElement(t *testing.T) {
	t.Parallel()
	resolved := map[string]computed.Length{
		"width: 10px":                  computed.Px(10),
		"width: 0":                     computed.Px(0),
		"width: 2em":                   computed.Px(20),
		"width: 1.5rem":                computed.Px(24),
		"width: 50%":                   {Kind: computed.Fixed, Percent: 50, IsPercent: true},
		"width: 0%":                    {Kind: computed.Fixed, IsPercent: true},
		"width: calc(50% + 1em - 4px)": {Kind: computed.Fixed, Px: 6, Percent: 50, IsPercent: true},
		"width: calc(10px * 2)":        computed.Px(20),
		"width: calc(1rem / 2 + 1em)":  computed.Px(18),
	}
	require.Len(t, resolved, len(commonLengths))

	for _, declaration := range commonLengths {
		want, held := resolved[declaration]
		require.True(t, held, declaration)
		style := resolvedOn(t, cascade.Element{Root: 16}, "font-size: 10px; "+declaration)

		assert.Equal(t, want, style.Size.Width, declaration)
	}
}
