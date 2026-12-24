package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAMovingPaletteIsTheMixTheLanguageWrites(t *testing.T) {
	t.Parallel()

	for _, at := range []float32{0.001, 0.25, 1.0 / 3, 0.5, 0.7, 0.999} {
		moved, ok := palettesMoving.lerp("", "--dusk", at)
		require.True(t, ok)

		mix, err := readPaletteMix(componentsOf(moved)[0])
		require.NoError(t, err, moved)

		assert.Equal(t, mix.text(true), moved)
		assert.Len(t, mix.shares, 2, moved)
	}
}

func TestAPalettePastAnEndIsThatEnds(t *testing.T) {
	t.Parallel()

	before, _ := palettesMoving.lerp("light", "--dusk", 0)
	after, _ := palettesMoving.lerp("light", "--dusk", 1)
	half, _ := palettesMoving.lerp("light", "--dusk", 0.5)

	assert.Equal(t, "light", before)
	assert.Equal(t, "--dusk", after)
	assert.Equal(t, "palette-mix(light, --dusk)", half)
}
