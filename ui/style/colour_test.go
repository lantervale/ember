package style_test

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/style"
)

func TestAnAlphaIsHeldBetweenClearAndOpaque(t *testing.T) {
	t.Parallel()

	assert.Equal(t, style.RGB(1, 2, 3), style.RGBA(1, 2, 3, 7))
	assert.Equal(t, style.RGBA(1, 2, 3, 0), style.RGBA(1, 2, 3, -1))
	assert.Equal(t, style.RGBA(1, 2, 3, 0), style.RGBA(1, 2, 3, math.NaN()))
	assert.Equal(t, style.Transparent.Plain, style.RGBA(0, 0, 0, 0).Plain)
	assert.Equal(t, style.Transparent.Kind, style.RGBA(0, 0, 0, 0).Kind)
}

func TestAHexThatIsNoColourPanics(t *testing.T) {
	t.Parallel()

	assert.Equal(t, style.RGB(255, 204, 119), style.Hex("#fc7"))
	assert.Panics(t, func() { style.Hex("ffce76") }, "with no #")
	assert.Panics(t, func() { style.Hex("#ffce7") })
	assert.Panics(t, func() { style.Hex("#red") })
}

func TestAColourIsReadFromTextOfData(t *testing.T) {
	t.Parallel()

	for text, want := range map[string]style.AnyColor{
		"#fc7":         style.RGB(255, 204, 119),
		"#FFCE7680":    style.Hex("#ffce7680"),
		"transparent":  style.Transparent,
		"currentColor": style.CurrentColor,
	} {
		got, err := style.ParseColor(text)

		require.NoError(t, err, text)
		assert.Equal(t, want, got, text)
	}
}

func TestAColourOfNoSenseIsAnErrorThatNamesIt(t *testing.T) {
	t.Parallel()

	for _, text := range []string{"", "#", "#red", "nope", "rgb(1, 2, 3)", "var(--x)", "canvastext", "red ", "inherit"} {
		_, err := style.ParseColor(text)

		assert.ErrorContains(t, err, text)
	}
}
